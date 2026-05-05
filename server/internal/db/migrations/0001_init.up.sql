CREATE TABLE candidates (
    id         BIGSERIAL    PRIMARY KEY,
    first_name TEXT         NOT NULL,
    last_name  TEXT         NOT NULL,
    email      TEXT         NOT NULL UNIQUE,
    phone      TEXT         NOT NULL,
    picture    TEXT         NOT NULL,
    skills     TEXT[]       NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_candidates_email ON candidates(email);
