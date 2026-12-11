# Cloud Run release labs

A tiny Go API and a GitHub Actions example for two Cloud Run exercises: rolling traffic back to a known-good revision and deploying without a service account key. This public sample contains no live project configuration or run logs.

## Run locally

```sh
GO111MODULE=off go test -v ./...
DEMO_VERSION=v1 go run main.go
```

In another terminal, run `curl -i http://localhost:8080/api`. Restart with `DEMO_VERSION=v2 DEMO_FAIL=1 go run main.go` to see the simulated 503. Use a separate project or private lab service for any Cloud Run traffic experiments.

## GitHub Actions

The [workflow example](examples/cloud-run.yml) is inactive here. In a repository and Google Cloud project you control:

1. Create an Artifact Registry Docker repository, a private Cloud Run service named `cr-keyless-<suffix>`, and separate runtime and deploy service accounts.
2. Set up a dedicated Workload Identity pool/provider for the numeric GitHub owner and repository IDs, the exact main ref, and the push or workflow_dispatch events. Scope the deploy account to the lab repository, Cloud Run service and runtime identity. Use [Google's setup guide](https://docs.cloud.google.com/iam/docs/workload-identity-federation-with-deployment-pipelines) for the provider and service account bindings.
3. Set the repository variables referenced in the example. Do not add a service account JSON key. Copy the example to `.github/workflows/cloud-run.yml` only once the configuration is in place. The workflow deploys on a push to main or a manual dispatch from main.
4. Delete the lab resources when you finish. A private deployment, registry storage and build activity can incur charges.

For the traffic drill, see [Google's guide to gradual rollouts and rollbacks](https://docs.cloud.google.com/run/docs/rollouts-rollbacks-traffic-migration).
