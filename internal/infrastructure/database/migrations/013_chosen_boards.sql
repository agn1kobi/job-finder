-- The boards that were typed by hand in boards.csv.
CREATE TEMP TABLE chosen (kvk text, board text, slug text) ON COMMIT DROP;
INSERT INTO chosen VALUES
	('51515539', 'greenhouse', 'nebius'),
	('34259528', 'greenhouse', 'adyen'),
	('83934162', 'ashby', 'clickhouse'),
	('27371517', 'ashby', 'robin-radar'),
	('88574903', 'ashby', 'eye-security'),
	('30204462', 'ashby', 'mollie'),
	('80964346', 'ashby', 'quantware'),
	('33223268', 'greenhouse', 'flowtraders'),
	('64391043', 'greenhouse', 'flexport'),
	('77835867', 'lever', 'insify'),
	('94580715', 'ashby', 'cuspai'),
	('72284404', 'ashby', 'sensorfact'),
	('70787972', 'ashby', 'blocktech'),
	('61821578', 'ashby', 'polarsteps'),
	('82179204', 'ashby', 'tebi'),
	('54601312', 'greenhouse', 'hellofresh'),
	('77251733', 'greenhouse', 'surepay'),
	('83433880', 'greenhouse', 'reddit'),
	('91227003', 'ashby', 'fidamy'),
	('81053223', 'greenhouse', 'workwize'),
	('70341648', 'greenhouse', 'knowbe4'),
	('34140161', 'greenhouse', 'nice'),
	('51208121', 'greenhouse', 'databricks'),
	('66626641', 'greenhouse', 'stripe'),
	('54656230', 'greenhouse', 'elastic'),
	('60034831', 'greenhouse', 'gitlab'),
	('01131735', 'greenhouse', 'catawiki'),
	('34116400', 'greenhouse', 'schubergphilis'),
	('66426995', 'greenhouse', 'mewssystems'),
	('56995229', 'ashby', 'bynder'),
	('70669783', 'ashby', 'wetravel'),
	('51364247', 'greenhouse', 'artefact'),
	('34336587', 'greenhouse', 'avantium'),
	('55752713', 'recruitee', 'alewijnse');

UPDATE companies SET board = chosen.board, slug = chosen.slug, checked_on = current_date
FROM chosen WHERE companies.kvk = chosen.kvk;

-- The file had shorter names than the register. With two names, every job would appear twice.
UPDATE jobs SET company = companies.name
FROM companies JOIN chosen USING (kvk) WHERE jobs.kvk = companies.kvk AND jobs.company <> companies.name;
UPDATE boards SET company = companies.name
FROM companies JOIN chosen USING (kvk) WHERE boards.kvk = companies.kvk AND boards.company <> companies.name;
