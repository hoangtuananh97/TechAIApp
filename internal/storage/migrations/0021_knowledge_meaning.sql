-- What a piece of a document means, as numbers of a model. Made again whenever another model is chosen.
CREATE TABLE knowledge_vector (
  id INTEGER PRIMARY KEY AUTOINCREMENT, -- never used twice, so that an index can tell what is new from it alone
  piece_id INTEGER NOT NULL UNIQUE REFERENCES knowledge_piece (id) ON DELETE CASCADE,
  model TEXT NOT NULL,
  vector BLOB NOT NULL -- 4 bytes for each number, the lowest first; empty: the model cannot read this piece
) STRICT;
