ALTER TABLE applications
	ADD COLUMN company_id bigint REFERENCES companies, -- empty when the company is not known for sure
	ADD COLUMN job_id bigint REFERENCES jobs; -- empty when it did not start from a job we found

UPDATE applications SET job_id = found.id, company_id = found.company_id, note = trim(BOTH ' ;' FROM replace(note, found.url, ''))
FROM (SELECT url, min(id) AS id, min(company_id) AS company_id FROM jobs GROUP BY url HAVING count(*) = 1) AS found
WHERE found.url = substring(note FROM 'https?://\S+');

UPDATE applications SET company_id = found.id
FROM (SELECT kvk, min(id) AS id FROM companies WHERE kvk <> '' GROUP BY kvk HAVING count(*) = 1) AS found
WHERE applications.company_id IS NULL AND found.kvk = applications.kvk;

UPDATE applications SET company_id = found.id
FROM (
	SELECT lower(trim(regexp_replace(name, '\m[bn]\.?v\.?(\s|$)', ' ', 'gi'))) AS name, min(id) AS id
	FROM companies GROUP BY 1 HAVING count(*) = 1
) AS found
WHERE applications.company_id IS NULL AND found.name = lower(applications.company);

ALTER TABLE applications ALTER COLUMN kvk SET DEFAULT ''; -- goes together with the other old columns
