#!/usr/bin/env bash
# Prueba de restore local: levanta Postgres 16 efímero, carga datos, hace pg_dump,
# borra la tabla y verifica que el dump restaura los datos.
set -euo pipefail

CONTAINER="my-pets-restore-test-$$"
TMP_DUMP="$(mktemp)"
cleanup() {
  rm -f "$TMP_DUMP"
  docker rm -f "$CONTAINER" >/dev/null 2>&1 || true
}
trap cleanup EXIT

docker run -d --name "$CONTAINER" \
  -e POSTGRES_PASSWORD=test -e POSTGRES_DB=mypets postgres:16-alpine >/dev/null

for _ in $(seq 1 30); do
  if docker exec "$CONTAINER" pg_isready -U postgres -d mypets >/dev/null 2>&1; then
    break
  fi
  sleep 1
done

docker exec "$CONTAINER" psql -U postgres -d mypets -v ON_ERROR_STOP=1 -c \
  "CREATE TABLE backup_probe (id int primary key, note text); INSERT INTO backup_probe VALUES (1, 'ok'), (2, 'ok');" >/dev/null

docker exec "$CONTAINER" pg_dump -U postgres -d mypets > "$TMP_DUMP"
docker exec "$CONTAINER" psql -U postgres -d mypets -v ON_ERROR_STOP=1 -c "DROP TABLE backup_probe;" >/dev/null
docker exec -i "$CONTAINER" psql -U postgres -d mypets -v ON_ERROR_STOP=1 < "$TMP_DUMP" >/dev/null

COUNT="$(docker exec "$CONTAINER" psql -U postgres -d mypets -tAc "SELECT count(*) FROM backup_probe;")"
if [ "$COUNT" != "2" ]; then
  echo "❌ Restore falló: se esperaban 2 filas y se obtuvieron $COUNT" >&2
  exit 1
fi
echo "✅ Backup/restore OK: 2 filas restauradas"
