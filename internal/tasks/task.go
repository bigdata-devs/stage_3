// Package tasks is the shared task list of the cluster (DECISIONS.md #16): workers find work by
// claiming tasks under a lease, report completion with the fencing token of their claim, and a task
// whose worker vanished is claimed again once its lease expires.
package tasks

import (
	"errors"
	"time"

	"boogle-engine/internal/models"
)

// Kind is one step of the pipeline of a book, or the publication of an index snapshot.
type Kind string

const (
	KindIngest Kind = "ingest"
	KindIndex  Kind = "index"
	// KindPublish publishes an index snapshot for Design A (DECISIONS.md #25). Its task carries the
	// snapshot sequence where the other kinds carry a book ID, so publish:14 publishes snapshot 14.
	KindPublish Kind = "publish"
)

// BookKinds are the kinds whose tasks belong to a book.
var BookKinds = []Kind{KindIngest, KindIndex}

// State is where a task stands on the shared list.
type State string

const (
	StatePending State = "pending"
	StateClaimed State = "claimed"
	StateDone    State = "done"
	StateFailed  State = "failed"
)

// ErrLeaseLost reports that a task was claimed again after its lease expired, so the caller's
// claim no longer allows changing it.
var ErrLeaseLost = errors.New("the task lease was lost to a later claim")

// ID names a task: one per kind and book.
type ID string

// IDFor returns the ID of the kind step of book bookID, such as ingest:1342.
func IDFor(kind Kind, bookID models.BookID) ID {
	return ID(string(kind) + ":" + bookID.String())
}

// Task is one task as a worker claimed it. Token is the fencing token of that claim and Attempts
// counts every claim of the task, this one included.
type Task struct {
	ID       ID
	Kind     Kind
	BookID   models.BookID
	Owner    string
	Token    int64
	Attempts int
}

// Step is the state of one step of a book; Elapsed is the duration of its successful claim.
type Step struct {
	State   State
	Elapsed time.Duration
}

// Pipeline is the progress of one book through its steps. A step never submitted has an empty
// State.
type Pipeline struct {
	Ingest Step
	Index  Step
}

// Outcome summarises a pipeline for whoever is waiting on it.
type Outcome string

const (
	OutcomeIndexed    Outcome = "indexed"
	OutcomeFailed     Outcome = "failed"
	OutcomeInProgress Outcome = "in_progress"
)

// Outcome is indexed once the index step is done, failed once any step failed, and in progress
// otherwise.
func (pipeline Pipeline) Outcome() Outcome {
	if pipeline.Index.State == StateDone {
		return OutcomeIndexed
	}
	if pipeline.Ingest.State == StateFailed || pipeline.Index.State == StateFailed {
		return OutcomeFailed
	}
	return OutcomeInProgress
}

func nextKind(kind Kind) (Kind, bool) {
	if kind == KindIngest {
		return KindIndex, true
	}
	return "", false
}
