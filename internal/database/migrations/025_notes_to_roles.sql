-- Most notes about a company were about one role there. Only a work permit is about the whole company.
CREATE TEMP TABLE role_notes ON COMMIT DROP AS
SELECT id AS company_id, name AS company, note,
	note ~ '^(already )?applied:' AS applied, note LIKE 'exclude:%' AS unsure,
	coalesce(substring(note FROM '(?i)^([^:;]*(?:engineer|developer|modeller|analyst|stack)[^:;]*): '), '') AS role
FROM companies WHERE note <> '' AND note !~* 'no work permit';

-- When the application is in the list already, the note says nothing new.
DELETE FROM role_notes WHERE (applied OR unsure)
	AND company_id IN (SELECT company_id FROM applications WHERE stage NOT IN ('to apply', 'skipped'));
DELETE FROM role_notes USING applications
WHERE applications.company_id = role_notes.company_id AND role_notes.role <> '' AND lower(applications.role) = lower(role_notes.role);

INSERT INTO applications (company, company_id, role, stage, note)
SELECT company, company_id, role,
	CASE WHEN applied THEN 'rejected' WHEN unsure THEN 'to apply' ELSE 'skipped' END, -- no email ever came
	CASE WHEN role = '' THEN note ELSE substr(note, length(role) + 3) END
FROM role_notes;

UPDATE companies SET note = '' WHERE note <> '' AND note !~* 'no work permit';
