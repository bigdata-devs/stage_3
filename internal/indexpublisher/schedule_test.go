package indexpublisher

import (
	"context"
	"errors"
	"testing"
	"time"

	"boogle-engine/internal/models"
	"boogle-engine/internal/tasks"
)

var (
	scheduleNow  = time.Date(2026, 11, 30, 19, 0, 0, 0, time.UTC)
	scheduleRule = Rule{Quiet: 10 * time.Second, MaxWait: 120 * time.Second}
)

type fakeNow struct {
	now time.Time
}

func (clock fakeNow) ServerTime(context.Context) (time.Time, error) {
	return clock.now, nil
}

type fakeActivity struct {
	changes IndexChanges
	err     error
	since   []time.Time
}

func (activity *fakeActivity) IndexedSince(_ context.Context, since time.Time) (IndexChanges, error) {
	activity.since = append(activity.since, since)
	return activity.changes, activity.err
}

type fakeVersions struct {
	version int
}

func (versions fakeVersions) PublishedVersion(context.Context) (int, error) {
	return versions.version, nil
}

type fakeQueue struct {
	existing  map[tasks.ID]bool
	reopen    bool
	submitted []tasks.ID
	resets    []tasks.ID
	failedFor time.Duration
}

func (queue *fakeQueue) Submit(_ context.Context, kind tasks.Kind, bookIDs []models.BookID) (int, error) {
	added := 0
	for _, bookID := range bookIDs {
		id := tasks.IDFor(kind, bookID)
		if !queue.existing[id] {
			queue.existing[id] = true
			queue.submitted = append(queue.submitted, id)
			added++
		}
	}
	return added, nil
}

func (queue *fakeQueue) ResetFailedTask(_ context.Context, id tasks.ID, failedFor time.Duration) (bool, error) {
	queue.resets = append(queue.resets, id)
	queue.failedFor = failedFor
	return queue.reopen, nil
}

type scheduleFixture struct {
	pointer  *fakePointer
	activity *fakeActivity
	queue    *fakeQueue
	versions fakeVersions
}

func newScheduleFixture(published Published, changes IndexChanges) *scheduleFixture {
	return &scheduleFixture{
		pointer:  &fakePointer{current: published},
		activity: &fakeActivity{changes: changes},
		queue:    &fakeQueue{existing: map[tasks.ID]bool{}},
		versions: fakeVersions{version: 1},
	}
}

