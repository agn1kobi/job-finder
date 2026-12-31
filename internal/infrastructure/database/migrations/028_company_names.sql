-- A company has one name, and other names that you or its emails use. Each application had its own copy.
CREATE TABLE company_names (
	id uuid PRIMARY KEY DEFAULT uuidv7(),
	company_id uuid NOT NULL REFERENCES companies (id) ON DELETE CASCADE,
	name text NOT NULL,
	UNIQUE (company_id, name)
);

INSERT INTO company_names (company_id, name)
SELECT DISTINCT company_id, company FROM applications JOIN companies ON companies.id = company_id
WHERE lower(company) <> lower(name);

-- The version before this one still uses the column, so it can only go after this one is online.
ALTER TABLE applications ALTER COLUMN company SET DEFAULT '';
