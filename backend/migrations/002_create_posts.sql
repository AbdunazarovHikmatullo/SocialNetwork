CREATE TABLE IF NOT EXISTS posts (
    id              BIGSERIAL PRIMARY KEY,
    author_id       BIGINT  NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    context TEXT    NOT NULL,
    image           TEXT,
    created_at      TIMESTAMPTZ DEFAULT now()
);
