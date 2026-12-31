ALTER TABLE applications
	ADD COLUMN stage text NOT NULL DEFAULT 'to apply'
		CHECK (stage IN ('to apply', 'applied', 'in progress', 'rejected', 'closed', 'skipped')),
	ADD COLUMN stage_at timestamptz; -- of the email or click that decided the stage, empty when unknown

UPDATE applications SET
	stage = CASE
		WHEN status = 'to apply' THEN 'to apply'
		WHEN status = 'skip' THEN 'skipped'
		WHEN result IN ('', 'waiting', 'no email found') THEN 'applied'
		WHEN result LIKE 'rejected%' THEN 'rejected'
		WHEN result IN ('vacancy closed', 'not a sponsor') THEN 'closed'
		ELSE 'in progress'
	END,
	stage_at = coalesce(result_at, result_date::timestamp AT TIME ZONE 'UTC'),
	-- Before the rest, because a link at the start of a note runs until the next space.
	note = CASE
		WHEN result IN ('', 'waiting', 'no email found', 'rejected', 'interviewing', 'in progress') THEN note
		ELSE concat_ws('; ', result, nullif(note, ''))
	END;

-- Nothing uses these from now on. They go in a later step, because the old version still
-- reads them while the new one goes online.
ALTER TABLE applications ALTER COLUMN status SET DEFAULT 'to apply', ALTER COLUMN result SET DEFAULT '';
