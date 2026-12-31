-- Which application an email is about, and what we read in it. All of this is
-- worked out again after each download, because the rules get better.
CREATE TABLE email_links (
    email_id       text PRIMARY KEY REFERENCES emails ON DELETE CASCADE,
    application_id bigint REFERENCES applications ON DELETE CASCADE, -- empty when we cannot tell
    company        text NOT NULL, -- company, role and result as the email has them
    role           text NOT NULL,
    result         text NOT NULL  -- empty for an email that only belongs to the same conversation
);

CREATE INDEX email_links_application ON email_links (application_id);
