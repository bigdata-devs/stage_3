package indexpublisher

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"testing"
	"time"

	"boogle-engine/internal/memindex"
	"boogle-engine/internal/models"
)

var followerSettings = FollowerSettings{Interval: 2 * time.Second, AttemptTimeout: time.Minute, MaxLag: 2 * time.Minute}

type followedPointer struct {
	current Published
	err     error
}

func (pointer *followedPointer) PublishedSnapshot(context.Context) (Published, error) {
	return pointer.current, pointer.err
}

type swapTarget struct {
	sequences []int
	books     int
}

func (target *swapTarget) Swap(sequence int, index *memindex.Index) {
	target.sequences = append(target.sequences, sequence)
	target.books = index.BookCount()
}

type followerFixture struct {
	pointer  *followedPointer
	store    *fakeStore
	target   *swapTarget
	now      time.Time
	follower *Follower
}

func newFollowerFixture(t *testing.T) *followerFixture {
	t.Helper()
	fixture := &followerFixture{
		pointer: &followedPointer{},
		store:   &fakeStore{objects: map[string][]byte{}},
		target:  &swapTarget{},
		now:     exportClock,
	}
	follower, err := NewFollower(FollowerPorts{Pointer: fixture.pointer, Snapshots: fixture.store, Target: fixture.target}, followerSettings)
	if err != nil {
		t.Fatalf("NewFollower: %v", err)
	}
	follower.now = func() time.Time { return fixture.now }
	fixture.follower = follower
	return fixture
}

func (fixture *followerFixture) publish(t *testing.T, sequence int, books int) {
	t.Helper()
	snapshot := memindex.Snapshot{IndexVersion: 1, Books: []models.BookMetadata{}, Terms: []memindex.TermPostings{}}
	for bookID := 1; bookID <= books; bookID++ {
		snapshot.Books = append(snapshot.Books, models.BookMetadata{BookID: models.BookID(bookID), Title: "Book"})
	}
	var encoded bytes.Buffer
	if err := memindex.Write(&encoded, snapshot); err != nil {
		t.Fatalf("Write: %v", err)
	}
	fixture.announce(sequence, encoded.Bytes())
}

func (fixture *followerFixture) announce(sequence int, content []byte) {
	digest := sha256.Sum256(content)
	key := SnapshotKey(sequence)
	fixture.store.objects[key] = content
	fixture.pointer.current = Published{
		Sequence: sequence, Key: key, SHA256: hex.EncodeToString(digest[:]), Bytes: int64(len(content)),
		IndexVersion: 1, PublishedAt: fixture.now,
	}
}

func (fixture *followerFixture) attemptAfter(elapsed time.Duration) {
	fixture.now = fixture.now.Add(elapsed)
	fixture.follower.attempt(context.Background())
}

func (fixture *followerFixture) assertReady(t *testing.T) string {
	t.Helper()
	detail, err := fixture.follower.Readiness(context.Background())
	if err != nil {
		t.Fatalf("not ready: %v (%s)", err, detail)
	}
	return detail
}

func (fixture *followerFixture) assertNotReady(t *testing.T, reason string) {
	t.Helper()
	detail, err := fixture.follower.Readiness(context.Background())
	if err == nil || !strings.Contains(err.Error(), reason) {
		t.Fatalf("readiness = %v (%s), want not ready because %q", err, detail, reason)
	}
}

func (fixture *followerFixture) assertSwapped(t *testing.T, want ...int) {
	t.Helper()
	if len(fixture.target.sequences) != len(want) {
		t.Fatalf("swapped in %v, want %v", fixture.target.sequences, want)
	}
	for index, sequence := range want {
		if fixture.target.sequences[index] != sequence {
			t.Fatalf("swapped in %v, want %v", fixture.target.sequences, want)
		}
	}
}

func TestAFollowerIsNotReadyUntilASnapshotIsPublished(t *testing.T) {
	fixture := newFollowerFixture(t)
	fixture.assertNotReady(t, "no index snapshot loaded yet")

	fixture.attemptAfter(time.Second)

	fixture.assertSwapped(t)
	fixture.assertNotReady(t, "no index snapshot loaded yet")
}

