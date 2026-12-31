#!/usr/bin/env bash
# Measures how good the tests are, for the health page. It does nothing when
# this version of main was measured before.
set -euo pipefail
cd "$(dirname "$0")/.."

sql() { docker compose exec -T database psql --username job-finder --set ON_ERROR_STOP=1 --quiet --tuples-only --no-align --command "$1"; }

commit=$(git rev-parse --short main)
if [ -n "$(sql "SELECT 1 FROM measurements WHERE commit = '$commit' LIMIT 1")" ]; then
	echo "$commit was measured before"
	exit
fi

# Work on a copy of main, so that what you are changing now does not count.
copy=$(mktemp -d)
trap 'rm -rf "$copy"' EXIT
git archive main | tar --extract --directory "$copy"
export COMPOSE_PROJECT_NAME=job-finder # the copy uses the same database server
measure() {
	cd "$copy"
	go test -coverpkg=./... -coverprofile=coverage.out ./... > /dev/null
	echo "coverage $(go tool cover -func=coverage.out | awk '/^total:/ { print $3 }')"
	for package in applog health joblist mail vacancy; do
		echo "$package $(go run github.com/go-gremlins/gremlins/cmd/gremlins@v0.10.2 unleash "./internal/$package" | awk '/^Test efficacy/ { print $3 }')"
	done
}
results=$(measure)
echo "$results"

# A mutation test that takes too long is stopped, and leaves its test database
# behind. Remove those, but not one that a test is using right now.
docker compose exec -T database psql --username job-finder --quiet << 'SQL'
SELECT format('DROP DATABASE %I', datname) FROM pg_database
WHERE datname LIKE 'test\_%' AND datname NOT IN (SELECT datname FROM pg_stat_activity WHERE datname IS NOT NULL)
\gexec
SQL

# Save everything at once: "coverage 79.8%" becomes ('coverage', 79.8, 'commit').
values=$(echo "$results" | sed -E "s/^([a-z]+) ([0-9.]+)%$/('\\1', \\2, '$commit')/" | paste --serial --delimiters ,)
sql "INSERT INTO measurements (name, percent, commit) VALUES $values"
