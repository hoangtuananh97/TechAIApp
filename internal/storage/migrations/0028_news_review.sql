-- What the model said about an article when the person asked it to look at the news; empty when it was not asked about this one.
ALTER TABLE news_item ADD COLUMN review_json TEXT NOT NULL DEFAULT '';
