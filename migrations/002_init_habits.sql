CREATE TABLE habits
(
    id          SERIAL PRIMARY KEY,
    user_id     INT  NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title       TEXT NOT NULL,
    description TEXT,
    frequency   TEXT NOT NULL,
    created_at  TIMESTAMP DEFAULT now()
);