ALTER TABLE jobs ADD COLUMN company_id bigint REFERENCES companies;
UPDATE jobs SET company_id = companies.id FROM companies WHERE companies.name = jobs.company AND companies.kvk = jobs.kvk;
ALTER TABLE jobs ALTER COLUMN company_id SET NOT NULL;
DROP INDEX jobs_same;
ALTER TABLE jobs DROP COLUMN company, DROP COLUMN kvk;
CREATE UNIQUE INDEX jobs_same ON jobs (company_id, md5(role || ' ' || url || ' ' || location));

ALTER TABLE boards ADD COLUMN company_id bigint REFERENCES companies;
UPDATE boards SET company_id = companies.id FROM companies WHERE companies.name = boards.company AND companies.kvk = boards.kvk;
ALTER TABLE boards DROP COLUMN company, DROP COLUMN kvk, DROP COLUMN address;
ALTER TABLE boards ADD PRIMARY KEY (company_id);
