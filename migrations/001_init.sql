-- migrations/001_init.sql
-- Schema for the URL Shortener service

CREATE SEQUENCE IF NOT EXISTS url_id_seq START 1;

CREATE TABLE IF NOT EXISTS urls (
    id              BIGINT       PRIMARY KEY DEFAULT nextval('url_id_seq'),
    original_url    TEXT         NOT NULL,
    short_code      TEXT         NOT NULL,
    is_custom_alias BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- Unique index on short_code for O(1) lookups and alias conflict detection.
CREATE UNIQUE INDEX IF NOT EXISTS idx_urls_short_code ON urls(short_code);

-- Partial Unique Index on original_url:
-- Prevents concurrent requests from generating multiple auto-generated short codes
-- for the exact same long URL (Race Condition fix).
-- By using 'WHERE is_custom_alias = FALSE', we still allow users to create 
-- unlimited custom aliases for URLs that are already in the database.
CREATE UNIQUE INDEX IF NOT EXISTS idx_urls_original_url_auto ON urls(original_url) WHERE is_custom_alias = FALSE;
