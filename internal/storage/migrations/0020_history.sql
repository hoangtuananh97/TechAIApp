-- Work that can be looked at again. All of it stays on this computer until the person deletes it.

-- A pasted text and its checked translation.
CREATE TABLE translation (
  id TEXT PRIMARY KEY,
  asked TEXT NOT NULL,  -- the language chosen for the text; empty: found out from it
  source TEXT NOT NULL, -- the language it was in
  target TEXT NOT NULL,
  text TEXT NOT NULL,
  result_json TEXT NOT NULL,
  created_at INTEGER NOT NULL -- milliseconds
) STRICT;

-- A question to a set of documents and the answer, with the words of the pieces it rests on. They stay when a document leaves the set.
CREATE TABLE knowledge_answer (
  id INTEGER PRIMARY KEY,
  set_id TEXT NOT NULL REFERENCES knowledge_set (id) ON DELETE CASCADE,
  question TEXT NOT NULL,
  reply_json TEXT NOT NULL,
  created_at INTEGER NOT NULL -- milliseconds
) STRICT;
CREATE INDEX knowledge_answer_set ON knowledge_answer (set_id, id);

-- A report that was looked at: where its files are and what was chosen. The cells of the tables are never in here, only values that were chosen as a filter.
CREATE TABLE report_seen (
  id TEXT PRIMARY KEY,
  template TEXT NOT NULL,
  name TEXT NOT NULL, -- of the template then
  path TEXT NOT NULL,
  sum TEXT NOT NULL,        -- of the content, to see a change
  choice_json TEXT NOT NULL, -- the files of other tables, what the columns mean, the period and the filters
  seen_at INTEGER NOT NULL,  -- milliseconds
  UNIQUE (template, path)
) STRICT;

-- Many readings are kept now. The one opened last is the one on the page.
ALTER TABLE reading ADD COLUMN created_at INTEGER NOT NULL DEFAULT 0; -- microseconds, as the next
ALTER TABLE reading ADD COLUMN opened_at INTEGER NOT NULL DEFAULT 0;
ALTER TABLE reading ADD COLUMN passing INTEGER NOT NULL DEFAULT 0; -- 1: made while nothing was to be kept, so it goes when the next one comes
UPDATE reading SET created_at = unixepoch() * 1000000, opened_at = unixepoch() * 1000000;
