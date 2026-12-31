#!/bin/sh
# GitHub runs this same script on each pull request, and golangci-lint next to it.
set -eu

echo "format"
unformatted=$(gofmt -l cmd internal)
if [ -n "$unformatted" ]; then
	echo "Run gofmt -w on these files:"
	echo "$unformatted"
	exit 1
fi

echo "spaces at the end of a line"
git diff --check "$(git hash-object -t tree /dev/null)" # compared with nothing, so it looks at every line

echo "dependencies"
go mod tidy -diff

echo "vet"
go vet ./...

echo "tests"
docker compose up --detach --wait --quiet-pull # some tests need the database
go test -race -coverpkg=./... -coverprofile=coverage.out ./...

# How much of the code the tests run. Low means that something is untested.
# High does not mean that the tests are good: http://localhost:8080/health can show that.
least=65
covered=$(go tool cover -func=coverage.out | awk '/^total:/ { print int($3) }')
echo "coverage: $covered%, at least $least%"
if [ "$covered" -lt "$least" ]; then
	echo "Too little is tested. To see what: go tool cover -html=coverage.out"
	exit 1
fi

# deadcode lists functions that the program never calls, also when a test does.
# It succeeds even when it finds some, so look at what it prints. Only fakeweb
# and testdb may be there, because they exist for the tests.
echo "dead code"
unused=$(go tool deadcode ./...)
unused=$(echo "$unused" | grep -vE '^internal/(fakeweb|testdb)/' || true)
if [ -n "$unused" ]; then
	echo "Nothing uses these functions, so remove them:"
	echo "$unused"
	exit 1
fi
echo "all good"
