-- Sentences of an answer from knowledge sets that rest on no document, as a list of texts.
ALTER TABLE message ADD COLUMN loose_json TEXT NOT NULL DEFAULT '[]';
