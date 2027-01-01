# SQL helper shared by the local Compose and CI smoke suites.
pg_cli() {
  if [[ -n "${POSTGRES_HOST:-}" ]]; then
    PGPASSWORD="${POSTGRES_PASSWORD:-acoj_dev}" psql -XqAt -F $'\t' -v ON_ERROR_STOP=1 \
      -h "$POSTGRES_HOST" -p "${POSTGRES_PORT:-15432}" -U acoj -d acoj "$@"
  else
    docker exec "${POSTGRES_CONTAINER:-acoj-go-postgres}" psql -XqAt -F $'\t' -v ON_ERROR_STOP=1 -U acoj -d acoj "$@"
  fi
}
