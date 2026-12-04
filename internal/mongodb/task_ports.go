package mongodb

import (
	"boogle-engine/internal/control"
	"boogle-engine/internal/tasks"
)

var (
	_ tasks.Queue               = TaskQueue{}
	_ control.TaskBoard         = TaskQueue{}
	_ control.IndexedBookLister = TaskQueue{}
	_ control.TaskLedger        = TaskQueue{}
)
