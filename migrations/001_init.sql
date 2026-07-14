-- migrations/001_init.sql
-- Schema for the URL Shortener service

-- Named sequence used to generate IDs *before* insert,
-- so we can Base62-encode the ID and use it as the short_code
-- in the same INSERT statement (no insert-then-update needed).
CREATE SEQUENCE IF NOT EXISTS url_id_seq START 1;

CREATE TABLE IF NOT EXISTS urls (
    id           BIGINT       PRIMARY KEY DEFAULT nextval('url_id_seq'),
    original_url TEXT         NOT NULL,
    short_code   TEXT         NOT NULL,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- Unique index on short_code for O(1) lookups and alias conflict detection.
CREATE UNIQUE INDEX IF NOT EXISTS idx_urls_short_code ON urls(short_code);

-- Index on original_url for fast duplicate URL detection.
CREATE INDEX IF NOT EXISTS idx_urls_original_url ON urls(original_url);
