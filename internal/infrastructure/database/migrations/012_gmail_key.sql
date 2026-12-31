CREATE TABLE gmail_key (
    only_one boolean PRIMARY KEY DEFAULT true CHECK (only_one),
    sealed bytea NOT NULL,
    saved_at timestamptz NOT NULL DEFAULT now()
);
