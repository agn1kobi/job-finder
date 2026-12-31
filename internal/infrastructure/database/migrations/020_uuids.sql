-- The time in each new id is one second later than in the one before, so the order stays the same.
ALTER TABLE companies ADD COLUMN uuid uuid;
UPDATE companies SET uuid = uuidv7(make_interval(secs => id - (SELECT max(id) FROM companies)));
ALTER TABLE jobs ADD COLUMN uuid uuid, ADD COLUMN company uuid;
UPDATE jobs SET uuid = uuidv7(make_interval(secs => jobs.id - (SELECT max(id) FROM jobs))), company = companies.uuid
FROM companies WHERE companies.id = company_id;
ALTER TABLE applications ADD COLUMN uuid uuid, ADD COLUMN company_uuid uuid, ADD COLUMN job_uuid uuid;
UPDATE applications SET uuid = uuidv7(make_interval(secs => id - (SELECT max(id) FROM applications))),
	company_uuid = (SELECT uuid FROM companies WHERE id = company_id), job_uuid = (SELECT uuid FROM jobs WHERE id = job_id);
ALTER TABLE boards ADD COLUMN company uuid;
UPDATE boards SET company = companies.uuid FROM companies WHERE companies.id = company_id;
ALTER TABLE email_links ADD COLUMN application uuid;
UPDATE email_links SET application = applications.uuid FROM applications WHERE applications.id = application_id;

ALTER TABLE email_links DROP COLUMN application_id;
ALTER TABLE boards DROP COLUMN company_id;
ALTER TABLE applications DROP COLUMN company_id, DROP COLUMN job_id, DROP COLUMN id;
ALTER TABLE jobs DROP COLUMN company_id, DROP COLUMN id;
ALTER TABLE companies DROP COLUMN id;

ALTER TABLE companies RENAME COLUMN uuid TO id;
ALTER TABLE companies ADD PRIMARY KEY (id), ALTER COLUMN id SET DEFAULT uuidv7();

ALTER TABLE jobs RENAME COLUMN uuid TO id;
ALTER TABLE jobs RENAME COLUMN company TO company_id;
ALTER TABLE jobs ADD PRIMARY KEY (id), ALTER COLUMN id SET DEFAULT uuidv7(),
	ALTER COLUMN company_id SET NOT NULL, ADD FOREIGN KEY (company_id) REFERENCES companies;
CREATE UNIQUE INDEX jobs_same ON jobs (company_id, md5(role || ' ' || url || ' ' || location));

ALTER TABLE applications RENAME COLUMN uuid TO id;
ALTER TABLE applications RENAME COLUMN company_uuid TO company_id;
ALTER TABLE applications RENAME COLUMN job_uuid TO job_id;
ALTER TABLE applications ADD PRIMARY KEY (id), ALTER COLUMN id SET DEFAULT uuidv7(),
	ADD FOREIGN KEY (company_id) REFERENCES companies, ADD FOREIGN KEY (job_id) REFERENCES jobs;

ALTER TABLE boards RENAME COLUMN company TO company_id;
ALTER TABLE boards ADD PRIMARY KEY (company_id), ADD FOREIGN KEY (company_id) REFERENCES companies;

ALTER TABLE email_links RENAME COLUMN application TO application_id;
ALTER TABLE email_links ADD FOREIGN KEY (application_id) REFERENCES applications ON DELETE CASCADE;
CREATE INDEX email_links_application ON email_links (application_id);
