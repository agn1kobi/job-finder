-- The exact time of the email or click that decided the result. The date alone
-- does not say which of two emails on one day is the newest.
ALTER TABLE applications ADD COLUMN result_at timestamptz;
