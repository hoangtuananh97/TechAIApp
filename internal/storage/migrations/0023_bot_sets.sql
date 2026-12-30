-- The knowledge sets an assistant looks into before it answers. None means that it looks into none.
CREATE TABLE bot_set (
  bot_id TEXT NOT NULL REFERENCES bot (id) ON DELETE CASCADE,
  set_id TEXT NOT NULL REFERENCES knowledge_set (id) ON DELETE CASCADE,
  PRIMARY KEY (bot_id, set_id)
) STRICT;
CREATE INDEX bot_set_set ON bot_set (set_id);
