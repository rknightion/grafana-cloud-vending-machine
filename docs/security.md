---
title: Security
description: Supply-chain verification, credential handling, and the Retain-by-default lifecycle with platform-authorized deletion
kind: explanation
reader: operator
---

# Security

## Supply-chain controls

The Grafana provider manifest (`platform/provider/provider-grafana.yaml`):

- Pins an immutable OCI digest, carried identically in spec.package and in the verification job's argv.
- Verifies Grafana's keyless signature against the exact publishing workflow identity, using a
  PreSync Argo CD hook Job running Cosign 3.1.2 at an immutable digest. The identity is scoped to
  `refs/tags/v2.15.0`, and the package reference also pins the verified artifact digest.
- Runs the provider with `--safe-start`.
- Activates only the managed-resource kinds used by this reference, through a
  `ManagedResourceActivationPolicy`.

The repository's function workflow:

1. Tidies and checks the Go module.
2. Runs race-enabled tests and `go vet`.
3. Builds amd64 and arm64 distroless images from pinned bases.
4. Assembles a multi-platform Crossplane package.
5. Publishes an immutable commit-derived version.
6. Signs the OCI index with keyless Cosign.

`platform/function/install.yaml` pins the signed digest and verifies it against this
repository's exact `main`-branch workflow identity before Crossplane installs it — the same
PreSync-hook pattern as the provider. The verification Job keeps the stable name
`verify-function-grafana-vending`, and `BeforeHookCreation` deletes the preceding Job, so a changed
digest is verified again.

Forking this repository means changing the package repository and the expected Cosign workflow
identity in `install.yaml`. If the package is private, provide a dedicated read-only registry
credential through an external secret — do not commit a Docker config or reuse a developer
token.

## Credential handling

No Grafana credential belongs in Git, a request object, Composition input, status, or function
log. [Secrets](secrets.md) describes the organisation credential, the rotating stack tokens, secret
references and the [AWS permissions](secrets.md#aws-permissions) that External Secrets Operator
needs.

## External-resource lifecycle

This reference contains no one-command destructive path. The request field
`spec.lifecycle.externalResources` defaults to `Retain`: ordinary pruning removes the Kubernetes
composite and composed objects but **orphans** external resources. Stack-local Grafana content
remains retain/orphan because deleting the Stack destroys that content. External retention does
not preserve MR-owned in-cluster connection Secrets, in either lifecycle. The
[pinned-runtime ownership and removal paths](secrets.md#connection-secret-lifetime-and-removal-approval)
explain why and define the required operator proof.

The platform-owned Composition input controls the exceptional `Delete` mode:

- `allowedUsages` must contain the immutable `spec.usage`; the reference vocabulary is
  `development` and `production`.
- `spec.organization` is immutable and must resolve to a registry entry whose ProviderConfig,
  allowed regions, and allowed usages match the request. There is no organization fallback.
- `deletionAuthorizations` binds permission to an exact request namespace, name, Kubernetes UID, and immutable
  profile and is empty by default. Selecting a profile cannot authorize a consumer's request.
- An authorized `Delete` value is first an intent change. `status.deletionArmed=true` confirms the
  intent was accepted; `status.deletionReady=true` is required before Stage 2 and means observed
  provider state reports the Stack's `deleteProtection=false` while ESO reports current successful
  sync and has installed its deletion finalizer on every enabled credential document. Stage 3 follows only
  after Stage 2 access-claim finalizers have cleared.

A deletion takes three reviewed Git changes. Follow the
[decommission runbook](governance.md#decommission-runbook) for the order, what Delete covers and how
to check the result.

## Public-release scanning

`just check` runs `scripts/public-release-scan.sh`, which scans the working tree and
reachable Git history for source identifiers, credential prefixes, private keys, local paths,
private endpoints, account IDs, JWT-like values, Kubernetes Secret manifests, sensitive file
names, and tracked archives/key containers. Run `just public-release-scan` before making a fork public — see
[Troubleshooting](troubleshooting.md#running-the-validation-gate).

This scan covers reachable local Git objects; it cannot inspect deleted remote refs or external
artefacts no longer present in a checkout. Before making a repository public, also review its
GitHub settings, issues, workflow logs, releases, packages, and commit-author metadata by hand.

## Token model and network allow-list

The administrator token and the telemetry token have separate audiences and permissions. See
[Secrets](secrets.md#rotating-administrator-token) for each token and
[Governance](governance.md#token-lifetime-and-where-tokens-may-be-used) for the subnet restrictions
on where policy tokens may be used from.

The pinned Crossplane chart already grants its controller cluster-wide Secret access through
`crossplane:system:aggregate-to-crossplane`. The product credential handoffs reuse that existing
controller capability; this reference adds no duplicate core-Secret grant. Namespaced request and
Secret identity checks constrain this function's selection, but do not provide hard namespace RBAC
isolation for the Crossplane controller. A deployment requiring that boundary needs a separately
designed control-plane isolation model.

## Next steps

- [Secrets](secrets.md) — the per-organization credential and rotating-token model.
- [Architecture](architecture.md) — the ownership boundaries that keep controllers from stepping
  on each other.
- [Known limitations](troubleshooting.md#known-limitations) - what the provider and this reference
  do not do.
- [Governance](governance.md) - bounded product APIs and the SCIM exclusion. Direct provider writes
  and Composition policy updates must remain platform-only.
