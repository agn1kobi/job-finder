#!/bin/sh
# Says which kinds of files the last commit changed, so that GitHub only checks those.
# On a pull request, the last commit is GitHub's merge of the whole branch into main.
set -eu
files=$(git diff --name-only HEAD^1 HEAD)

changed() {
	if echo "$files" | grep -qE "$2"; then echo "$1=true"; else echo "$1=false"; fi
}

go='^(cmd|internal)/|^go\.(mod|sum)$'
changed code "$go|^(scripts/check\.sh|compose\.yaml|\.golangci\.yml)$"
changed readers '^internal/(mail|board|vacancy|webpage)/|^go\.(mod|sum)$'
changed container "$go|^(Dockerfile|\.dockerignore|boards\.csv|scripts/check-online\.sh)$"
changed online "$go|^(Dockerfile|\.dockerignore|boards\.csv|scripts/(deploy|check-online)\.sh|\.github/workflows/deploy\.yml)$"
