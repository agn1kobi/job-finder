-- Work that goes on after the page is closed.
CREATE TABLE tasks (
	id          uuid PRIMARY KEY DEFAULT uuidv7(),
	kind        text NOT NULL CHECK (kind IN ('email', 'jobs', 'websites')),
	part        integer NOT NULL DEFAULT 0,
	tries       integer NOT NULL DEFAULT 0,
	done        integer NOT NULL DEFAULT 0,
	total       integer NOT NULL DEFAULT 0,
	found       integer NOT NULL DEFAULT 0,
	problem     text NOT NULL DEFAULT '',
	started_at  timestamptz NOT NULL DEFAULT now(),
	touched_at  timestamptz NOT NULL DEFAULT now(),
	finished_at timestamptz
);
-- So a double click starts nothing twice.
CREATE UNIQUE INDEX tasks_running ON tasks (kind) WHERE finished_at IS NULL;
