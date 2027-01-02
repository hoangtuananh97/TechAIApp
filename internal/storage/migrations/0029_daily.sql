-- What a person said or typed about their work, the tasks that came out of it, and the reports of their days.
CREATE TABLE daily_note (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  text TEXT NOT NULL,
  state TEXT NOT NULL CHECK (state IN ('waiting', 'sorted', 'plain')), -- plain: no model could read it, each line is a task
  created_at INTEGER NOT NULL
) STRICT;

CREATE TABLE daily_task (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  note INTEGER REFERENCES daily_note (id) ON DELETE CASCADE, -- null: the person filled it in themself
  title TEXT NOT NULL,
  kind TEXT NOT NULL,
  level TEXT NOT NULL,
  state TEXT NOT NULL DEFAULT 'todo' CHECK (state IN ('todo', 'doing', 'done')),
  day TEXT NOT NULL DEFAULT '', -- 2027-01-05 where the person is, or empty
  time TEXT NOT NULL DEFAULT '', -- 15:00, or empty
  due_by TEXT NOT NULL DEFAULT '' CHECK (due_by IN ('', 'said', 'ai', 'person')), -- who named the day
  touched INTEGER NOT NULL DEFAULT 0, -- 1: the person changed it, so no model does any more
  created_at INTEGER NOT NULL,
  started_at INTEGER,
  done_at INTEGER
) STRICT;
CREATE INDEX daily_task_note ON daily_task (note);
CREATE INDEX daily_task_done ON daily_task (done_at);

CREATE TABLE daily_report (
  day TEXT PRIMARY KEY,
  facts_json TEXT NOT NULL,
  overview TEXT NOT NULL DEFAULT '',
  made_at INTEGER NOT NULL,
  seen INTEGER NOT NULL DEFAULT 0
) STRICT, WITHOUT ROWID;

-- What a notification of the system told already. At is the moment it was about, so another hour for a task is told again.
CREATE TABLE daily_told (
  what TEXT NOT NULL, -- morning, task 12, report 2027-01-05
  at TEXT NOT NULL, -- 2027-01-05 15:00
  PRIMARY KEY (what, at)
) STRICT, WITHOUT ROWID;
