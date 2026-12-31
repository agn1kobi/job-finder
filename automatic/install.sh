#!/usr/bin/env bash
# Lets this computer collect your data by itself, without a terminal. Run it
# again after you change the code: the timers use the program it builds here.
set -euo pipefail
cd "$(dirname "$0")/.."

mkdir -p ~/.local/bin ~/.config/systemd/user
go build -o ~/.local/bin/job-finder ./cmd/job-finder
for file in automatic/*.service automatic/*.timer; do
	sed "s|PROJECT|$PWD|" "$file" > ~/.config/systemd/user/"$(basename "$file")"
done
systemctl --user daemon-reload
for timer in automatic/*.timer; do
	systemctl --user enable --now "$(basename "$timer")"
done
systemctl --user list-timers 'job-finder-*'
