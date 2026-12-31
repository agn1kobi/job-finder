-- Every email we downloaded. raw is Google's whole answer: the other columns
-- come from it, so we can read them again in a better way later.
CREATE TABLE emails (
    id           text PRIMARY KEY, -- from Gmail
    thread_id    text NOT NULL,
    sent_at      timestamptz NOT NULL,
    from_name    text NOT NULL,
    from_address text NOT NULL,
    subject      text NOT NULL,
    body         text NOT NULL,
    raw          json NOT NULL,
    stored_at    timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX emails_sent_at ON emails (sent_at);
