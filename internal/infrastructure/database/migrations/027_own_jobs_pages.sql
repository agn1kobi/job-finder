-- Some companies had a page of somebody else as their website or jobs page: a job site, a shop
-- for domains, or the maker of their jobs page. isOfSomebodyElse refuses those now.
-- These companies count as not checked, so that the next search looks for the right page.
CREATE TEMP TABLE wrong_pages ON COMMIT DROP AS
WITH hosts AS (
	SELECT id, name,
		lower(substring(website FROM '^https?://([^/:?#]+)')) AS site,
		lower(CASE board
			WHEN 'page' THEN substring(slug FROM '^https?://([^/:?#]+)')
			WHEN 'teamtailor' THEN slug
		END) AS page
	FROM companies
), others AS (
	SELECT id, site ~ shared AND strpos(lower(name), substring(site FROM '([^.]+)\.[^.]+$')) = 0 AS wrong_site,
		page ~ shared AND strpos(lower(name), substring(page FROM '([^.]+)\.[^.]+$')) = 0 AS wrong_page
	FROM hosts, (VALUES ('(^|\.)(linkedin|indeed|glassdoor|facebook|instagram|youtube|brandbucket)\.(com|nl)$|^((www|careers?|jobs)\.)?(recruitee\.com|teamtailor\.com|homerun\.co|personio\.(com|de))$')) AS list (shared)
)
SELECT id, coalesce(wrong_site, false) AS wrong_site FROM others WHERE wrong_site OR wrong_page;

UPDATE companies SET board = '', slug = '', checked_on = NULL,
	website = CASE WHEN wrong_site THEN '' ELSE website END,
	proof = CASE WHEN wrong_site THEN '' ELSE proof END
FROM wrong_pages WHERE companies.id = wrong_pages.id;

DELETE FROM boards USING wrong_pages WHERE company_id = wrong_pages.id;
UPDATE jobs SET open = false FROM wrong_pages WHERE company_id = wrong_pages.id AND open;
