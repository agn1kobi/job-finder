ALTER TABLE companies DROP CONSTRAINT companies_proof_check,
    ADD CONSTRAINT companies_proof_check CHECK (proof IN ('', 'name', 'kvk', 'you'));
