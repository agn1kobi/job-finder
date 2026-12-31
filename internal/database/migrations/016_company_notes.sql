ALTER TABLE companies
	ADD COLUMN avoid boolean NOT NULL DEFAULT false, -- never suggest a job there
	ADD COLUMN note text NOT NULL DEFAULT '';

-- Some applications were not about a job, but a note about the whole company.
CREATE TEMP TABLE notes ON COMMIT DROP AS
SELECT id, company, status IN ('exclude', 'already applied') AS avoid,
	concat_ws(': ', nullif(status, 'skip'), nullif(nullif(role, '(company)'), ''), nullif(note, '')) AS note
FROM applications
WHERE status IN ('exclude', 'already applied')
	OR (role IN ('', '(company)') AND (status = 'skip' OR result = 'see role rows'));

-- Only when exactly one company has this name. Otherwise it becomes a company outside the register.
CREATE TEMP TABLE same_name ON COMMIT DROP AS
SELECT notes.id, min(companies.id) AS company_id
FROM notes JOIN companies ON lower(notes.company) = lower(trim(regexp_replace(companies.name, '\m[bn]\.?v\.?(\s|$)', ' ', 'gi')))
GROUP BY notes.id HAVING count(*) = 1;

INSERT INTO companies (name, kvk, on_register)
SELECT DISTINCT company, '', false FROM notes WHERE id NOT IN (SELECT id FROM same_name)
ON CONFLICT DO NOTHING;
INSERT INTO same_name SELECT notes.id, companies.id FROM notes JOIN companies ON name = company AND kvk = ''
WHERE notes.id NOT IN (SELECT id FROM same_name);

UPDATE companies SET avoid = found.avoid, note = found.note
FROM (SELECT company_id, bool_or(avoid) AS avoid, string_agg(note, '; ' ORDER BY notes.id) AS note
	FROM notes JOIN same_name USING (id) GROUP BY company_id) AS found
WHERE companies.id = found.company_id;

DELETE FROM applications WHERE id IN (SELECT id FROM same_name);
UPDATE applications SET role = '' WHERE role = '(company)';
