#!/usr/bin/env sh
# Verifica gofmt solo en los archivos Go staged para no bloquear por deuda previa.
set -eu

files="$(git diff --cached --name-only --diff-filter=ACM -- 'apps/api/*.go' 'apps/api/**/*.go')"
[ -z "$files" ] && exit 0

unformatted="$(printf '%s\n' "$files" | xargs gofmt -l)"
if [ -n "$unformatted" ]; then
  echo "Archivos Go sin formato (ejecutá gofmt -w):" >&2
  echo "$unformatted" >&2
  exit 1
fi
