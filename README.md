# hello-world

A small Go HTTP service, deployed to Kubernetes with Argo CD.

Live at https://hello-world.arqdevops.com

| Path | Response |
| --- | --- |
| `/` | `Hello, World!` |
| `/{name}` | `Hello, {name}!` |
| `/healthz` | `ok` |

## Develop

```
go test ./...
go run .          # listens on :8080, or $PORT
```

## Release

1. In a pull request, change the code and bump the image tag in `k8s/hello-world.yaml`.
2. On merge to `main`, CI publishes `ghcr.io/aclivo/hello-world:<tag>` with [ko](https://ko.build).
3. Argo CD syncs `k8s/` to the cluster. Until the image is published, the old pod keeps serving.

If the tag isn't bumped, no new image is published.

## Set up Argo CD

Once per cluster:

```
kubectl apply -f argocd/application.yaml
```
