CREATE TABLE IF NOT EXISTS users
(
    id SERIAL PRIMARY KEY,
    chat_id BIGINT NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS
    links
(
    id SERIAL PRIMARY KEY,
    chat_id BIGINT NOT NULL REFERENCES users (chat_id) ON DELETE CASCADE,
    link TEXT NOT NULL,
    tags TEXT[],
    filters TEXT[]
    );

CREATE UNIQUE INDEX IF NOT EXISTS unique_id_link ON links (chat_id, link);
