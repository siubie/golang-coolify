CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE tasks (
    id    uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    title text    NOT NULL,
    done  boolean NOT NULL DEFAULT false
);
