-- The websites a person follows, their topics, and the articles that were found. A number is never used again: the page and work that is under way
-- know things by it.
CREATE TABLE news_site (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  address TEXT NOT NULL,
  key TEXT NOT NULL UNIQUE, -- of the address
  host TEXT NOT NULL,
  subdomains INTEGER NOT NULL DEFAULT 0,
  also_json TEXT NOT NULL DEFAULT '[]', -- other hosts the person allowed for this website
  source TEXT NOT NULL, -- the address that is read
  by_links INTEGER NOT NULL DEFAULT 0, -- 1: it has no feed, links are compared
  error TEXT NOT NULL DEFAULT '',
  moved TEXT NOT NULL DEFAULT '', -- the host it leads to now, which nobody allowed yet
  tried_at INTEGER NOT NULL DEFAULT 0,
  looked_at INTEGER NOT NULL DEFAULT 0, -- the last time that worked
  added_at INTEGER NOT NULL
) STRICT;

-- What a website listed before, also when the article is gone here: a part of the hash of its address.
CREATE TABLE news_known (
  site INTEGER NOT NULL REFERENCES news_site (id) ON DELETE CASCADE,
  hash INTEGER NOT NULL,
  PRIMARY KEY (site, hash)
) STRICT, WITHOUT ROWID;

CREATE TABLE news_item (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  url TEXT NOT NULL,
  key TEXT NOT NULL UNIQUE,
  host TEXT NOT NULL,
  title TEXT NOT NULL,
  about TEXT NOT NULL,
  picture TEXT NOT NULL DEFAULT '', -- its address; empty when there is none that can be shown
  at INTEGER NOT NULL,
  guessed INTEGER NOT NULL DEFAULT 0, -- 1: at is when the app saw it
  seen INTEGER NOT NULL DEFAULT 0,
  summary_json TEXT NOT NULL DEFAULT ''
) STRICT;
CREATE INDEX news_item_at ON news_item (at);

-- The pictures that were looked at, made small.
CREATE TABLE news_picture (
  item INTEGER PRIMARY KEY REFERENCES news_item (id) ON DELETE CASCADE,
  jpeg BLOB NOT NULL
) STRICT;

CREATE TABLE news_item_site (
  item INTEGER NOT NULL REFERENCES news_item (id) ON DELETE CASCADE,
  site INTEGER NOT NULL REFERENCES news_site (id) ON DELETE CASCADE,
  PRIMARY KEY (item, site)
) STRICT, WITHOUT ROWID;
CREATE INDEX news_item_site_site ON news_item_site (site);

CREATE TABLE news_topic (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL,
  words TEXT NOT NULL -- as they were typed
) STRICT;

CREATE TABLE news_item_topic (
  topic INTEGER NOT NULL REFERENCES news_topic (id) ON DELETE CASCADE,
  item INTEGER NOT NULL REFERENCES news_item (id) ON DELETE CASCADE,
  PRIMARY KEY (topic, item)
) STRICT, WITHOUT ROWID;
CREATE INDEX news_item_topic_item ON news_item_topic (item);
