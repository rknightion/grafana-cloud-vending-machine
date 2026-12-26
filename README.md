# Grafana Cloud vending machine with Crossplane

[![Docs](https://img.shields.io/badge/docs-m7kni.io-003f40)](https://m7kni.io/grafana-cloud-vending-machine/)
[![Release](https://img.shields.io/github/v/release/rknightion/grafana-cloud-vending-machine)](https://github.com/rknightion/grafana-cloud-vending-machine/releases/latest)
[![Validate](https://github.com/rknightion/grafana-cloud-vending-machine/actions/workflows/validate.yml/badge.svg)](https://github.com/rknightion/grafana-cloud-vending-machine/actions/workflows/validate.yml)
[![License](https://img.shields.io/badge/license-Apache--2.0-blue)](LICENSE)

This repository is a portable reference architecture for vending Grafana Cloud stacks through a
small, declarative Kubernetes API. Argo CD owns the objects in Git, Crossplane renders and
reconciles Grafana Cloud resources, and External Secrets Operator (ESO) moves credentials between
Kubernetes and an external secret store. It supports Grafana Cloud only; self-managed Grafana is
out of scope.

One vending-machine installation can serve several registered Grafana Cloud organizations. Each
stack selects one immutable organization, region, usage, and platform profile. The baseline gives a
stack rotating administrator and telemetry credentials, deletion protection, starter content, SSO,
reports, plugins, incident relay resources, teams, roles, and content access. The top-level
`enabled/` directory starts empty, so copying or installing this repository cannot create a stack
until a user copies an inert catalog example, edits it, reviews the render, and commits the request.

<!-- Draft CI control: documentation only. -->

> `platform.example.org` is a documentation placeholder. Before adopting this API, follow the
> [API group replacement checklist](docs/configuration.md#replace-the-api-group), including the
> admission policy match rules.

## Architecture

![Control-plane ownership across Git and Argo CD, Kubernetes and Crossplane, External Secrets Operator, and Grafana Cloud](docs/diagrams/exports/crossplane-control-plane.png)

Argo CD syncs platform definitions and enabled requests from `enabled/*`. Crossplane invokes the
signed Go composition function (`function-grafana-vending`) to emit a desired set of managed
resources, which the namespaced Grafana Crossplane provider reconciles against Grafana Cloud while
ESO exchanges bootstrap and per-stack rotating credentials with an external secret store. See
[Architecture](docs/architecture.md) and the full set of
[diagram assets](docs/diagrams/exports/index.html) for reconciliation cycles, credential flow, and
ownership boundaries.

## Key capabilities

| Area | What it provides |
| --- | --- |
| Multi-organisation self-service | One installation serves multiple registered Grafana Cloud organisations with immutable organisation, region, and usage selection |
| Rotating credentials and ESO | Automatic administrator and telemetry token rotation with `ExternalSecret` input and structured per-stack `PushSecret` output |
| Retain-by-default lifecycle | External stacks default to `Retain` with deletion protection; `Delete` requires explicit platform authorisation and staged removal |
| Baseline and opt-in modules | Starter folders and dashboards, OAuth/SAML SSO, teams, custom roles, content ACLs, reports, plugins, incident relays, and explicit product modules |
| Safe public reference | Zero credentials, zero source-environment identity, and inert examples under `examples/catalog/` (`enabled/` starts empty) |

## Quickstart

Upgrading from 1.x: `GrafanaProvisioningRepository` requests written against 1.x must be restructured; see [Migrating to 2.0](docs/migration-1.0.md#migrating-to-20). No other request kind changes.

Read [Getting started](docs/getting-started.md) for prerequisites and the copy-edit-review-commit
path to a first request. Use [Installation](docs/installation.md) first when the controllers,
provider, secret store, and organization `ProviderConfig` objects are not already healthy.

```sh
# 1. Copy an inert catalog example into enabled/ (in your private GitOps repository)
cp -R examples/catalog/minimal enabled/my-stack

# 2. Replace platform.example.org, metadata.name, spec.slug, spec.organization, and spec.region,
#    then review the rendered request against your cluster before committing
kubectl apply --dry-run=server -k enabled/my-stack

# 3. Commit enabled/my-stack for Argo CD to sync, or apply directly for a disposable evaluation
kubectl apply -k enabled/my-stack
```

`Retain` protects external objects, not MR-owned in-cluster connection Secrets. Kubernetes garbage
collection removes those Secrets when their managed-resource owners are removed. Before authorizing
any MR removal, operators must prove required Secret retention and consumer handoff; see
[the pinned-runtime explanation and removal-approval checklist](docs/secrets.md#connection-secret-lifetime-and-removal-approval).

## Documentation map

Browse the hosted site at [m7kni.io/grafana-cloud-vending-machine](https://m7kni.io/grafana-cloud-vending-machine/) or read the source pages directly:

| Page | Covers |
| --- | --- |
| [Documentation home](docs/index.md) | Who this is for, the request-to-stack flow, baseline capabilities, and the full reading map |
| [Core concepts](docs/concepts.md) | The Crossplane, GitOps, reconciliation, and ownership terms used by this reference |
| [Getting started](docs/getting-started.md) | Prerequisites and the first request |
| [Installation](docs/installation.md) | Direct and Argo CD installation, pins, signatures, releases, and upgrades |
| [Configuration](docs/configuration.md) | Platform policy, profiles, and the organization registry |
| [Diagram assets](docs/diagrams/exports/index.html) | Editable SVG and high-resolution PNG illustrations, with retained HTML studies |
| [Architecture](docs/architecture.md) | Composition model, renderer registry, resource graph, reconciliation, and provider ownership |
| [Request schema](docs/reference/request-schema.md) | Per-API fields, CompositeResourceDefinitions, short names, admission guards, and status |
| [Catalog](docs/reference/catalog.md) | Every inert catalog example and its adaptation boundary |
| [Secrets](docs/secrets.md) | Organization credentials, rotating tokens, ESO, and AWS permissions |
| [SSO](docs/sso.md) | OAuth and SAML profiles and reconciliation modes |
| [Security](docs/security.md) | Supply-chain controls, the Retain-by-default lifecycle, controller access and publication scanning |
| [Governance](docs/governance.md) | Token ceilings, bounded product APIs, retention, tenancy, expiry, SCIM scope, and reviewed decommission |
| [Migration and adoption](docs/migration-1.0.md) | Breaking schema changes per release boundary |
| [Existing stacks](docs/existing-stacks.md) | Consuming, transferring and adopting existing stacks, inventory first |
| [Troubleshooting](docs/troubleshooting.md) | Recurring reconciliation and validation failures |
| [FAQ](docs/faq.md) | Short answers to common questions |

Catalog directories are documented in [examples/README.md](examples/README.md). The project is
available under the [Apache License 2.0](LICENSE).
