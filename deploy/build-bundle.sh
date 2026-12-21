#!/bin/sh
# Builds deploy/examify-bundle.tar.gz on a developer machine. Needs Docker (or Go 1.26) and pnpm.
set -eu
cd "$(dirname "$0")/.."
out=$(mktemp -d)
trap 'rm -rf "$out"' EXIT
mkdir "$out/examify"

(cd frontend && pnpm install --frozen-lockfile && pnpm build)

flags='-trimpath -ldflags=-s -ldflags=-w'
if command -v go >/dev/null; then
	(cd backend && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build $flags -o "$out/examify/server" ./cmd/server)
else
	docker run --rm -u "$(id -u):$(id -g)" -e HOME=/tmp -e CGO_ENABLED=0 -e GOARCH=amd64 \
		-v "$PWD/backend":/src:ro -v "$out/examify":/out -w /src golang:1.26-alpine \
		go build -buildvcs=false -trimpath -ldflags="-s -w" -o /out/server ./cmd/server
fi

cp -r backend/sql/migrations "$out/examify/migrations"
cp -r frontend/build "$out/examify/web"
cp deploy/install.sh deploy/examify.service deploy/backup.sh "$out/examify/"
tar -czf deploy/examify-bundle.tar.gz -C "$out" examify
ls -lh deploy/examify-bundle.tar.gz
