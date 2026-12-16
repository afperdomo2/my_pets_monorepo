#!/usr/bin/env bash
# Valida que el mensaje de commit siga Conventional Commits.
# Lo ejecuta Lefthook en el hook commit-msg.
set -euo pipefail

msg_file="${1:?falta el archivo de mensaje}"
first_line="$(head -n 1 "$msg_file")"

# Permitir mensajes generados por Git.
case "$first_line" in
  Merge\ *|Revert\ *|fixup!\ *|squash!\ *) exit 0 ;;
esac

pattern='^(feat|fix|docs|test|refactor|perf|chore|ci|build|infra)(\([a-z0-9._/-]+\))?!?: .+'
if ! printf '%s' "$first_line" | grep -Eq "$pattern"; then
  echo "✗ El mensaje no sigue Conventional Commits." >&2
  echo "  Formato: <tipo>(<scope opcional>): <resumen>" >&2
  echo "  Ejemplo: feat(pets): agregar filtro por especie" >&2
  exit 1
fi

exit 0
