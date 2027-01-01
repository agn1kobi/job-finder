-- Work waits in the queue until its first part starts.
ALTER TABLE tasks ADD COLUMN waiting boolean NOT NULL DEFAULT true;
UPDATE tasks SET waiting = false;
