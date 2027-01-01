-- The page of a job is read only once to look for its date.
ALTER TABLE jobs ADD COLUMN date_read_at timestamptz;
