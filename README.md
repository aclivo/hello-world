# hello-world

A small Go HTTP service, deployed to Kubernetes with Argo CD.

Live at https://hw.arqdevops.com

| Path | Response |
| --- | --- |
| `/` | `Hello World. Your lucky number is 4 ⚃!` |
| `/{name}` | `Hello {name}. Your lucky number is 4 ⚃!` |
| `/dice` | `You rolled a 4!` (1 to 6; the result is also in the trace). JSON with `Accept: application/json` |
| `/primes` | `There are 41538 primes below 500000.` Slow on purpose, and limited to one run per second |
| `/healthz` | `ok` |

The lucky number comes from an HTTP request to `/dice`, at `DICE_URL` (by default, this same server).
Both requests share one trace. If the call fails, the greeting has no number.

## Develop

```
go test ./...
go run .          # listens on :8080, or $PORT
```

## Logs and traces

Each request is logged as JSON with its route, status, duration and trace ID.
Logs never include the name, IP address or user agent, because they are publicly readable in Argo CD.

Traces are sent over OTLP/HTTP when `OTEL_EXPORTER_OTLP_ENDPOINT` is set. They do include the full path, client address and user agent, so keep the trace store private. Health checks are neither logged nor traced.

## Profiles

When `PPROF_PORT` is set, CPU and memory profiles are served on that port under `/debug/pprof/`, for Alloy to collect. Never add that port to the Service or the Ingress.

`/primes` exists to give the profiles something to show.

## Release

1. In a pull request, change the code and bump the image tag in `k8s/hello-world.yaml`.
2. Within 5 minutes of the merge to `main`, Tekton tests the commit, builds it with [ko](https://ko.build) and pushes the image to the registry inside the cluster.
3. Argo CD syncs `k8s/` to the cluster, and [Argo Rollouts](https://argo-rollouts.readthedocs.io) makes a blue-green release: the new version starts next to the old one and must answer `/dice` and `/` correctly before it gets any visitors. It is checked for 2 more minutes after the switch, and visitors go back to the old version if it stops answering correctly or restarts. The old one stops 3 minutes after the switch.

The old version keeps serving if a test fails, the image isn't there yet, or the new version fails its checks.

If the tag isn't bumped, the commit is tested and built, but not deployed.

GitHub Actions runs `go vet` and `go test` on every pull request. It only tests: unreviewed code never runs in the cluster, and Tekton builds the image after the merge.

## Set up Argo CD

Once per cluster:

```
kubectl apply -f argocd/application.yaml
```