func (fixture *scheduleFixture) check(t *testing.T) error {
	t.Helper()
	ports := SchedulerPorts{
		Pointer: fixture.pointer, Clock: fakeNow{now: scheduleNow}, Activity: fixture.activity,
		Versions: fixture.versions, Queue: fixture.queue,
	}
	scheduler, err := NewScheduler(ports, scheduleRule, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	return scheduler.check(context.Background())
}

func (fixture *scheduleFixture) assertSubmitted(t *testing.T, want ...tasks.ID) {
	t.Helper()
	if len(fixture.queue.submitted) != len(want) {
		t.Fatalf("submitted %v, want %v", fixture.queue.submitted, want)
	}
	for index, id := range want {
		if fixture.queue.submitted[index] != id {
			t.Fatalf("submitted %v, want %v", fixture.queue.submitted, want)
		}
	}
}

func ago(duration time.Duration) time.Time {
	return scheduleNow.Add(-duration)
}

func publishedAt(sequence int, exportedFrom time.Time) Published {
	return Published{Sequence: sequence, Key: SnapshotKey(sequence), IndexVersion: 1, ExportedFrom: exportedFrom}
}

func TestNothingIsPublishedWithoutIndexUpdates(t *testing.T) {
	fixture := newScheduleFixture(Published{}, IndexChanges{})

	if err := fixture.check(t); err != nil {
		t.Fatal(err)
	}

	fixture.assertSubmitted(t)
	if len(fixture.activity.since) != 1 || !fixture.activity.since[0].IsZero() {
		t.Errorf("with nothing published the rule read updates since %v, want since the zero time", fixture.activity.since)
	}
}

func TestTheFirstSnapshotIsRequestedOnceIndexingIsQuiet(t *testing.T) {
	fixture := newScheduleFixture(Published{}, IndexChanges{First: ago(40 * time.Second), Last: ago(10 * time.Second)})

	if err := fixture.check(t); err != nil {
		t.Fatal(err)
	}

	fixture.assertSubmitted(t, "publish:1")
}

func TestNothingIsRequestedWhileIndexingGoesOn(t *testing.T) {
	fixture := newScheduleFixture(publishedAt(3, ago(time.Minute)), IndexChanges{First: ago(50 * time.Second), Last: ago(2 * time.Second)})

	if err := fixture.check(t); err != nil {
		t.Fatal(err)
	}

	fixture.assertSubmitted(t)
}

func TestTheMaximumWaitWinsOverASteadyTrickle(t *testing.T) {
	exportedFrom := ago(5 * time.Minute)
	fixture := newScheduleFixture(publishedAt(3, exportedFrom), IndexChanges{First: ago(120 * time.Second), Last: ago(time.Second)})

	if err := fixture.check(t); err != nil {
		t.Fatal(err)
	}

	fixture.assertSubmitted(t, "publish:4")
	if !fixture.activity.since[0].Equal(exportedFrom) {
		t.Errorf("the rule read updates since %v, want since the export of the published snapshot %v", fixture.activity.since[0], exportedFrom)
	}
}

func TestANewIndexVersionIsPublishedAtOnce(t *testing.T) {
	fixture := newScheduleFixture(publishedAt(3, ago(time.Minute)), IndexChanges{})
	fixture.versions = fakeVersions{version: 2}

	if err := fixture.check(t); err != nil {
		t.Fatal(err)
	}

	fixture.assertSubmitted(t, "publish:4")
}

func TestAnEmptyClusterPublishesNothing(t *testing.T) {
	fixture := newScheduleFixture(Published{}, IndexChanges{})
	fixture.versions = fakeVersions{version: 2}

	if err := fixture.check(t); err != nil {
		t.Fatal(err)
	}

	fixture.assertSubmitted(t)
}

func TestAnExistingPublishTaskIsOnlyOfferedAgainOnceFailedLongEnough(t *testing.T) {
	fixture := newScheduleFixture(publishedAt(3, ago(time.Minute)), IndexChanges{First: ago(30 * time.Second), Last: ago(20 * time.Second)})
	fixture.queue.existing["publish:4"] = true
	fixture.queue.reopen = true

	if err := fixture.check(t); err != nil {
		t.Fatal(err)
	}

	fixture.assertSubmitted(t)
	if len(fixture.queue.resets) != 1 || fixture.queue.resets[0] != "publish:4" || fixture.queue.failedFor != scheduleRule.MaxWait {
		t.Errorf("offered again %v after %s, want publish:4 after the maximum wait %s", fixture.queue.resets, fixture.queue.failedFor, scheduleRule.MaxWait)
	}
}

func TestAFailedReadRequestsNothing(t *testing.T) {
	fixture := newScheduleFixture(Published{}, IndexChanges{})
	fixture.activity.err = errors.New("datamart down")

	if err := fixture.check(t); err == nil {
		t.Fatal("check succeeded although the index updates could not be read")
	}

	fixture.assertSubmitted(t)
}

func TestTheSchedulerRejectsAnIncompleteRule(t *testing.T) {
	ports := SchedulerPorts{
		Pointer: &fakePointer{}, Clock: fakeNow{}, Activity: &fakeActivity{}, Versions: fakeVersions{},
		Queue: &fakeQueue{existing: map[tasks.ID]bool{}},
	}
	for _, rule := range []Rule{{Quiet: 0, MaxWait: time.Minute}, {Quiet: time.Second, MaxWait: 0}} {
		if _, err := NewScheduler(ports, rule, time.Second); !errors.Is(err, ErrInvalidRule) {
			t.Errorf("rule %+v: got %v, want ErrInvalidRule", rule, err)
		}
	}
	if _, err := NewScheduler(SchedulerPorts{}, scheduleRule, time.Second); !errors.Is(err, ErrMissingPort) {
		t.Errorf("no ports: got %v, want ErrMissingPort", err)
	}
}
