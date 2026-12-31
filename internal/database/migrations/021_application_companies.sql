-- 018 already linked the names that fit exactly one company. A guess could link the wrong
-- one, so the others become companies outside the register.
INSERT INTO companies (name, kvk, on_register)
SELECT min(company), '', false FROM applications WHERE company_id IS NULL GROUP BY lower(company)
ON CONFLICT DO NOTHING;

UPDATE applications SET company_id = companies.id
FROM companies
WHERE company_id IS NULL AND kvk = '' AND lower(name) = lower(company);
