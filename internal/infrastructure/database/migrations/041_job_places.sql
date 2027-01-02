-- From the page of the job itself. The location of a job stays as its jobs page has it, because that is
-- how the next refresh recognises the job.
ALTER TABLE jobs ADD COLUMN place text NOT NULL DEFAULT '';
