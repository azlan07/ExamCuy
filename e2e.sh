#!/bin/sh
# Full UI test on a throwaway PostgreSQL container. Needs Docker, Go (or Docker), pnpm.
set -eu
cd "$(dirname "$0")"
name=examify-e2e-pg
docker rm -f $name >/dev/null 2>&1 || true
trap 'docker rm -f $name >/dev/null' EXIT
docker run -d --name $name -e POSTGRES_PASSWORD=test -e POSTGRES_DB=exam_e2e -p 127.0.0.1::5432 postgres:15-alpine >/dev/null
port=$(docker port $name 5432 | cut -d: -f2) # a free port picked by Docker
until docker exec $name psql -h 127.0.0.1 -U postgres -d exam_e2e -c 'select 1' >/dev/null 2>&1; do sleep 1; done
if command -v go >/dev/null; then
	(cd backend && CGO_ENABLED=0 go build -o bin/server ./cmd/server)
else
	docker run --rm -u "$(id -u):$(id -g)" -e HOME=/tmp -e CGO_ENABLED=0 -v "$PWD/backend":/src -w /src golang:1.26-alpine go build -buildvcs=false -o bin/server ./cmd/server
fi
(cd frontend && pnpm build && E2E_DATABASE_URL="postgres://postgres:test@127.0.0.1:$port/exam_e2e?sslmode=disable" pnpm exec playwright test)
