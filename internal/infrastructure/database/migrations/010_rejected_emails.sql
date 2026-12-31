-- Emails whose proposed change you rejected. They never propose one again.
CREATE TABLE rejected_emails (
    email_id    text PRIMARY KEY REFERENCES emails ON DELETE CASCADE,
    rejected_at timestamptz NOT NULL DEFAULT now()
);
