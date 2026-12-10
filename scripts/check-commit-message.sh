#!/bin/sh
# Checks that a commit message follows Conventional Commits. The changelog
# and the next version number are generated from commit messages.
#
#   scripts/check-commit-message.sh <file holding the commit message>
set -eu

subject="$(head -n 1 "$1")"

case "$subject" in
    "Merge "* | "Revert "* | "fixup! "* | "squash! "*) exit 0 ;;
esac

if printf '%s\n' "$subject" | grep -Eq '^(feat|fix|docs|style|refactor|perf|test|chore|ci|build)(\([A-Za-z0-9._/-]+\))?!?: .+'; then
    exit 0
fi

cat >&2 << 'MSG'
Invalid commit message. Use the Conventional Commits format:

  <type>(<optional scope>): <description>

  feat(sync): add a dry-run flag
  fix: keep the executable bit on new files

Types: feat, fix, docs, style, refactor, perf, test, chore, ci, build
MSG
exit 1