func TestAFollowerLoadsTheAnnouncedSnapshotAndBecomesReady(t *testing.T) {
	fixture := newFollowerFixture(t)
	fixture.publish(t, 1, 3)

	fixture.attemptAfter(time.Second)

	fixture.assertSwapped(t, 1)
	if fixture.target.books != 3 {
		t.Errorf("the swapped index holds %d books, want 3", fixture.target.books)
	}
	if detail := fixture.assertReady(t); !strings.Contains(detail, "serving snapshot 1") {
		t.Errorf("readiness detail %q does not name the served snapshot", detail)
	}
}

func TestAFollowerSwapsOnlyWhenTheSequenceMoves(t *testing.T) {
	fixture := newFollowerFixture(t)
	fixture.publish(t, 1, 1)
	fixture.attemptAfter(time.Second)
	fixture.attemptAfter(2 * time.Second)
	fixture.publish(t, 2, 2)

	fixture.attemptAfter(2 * time.Second)

	fixture.assertSwapped(t, 1, 2)
	fixture.assertReady(t)
}

func TestSharedFailuresNeverMakeAFollowerUnready(t *testing.T) {
	failures := map[string]func(*followerFixture){
		"object store missing the snapshot": func(fixture *followerFixture) {
			fixture.pointer.current = Published{Sequence: 2, Key: SnapshotKey(2), SHA256: "abc", Bytes: 3}
		},
		"checksum mismatch": func(fixture *followerFixture) {
			fixture.announce(2, []byte("abc"))
			fixture.pointer.current.SHA256 = "not-the-checksum"
		},
		"pointer unreadable": func(fixture *followerFixture) {
			fixture.pointer.err = errors.New("datamart down")
		},
	}
	for name, fail := range failures {
		t.Run(name, func(t *testing.T) {
			fixture := newFollowerFixture(t)
			fixture.publish(t, 1, 1)
			fixture.attemptAfter(time.Second)
			fail(fixture)

			fixture.attemptAfter(2 * time.Second)
			fixture.attemptAfter(3 * time.Minute)

			fixture.assertSwapped(t, 1)
			if detail := fixture.assertReady(t); !strings.Contains(detail, "(shared)") {
				t.Errorf("readiness detail %q does not tell the shared failure", detail)
			}
		})
	}
}

func TestALocalFailureMakesAFollowerUnreadyOnlyOnceItIsTooFarBehind(t *testing.T) {
	fixture := newFollowerFixture(t)
	fixture.publish(t, 1, 1)
	fixture.attemptAfter(time.Second)
	fixture.announce(2, []byte("bytes that are not a snapshot"))

	fixture.attemptAfter(2 * time.Second)
	fixture.assertReady(t)
	fixture.attemptAfter(3 * time.Minute)

	fixture.assertSwapped(t, 1)
	fixture.assertNotReady(t, "local failure")
	fixture.publish(t, 3, 2)
	fixture.attemptAfter(2 * time.Second)
	fixture.assertSwapped(t, 1, 3)
	fixture.assertReady(t)
}

func TestAStuckFollowerIsNotReady(t *testing.T) {
	fixture := newFollowerFixture(t)
	fixture.publish(t, 1, 1)
	fixture.attemptAfter(time.Second)

	fixture.now = fixture.now.Add(3 * time.Minute)

	fixture.assertNotReady(t, "has not finished an attempt")
}

func TestTheFollowerRejectsIncompleteSettings(t *testing.T) {
	ports := FollowerPorts{Pointer: &followedPointer{}, Snapshots: &fakeStore{}, Target: &swapTarget{}}
	short := FollowerSettings{Interval: 2 * time.Second, AttemptTimeout: time.Minute, MaxLag: time.Minute}
	if _, err := NewFollower(ports, short); !errors.Is(err, ErrInvalidFollowerSettings) {
		t.Errorf("a lag no longer than one attempt: got %v, want ErrInvalidFollowerSettings", err)
	}
	if _, err := NewFollower(FollowerPorts{}, followerSettings); !errors.Is(err, ErrMissingPort) {
		t.Errorf("no ports: got %v, want ErrMissingPort", err)
	}
}
