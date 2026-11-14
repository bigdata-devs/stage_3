package tasks

import (
	"context"
	"time"

	"boogle-engine/internal/models"
)

// Queue is the shared task list. Every change of a claimed task presents the task as it was
// claimed and fails with ErrLeaseLost when a later claim replaced it. Times are the store's.
type Queue interface {
	// Submit adds a pending task of kind for every book that has none and leaves existing tasks
	// untouched; it returns how many tasks it added.
	Submit(ctx context.Context, kind Kind, bookIDs []models.BookID) (int, error)
	// Claim takes the oldest pending task of kind whose wait is over, or a claimed one whose lease
	// expired, for owner during lease. It reports false when there is none.
	Claim(ctx context.Context, kind Kind, owner string, lease time.Duration) (Task, bool, error)
	Renew(ctx context.Context, task Task, lease time.Duration) error
	Complete(ctx context.Context, task Task) error
	// Retry puts the task back as pending, claimable again after delay.
	Retry(ctx context.Context, task Task, reason string, delay time.Duration) error
	Fail(ctx context.Context, task Task, reason string) error
}

// Handler does the work of one task for a book.
type Handler func(ctx context.Context, bookID models.BookID) error
