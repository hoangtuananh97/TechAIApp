-- A piece names all headings above it now, and Chinese and Japanese can be found by their words. What was read before is brought up to date in the background.
ALTER TABLE knowledge_source ADD COLUMN stale INTEGER NOT NULL DEFAULT 0; -- 1: read by an earlier version; 2: the same, and its original is not there any more
UPDATE knowledge_source SET stale = 1 WHERE error_code = '';
