-- A duplicate is the same job as its original. It stays, so that it is not suggested again and you can undo it.
ALTER TABLE applications ADD COLUMN original_id uuid REFERENCES applications ON DELETE SET NULL CHECK (original_id <> id);
CREATE INDEX applications_original ON applications (original_id);
