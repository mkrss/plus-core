# Redis Sentinel integration fixture

This fixture starts one Redis primary, two replicas, and three Sentinel nodes.
It binds disposable test ports to `127.0.0.1`. The Go SDK tests run inside the
Compose network because Sentinel advertises the Redis container addresses.

From the repository root, run the dedicated suite:

```sh
tests/redis-sentinel/run-integration.sh
```

The script starts the Redis 7.4 services, supplies every required test
parameter, runs all SDK packages, and removes containers and volumes on exit.
The Redis integration tests fail if their required environment variables are
missing; they do not silently skip.

Default host mappings are Redis `16379`–`16381` and Sentinel `26379`–`26381`.
Set `PLUS_CORE_REDIS_PRIMARY_PORT`, `PLUS_CORE_REDIS_REPLICA_1_PORT`, and
`PLUS_CORE_REDIS_REPLICA_2_PORT` before running the script if those ports are
already in use. Test clients connect to Docker service names internally, so
host port changes do not alter the test parameters.

The suite exercises Redis bucket operations, GoFrame and native cache clients,
Redis locks, incorrect password rejection, DB selection, shared client
lifecycle, Sentinel failover, and post-failover reads and writes. The local
fixture credentials are disposable and must not be used outside tests.
