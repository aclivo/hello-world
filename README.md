# hello-world

A small Go HTTP service. This repository has only its code.

Live at https://hw.arqdevops.com

| Path | Response |
| --- | --- |
| `/` | `Hello World. Your lucky number is 4 ⚃!` |
| `/{name}` | `Hello {name}. Your lucky number is 4 ⚃!` (spaces around the name are removed; if nothing is left, it greets `World`) |
| `/dice` | `You rolled a 4!` (1 to 6; the result is also in the trace). JSON with `Accept: application/json` |
| `/primes` | `There are 41538 primes below 500000.` Slow on purpose, and limited to one run per second |
| `/resposta` | `42` |
| `/healthz` | `ok 0.8.0`: healthy, and the version that is running |

The lucky number comes from an HTTP request to `/dice`, at `DICE_URL` (by default, this same server).
Both requests share one trace. If the call fails, the greeting has no number.

## Develop

```
go test ./...
go run .          # listens on :8080, or $PORT
```

## Issues

Each kind of issue has a form in `.github/ISSUE_TEMPLATE`: a feature (`Funcionalidade`), a bug (`Bug`) or upkeep (`Manutenção`).
Two labels start an agent, only on issues written by the owner: `grill` questions the idea, and `claude` writes the code and opens a pull request. The feature form adds `grill` by itself.

## Logs and traces

Each request is logged as JSON with its route, status, duration and trace ID.
Logs never include the name, IP address or user agent, because they are publicly readable in Argo CD.

Traces are sent over OTLP/HTTP when `OTEL_EXPORTER_OTLP_ENDPOINT` is set. They do include the full path, client address and user agent, so keep the trace store private. Health checks are neither logged nor traced.

## Profiles

When `PPROF_PORT` is set, CPU and memory profiles are served on that port under `/debug/pprof/`, for Alloy to collect. Never add that port to the Service or the Ingress.

`/primes` exists to give the profiles something to show.

## Release

How it is deployed, and which version runs, is in [aclivo/deployments](https://github.com/aclivo/deployments).

1. Merge the change into `main`, then tag it: `git tag v1.2.3 && git push origin v1.2.3`.
2. Within 5 minutes, Tekton tests that tag, builds it with [ko](https://ko.build) and pushes image `1.2.3` to the registry inside the cluster. An existing version is never overwritten.
3. Change `version` in `apps/hello-world/values.yaml` of `aclivo/deployments`.

GitHub Actions runs `go vet` and `go test` on every pull request. It only tests: unreviewed code never runs in the cluster.
