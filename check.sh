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

echo "vet"
go vet ./...

echo "tests"
docker compose up --detach --wait --quiet-pull # some tests need the database
go test -race ./...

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
