#!/bin/sh
set -eu
cd "$(dirname "$0")/../.."
project_name="plus-core-puller-test-$$"
compose_file=tests/puller/compose.yaml
compose() { docker compose -p "$project_name" -f "$compose_file" "$@"; }
cleanup() { compose down --remove-orphans; }
trap cleanup EXIT INT TERM

compose up -d --wait
export PLUS_CORE_MYSQL_TEST_DSN="root:puller-local-pass@tcp(127.0.0.1:${PLUS_CORE_MYSQL_TEST_PORT:-23306})/plus_core_test?parseTime=true&charset=utf8mb4"
export PLUS_CORE_RABBITMQ_TEST_URL="amqp://puller:puller-local-pass@127.0.0.1:${PLUS_CORE_RABBITMQ_TEST_PORT:-25672}/"
go test -C pkg ./... -count=1 -timeout=180s
go test -C sdk/queue/rabbitmq . -run 'TestRabbitMQAdapter' -count=1 -timeout=120s

durable_queues="$(compose exec -T rabbitmq rabbitmqctl list_queues -p / name type durable --no-table-headers)"
classic_durable="$(printf '%s\n' "$durable_queues" | awk '$3 == "true" && $2 != "quorum" { print $1 }')"
if [ -n "$classic_durable" ]; then
	printf 'Durable non-quorum queues found:\n%s\n' "$classic_durable" >&2
	exit 1
fi
printf 'RabbitMQ integration checks passed; every durable queue in the isolated test vhost is quorum.\n'
