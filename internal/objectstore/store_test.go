package objectstore

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"boogle-engine/internal/models"
)

const (
	testEndpointVariable = "OBJECT_STORE_TEST_ENDPOINT"
	defaultTestEndpoint  = "http://localhost:3900"
	devAccessKey         = "GK0123456789abcdef01234567"
	devSecretKey         = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
)

var nextTestBookID atomic.Int64

func init() {
	nextTestBookID.Store(time.Now().UnixMilli() % 1_000_000_000 * 10)
}

func liveStore(t *testing.T) Store {
	t.Helper()
	config := ConfigFromEnvironment(environmentOr(testEndpointVariable, defaultTestEndpoint))
	if config.AccessKey == "" && config.SecretKey == "" {
		config.AccessKey, config.SecretKey = devAccessKey, devSecretKey
	}
	store, err := New(config)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := store.CheckBucket(ctx); err != nil {
		t.Skipf("no object store reachable at %s (%v); set %s or start Garage", config.Endpoint, err, testEndpointVariable)
	}
	return store
}

func freshBookID() models.BookID {
	return models.BookID(nextTestBookID.Add(1))
}

func sampleBook(bookID models.BookID) models.Book {
	return models.Book{ID: bookID, Header: "Title: Sample", Body: "It was a bright cold day in April."}
}

func TestStoredBookIsLocatedAndReadBack(t *testing.T) {
	store := liveStore(t)
	book := sampleBook(freshBookID())

	stored, err := store.Store(context.Background(), book)
	if err != nil {
		t.Fatalf("Store: %v", err)
	}
	wantLocation := fmt.Sprintf("s3://%s/books/%d/", DefaultBucket, book.ID)
	if located, err := store.Locate(context.Background(), book.ID); err != nil || located != stored || stored.Location != wantLocation {
		t.Fatalf("Locate = %+v, %v; want %+v at %s", located, err, stored, wantLocation)
	}
	read, err := store.ReadBook(context.Background(), book.ID)
	if err != nil || read != book {
		t.Fatalf("ReadBook = %+v, %v; want %+v", read, err, book)
	}
}

func TestMissingBookIsNotFound(t *testing.T) {
	store := liveStore(t)
	bookID := freshBookID()

	if _, err := store.Locate(context.Background(), bookID); !errors.Is(err, models.ErrBookNotFound) {
		t.Errorf("Locate = %v, want ErrBookNotFound", err)
	}
	if _, err := store.ReadBook(context.Background(), bookID); !errors.Is(err, models.ErrBookNotFound) {
		t.Errorf("ReadBook = %v, want ErrBookNotFound", err)
	}
}

func TestBookWithoutMarkerDoesNotExist(t *testing.T) {
	store := liveStore(t)
	book := sampleBook(freshBookID())
	for key, content := range map[string]string{bodyKey(book.ID): book.Body, headerKey(book.ID): book.Header} {
		if err := store.put(context.Background(), key, []byte(content)); err != nil {
			t.Fatalf("put %s: %v", key, err)
		}
	}

	if _, err := store.Locate(context.Background(), book.ID); !errors.Is(err, models.ErrBookNotFound) {
		t.Errorf("Locate of an unmarked book = %v, want ErrBookNotFound", err)
	}
	if bookIDs, err := store.ListBookIDs(context.Background()); err != nil || slices.Contains(bookIDs, book.ID) {
		t.Errorf("ListBookIDs = %v, %v; want no unmarked book %d", bookIDs, err, book.ID)
	}
}

func TestReadBookRejectsAPartThatNoLongerMatchesItsMarker(t *testing.T) {
	store := liveStore(t)
	book := sampleBook(freshBookID())
	if _, err := store.Store(context.Background(), book); err != nil {
		t.Fatalf("Store: %v", err)
	}
	if err := store.put(context.Background(), bodyKey(book.ID), []byte("tampered")); err != nil {
		t.Fatalf("overwrite body: %v", err)
	}

	if _, err := store.ReadBook(context.Background(), book.ID); !errors.Is(err, ErrChecksumMismatch) || !errors.Is(err, models.ErrPermanent) {
		t.Fatalf("ReadBook = %v, want a permanent ErrChecksumMismatch", err)
	}
}

func TestListBookIDsReturnsMarkedBooksInOrder(t *testing.T) {
	store := liveStore(t)
	first, second := freshBookID(), freshBookID()
	for _, bookID := range []models.BookID{second, first} {
		if _, err := store.Store(context.Background(), sampleBook(bookID)); err != nil {
			t.Fatalf("Store %d: %v", bookID, err)
		}
	}

	bookIDs, err := store.ListBookIDs(context.Background())
	if err != nil {
		t.Fatalf("ListBookIDs: %v", err)
	}
	if !slices.IsSorted(bookIDs) || !slices.Contains(bookIDs, first) || !slices.Contains(bookIDs, second) {
		t.Fatalf("ListBookIDs = %v, want a sorted list holding %d and %d", bookIDs, first, second)
	}
}

func TestUnreachableStoreIsAnErrorNotAMissingBook(t *testing.T) {
	store, err := New(Config{Endpoint: "http://127.0.0.1:1", Bucket: DefaultBucket, Region: DefaultRegion, AccessKey: devAccessKey, SecretKey: devSecretKey})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if _, err := store.Locate(ctx, 1342); err == nil || errors.Is(err, models.ErrBookNotFound) {
		t.Fatalf("Locate on an unreachable store = %v, want a non-ErrBookNotFound error", err)
	}
}

func TestConfigValidation(t *testing.T) {
	valid := Config{Endpoint: defaultTestEndpoint, Bucket: DefaultBucket, Region: DefaultRegion, AccessKey: devAccessKey, SecretKey: devSecretKey}
	if _, err := New(valid); err != nil {
		t.Fatalf("New(valid) = %v", err)
	}
	withoutKeys := valid
	withoutKeys.AccessKey = ""
	if _, err := New(withoutKeys); !errors.Is(err, ErrMissingCredentials) {
		t.Errorf("New without credentials = %v, want ErrMissingCredentials", err)
	}
	for _, endpoint := range []string{"", "garage:3900", "ftp://garage:3900"} {
		badEndpoint := valid
		badEndpoint.Endpoint = endpoint
		if _, err := New(badEndpoint); err == nil {
			t.Errorf("New with endpoint %q succeeded, want an error", endpoint)
		}
	}
}

func TestConfigFromEnvironmentUsesDefaults(t *testing.T) {
	t.Setenv(bucketVariable, "")
	t.Setenv(regionVariable, "")
	t.Setenv(accessKeyVariable, " key ")
	t.Setenv(secretKeyVariable, "secret")

	config := ConfigFromEnvironment(defaultTestEndpoint)
	want := Config{Endpoint: defaultTestEndpoint, Bucket: DefaultBucket, Region: DefaultRegion, AccessKey: "key", SecretKey: "secret"}
	if config != want {
		t.Fatalf("ConfigFromEnvironment = %+v, want %+v", config, want)
	}
}
