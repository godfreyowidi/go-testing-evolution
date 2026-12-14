# Go Testing Evolution

[![Go CI](https://github.com/godfreyowidi/go-testing-evolution/actions/workflows/tests.yml/badge.svg)](https://github.com/godfreyowidi/go-testing-evolution/actions/workflows/tests.yml)
[![Mutation Testing](https://github.com/godfreyowidi/go-testing-evolution/actions/workflows/mutation.yml/badge.svg)](https://github.com/godfreyowidi/go-testing-evolution/actions/workflows/mutation.yml)
[![MIT License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

A hands-on Go project demonstrating how a test suite can evolve with an application—from pure logic to CI and deployment checks.

## The seven stages

1. Pure logic: table-driven and fuzz tests.
2. Stateful code: SQLite integration tests.
3. External dependencies: HTTP client and response tests.
4. Concurrent code: mutexes, race detection, shuffled tests and isolation.
5. Larger codebases: mutation testing with [Gremlins](https://github.com/go-gremlins/gremlins).
6. Deployment: feature flags, health checks and a local rollback demonstration.
7. Team workflows: GitHub Actions and scheduled mutation testing.

## Run locally

```bash
go test -count=1 ./...
go test -race -shuffle=on -count=1 -tags=integration ./...
go run ./cmd/healthcheck
```

The health server listens on `:8080`. Check it with `curl http://localhost:8080/health`.

To run mutation tests, install Gremlins and execute:

```bash
go install github.com/go-gremlins/gremlins/cmd/gremlins@v0.8.0
gremlins unleash --tags integration
```

## Contributing

Contributions, bug reports and suggestions are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md) for how to get started.

## License

This project is released under the [MIT License](LICENSE).
