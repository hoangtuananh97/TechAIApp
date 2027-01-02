// Package daily keeps the work of a person in order: what they said or typed becomes tasks with a day and a priority, and at the end of the day
// there is a report. A model only reads the words. Days, the order and all numbers are calculated here. Nothing leaves the computer.
package daily

import (
	"database/sql"
	"errors"
	"time"

	"localai/internal/llm"
)

const (
	mostLetters = 4000 // of what is said at once
	mostTasks   = 30   // in it
	longTitle   = 300  // letters
)

var (
	ErrEmpty   = errors.New("there are no words in it")
	ErrTooLong = errors.New("the text is too long")
	ErrTooMany = errors.New("there are too many tasks at once")
	ErrGone    = errors.New("there is no such task, note or report")
	ErrDay     = errors.New("there is no such day or hour")
	ErrState   = errors.New("a task cannot be in this state")
	ErrLevel   = errors.New("there is no such priority")
	ErrKind    = errors.New("there is no such kind of task")
)

// The states of a task.
const (
	Todo  = "todo"
	Doing = "doing"
	Done  = "done"
)

// The priorities of a task.
const (
	Urgent = "urgent"
	High   = "high"
	Normal = "normal"
	Low    = "low"
)

// Who named the day of a task.
const (
	said   = "said"   // it stood in the words of the person
	ai     = "ai"     // it is only an idea
	person = "person" // they chose it
)

// What became of a note.
const (
	waiting = "waiting" // no model has read it yet
	sorted  = "sorted"
	plain   = "plain" // no model could, so each line is a task
)

var (
	levels = []string{Urgent, High, Normal, Low} // the first comes first
	kinds  = []string{"meeting", "contact", "document", "paperwork", "personal", "other"}
	states = []string{Todo, Doing, Done}
)

// Task is one thing to do. Title and Said are words of the person: text to show, nothing else.
type Task struct {
	ID    int64  `json:"id"`
	Note  int64  `json:"note"` // 0 when the person filled it in themself
	Title string `json:"title"`
	Kind  string `json:"kind"`
	Level string `json:"level"`
	State string `json:"state"`
	Day   string `json:"day"`  // 2027-01-05, or empty
	Time  string `json:"time"` // 15:00, or empty
	DueBy string `json:"due_by"`
	// Group is now, next or later, and empty for what is done. Reason says why in words for the person; it may be empty.
	Group     string     `json:"group"`
	Reason    string     `json:"reason"`
	Late      bool       `json:"late"` // a day that was promised has passed
	Said      string     `json:"said"` // the note it came from
	CreatedAt time.Time  `json:"created_at"`
	StartedAt *time.Time `json:"started_at"`
	DoneAt    *time.Time `json:"done_at"`
}

// Edit is what a person can fill in. An empty Kind or Level means the usual one.
type Edit struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
	Kind  string `json:"kind"`
	Level string `json:"level"`
	Day   string `json:"day"`
	Time  string `json:"time"`
}

// Note is what the person said or typed at once.
type Note struct {
	ID    int64  `json:"id"`
	Text  string `json:"text"`
	State string `json:"state"`
}

// View is all that the page shows.
type View struct {
	Tasks []Task `json:"tasks"`
	Notes []Note `json:"notes"` // those that wait, and those a model may try again
	// ReportDay is the newest report that was not looked at, or empty.
	ReportDay string `json:"report_day"`
}

// Options are the things that differ between the app and a test.
type Options struct {
	Now      func() time.Time // in the zone of the person
	Model    llm.Source       // for what the person waits for
	KeepDays func() int
}

// Desk is safe for use from several goroutines.
type Desk struct {
	db  *sql.DB
	o   Options
	one chan struct{} // full while a model sorts
}

// New returns the tasks in a database.
func New(db *sql.DB, o Options) *Desk { return &Desk{db: db, o: o, one: make(chan struct{}, 1)} }
