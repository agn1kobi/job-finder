-- Sister companies share a jobs page, so one job was suggested under both. The same link and
-- role is the same job. Only a suggestion that you did nothing with is removed.
CREATE TEMP TABLE suggested ON COMMIT DROP AS
SELECT applications.id, applications.company, lower(applications.role) AS role, stage,
	coalesce(jobs.url, substring(applications.note FROM 'https?://\S+')) AS url
FROM applications LEFT JOIN jobs ON jobs.id = job_id;

DELETE FROM applications USING suggested AS extra, suggested AS kept
WHERE applications.id = extra.id AND extra.stage = 'to apply'
	AND NOT EXISTS (SELECT 1 FROM email_links WHERE application_id = extra.id)
	AND kept.id <> extra.id AND kept.url = extra.url AND extra.url <> '' AND kept.role = extra.role
	AND (kept.stage <> 'to apply' OR kept.id < extra.id);
