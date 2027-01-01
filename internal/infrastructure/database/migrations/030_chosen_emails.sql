-- Emails that you put at an application yourself. The other links are worked out again after each download.
CREATE TABLE chosen_emails (
	email_id       text PRIMARY KEY REFERENCES emails ON DELETE CASCADE,
	application_id uuid NOT NULL REFERENCES applications ON DELETE CASCADE
);
CREATE INDEX chosen_emails_application ON chosen_emails (application_id);
