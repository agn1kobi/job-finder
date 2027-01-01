-- The exact moment, when it is known. date_applied stays, because older applications only have a day.
ALTER TABLE applications ADD COLUMN applied_at timestamptz;

UPDATE applications SET applied_at = confirmed.sent_at
FROM (
	SELECT application_id, min(sent_at) AS sent_at
	FROM email_links JOIN emails ON emails.id = email_id JOIN applications ON applications.id = application_id
	WHERE result = 'waiting' AND date_applied IN ((sent_at AT TIME ZONE 'UTC')::date, (sent_at AT TIME ZONE 'Europe/Amsterdam')::date)
	GROUP BY application_id
) AS confirmed
WHERE applications.id = confirmed.application_id;
