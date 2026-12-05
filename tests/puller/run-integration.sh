#!/bin/sh
set -eu
cd "$(dirname "$0")/../.."
cleanup() { docker compose -f tests/puller/compose.yaml down -v; }
trap cleanup EXIT INT TERM

docker compose -f tests/puller/compose.yaml up -d --wait
export PLUS_CORE_MYSQL_TEST_DSN="root:puller-local-pass@tcp(127.0.0.1:${PLUS_CORE_MYSQL_TEST_PORT:-13306})/plus_core_test?parseTime=true&charset=utf8mb4"
export PLUS_CORE_RABBITMQ_TEST_URL="amqp://puller:puller-local-pass@127.0.0.1:${PLUS_CORE_RABBITMQ_TEST_PORT:-15672}/"
go test -C pkg ./... -count=1 -timeout=180s
