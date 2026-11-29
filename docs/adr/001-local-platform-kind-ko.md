# ADR 001: kind + ko as the local platform

Status: accepted 29 Oct 2026, recorded retroactively 17 Nov 2026.

## Context

Ledgerline exists to show SRE work: probes, rolling updates, operators,
chaos experiments. All of that is Kubernetes behaviour. `go run` or docker
compose would run the code, but there would be nothing Kubernetes-shaped to
break, so the project would prove much less.

The limits: an 8 GB laptop with WSL2 capped at 5 GB, and a budget of €0, so no
cloud cluster.

## Decision

- **kind** runs the cluster: Kubernetes inside one Docker container, a single
  node (`deploy/kind/cluster.yaml`).
- **ko** builds and deploys the Go services. There are no Dockerfiles. With
  `KO_DOCKER_REPO=kind.local`, `ko apply -f deploy/base/` compiles each
  service, packs the binary into an image, loads it straight into the kind
  node and applies the manifests with the real image reference filled in. No
  registry and no `docker build`.
- The images ko makes use its default base: a minimal image with no shell and
  no package manager, running as a non-root user.

## Alternatives

- **docker compose.** Lighter, but no probes, no rolling updates, no
  operators like CloudNativePG, nothing to run chaos against. Wrong tool for
  the goal.
- **minikube or k3d.** Both would work. kind won because it is what
  Kubernetes itself uses in CI, so the same cluster runs on the laptop and in
  the GitHub Actions `e2e` job.
- **Dockerfile + `docker build` + `kind load`.** Works, but it is three steps
  and a Dockerfile per service to maintain, for an image ko makes in one step.
- **A managed cloud cluster.** Breaks the €0 budget.

## Consequences

- One command from a code change to new pods: `./scripts/up.sh --deploy`.
- Small images with nothing in them but the binary. That is a smaller attack
  surface and a short SBOM, which helps the supply-chain phase (G4).
- The cluster is deleted at the end of every session to free memory, so
  bring-up has to be fully scripted. `up.sh` does it from zero in about
  3 minutes.
- One node means node-failure experiments can't run on the laptop. They go to
  a Codespace with more memory.
- ko only builds Go. Anything else (Postgres, the collector, Jaeger) uses
  upstream images.
