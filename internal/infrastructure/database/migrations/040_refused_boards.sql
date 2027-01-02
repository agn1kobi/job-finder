ALTER TABLE boards ADD COLUMN refused boolean NOT NULL DEFAULT false;
UPDATE boards SET refused = problem ~ ': (401|403|406|429) ';
