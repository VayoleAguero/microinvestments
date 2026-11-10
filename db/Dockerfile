# Образ одноразового job'а db-migrate: psql (из postgres) + golang-migrate.
FROM migrate/migrate:v4.18.3 AS migrate

FROM postgres:16.15-alpine
COPY --from=migrate /usr/local/bin/migrate /usr/local/bin/migrate
COPY migrations /db/migrations
COPY seeds /db/seeds
COPY scripts /db/scripts
USER postgres
ENTRYPOINT ["/bin/sh", "/db/scripts/migrate.sh"]
