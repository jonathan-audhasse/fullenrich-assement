CREATE TABLE enrichment (
    id         uuid PRIMARY KEY,
    first_name text        NOT NULL,
    last_name  text        NOT NULL,
    domain     text        NOT NULL,
    fields     text[]      NOT NULL, -- asked fields: email, phone
    email      text        NOT NULL DEFAULT '',
    phone      text        NOT NULL DEFAULT '',
    status     text        NOT NULL,
    error      text        NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- Each provider has a pool of credits. A provider call costs one credit only when it returns data.
CREATE TABLE provider_credit (
    provider text PRIMARY KEY,
    credits  int  NOT NULL CHECK (credits >= 0)
);

INSERT INTO provider_credit (provider, credits) VALUES
    ('alpha', 10),
    ('beta', 10);
