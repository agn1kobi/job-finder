-- The app decides whether a jobs page is broken. This only remembers the answer, to filter on it.
ALTER TABLE boards ADD COLUMN broken boolean NOT NULL DEFAULT false;
UPDATE boards SET broken = failures >= 3 OR (failures = 0 AND empty_since IS NOT NULL AND last_jobs > 0);
