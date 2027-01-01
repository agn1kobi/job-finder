CREATE TABLE letters (
	application_id uuid PRIMARY KEY REFERENCES applications ON DELETE CASCADE,
	job            text NOT NULL,
	letter         text NOT NULL
);
