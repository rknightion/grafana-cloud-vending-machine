---
title: Catalog Reference
description: Every example under examples/catalog, what it demonstrates, and what an adopter must change before use
kind: reference
reader: user
---

# Catalog Reference

Nothing in `examples/catalog` is live. The supplied ApplicationSet watches only top-level
`enabled/*`, which starts empty. Each catalog directory is a renderable Kustomize base with a
README describing its ownership boundary.

## Catalog directories

| Directory | What it demonstrates | What an adopter changes or verifies |
| --- | --- | --- |
| [minimal](https://github.com/rknightion/grafana-cloud-vending-machine/tree/main/examples/catalog/minimal/) | Safe stack baseline, rotating credentials, create-only content, no SSO | Organization, slug, region, permitted usage, API group, and secret backend |
| [comprehensive](https://github.com/rknightion/grafana-cloud-vending-machine/tree/main/examples/catalog/comprehensive/) | Original stack/access API surface: enforced content and OAuth SSO, report, plugin, incident relay, role and content access | All profile names, endpoints, recipients, identities, verified fixed-role UIDs, plugins, role actions/scopes, and ACL targets |
| [access-and-rbac](https://github.com/rknightion/grafana-cloud-vending-machine/tree/main/examples/catalog/access-and-rbac/) | Direct and directory Team membership, preferences, custom/fixed roles, folder/dashboard ACLs | Team/group names, verified role UIDs, actions/scopes, ACL targets |
| [stack-inventory](https://github.com/rknightion/grafana-cloud-vending-machine/tree/main/examples/catalog/stack-inventory/) | Observe-only declared/managed/unmanaged inventory for migration and adoption | A Ready stack and healthy per-stack ProviderConfig; exact declared selectors |
| [stack-consumer](https://github.com/rknightion/grafana-cloud-vending-machine/tree/main/examples/catalog/stack-consumer/) | Consume an existing Grafana Cloud stack without a local stack claim, using an observed provider-assigned ID | Namespace-bound platform profile, authorized stack slug and region, and healthy organization ProviderConfig |
| [external-project](https://github.com/rknightion/grafana-cloud-vending-machine/tree/main/examples/catalog/external-project/) | Consuming-platform project CR mapped into a reviewed stack request | External adapter, organization registry, target namespace, and pull-request approval seam |
| [project-content](https://github.com/rknightion/grafana-cloud-vending-machine/tree/main/examples/catalog/project-content/) | Bounded content across an existing project stack and central stack | Namespace-bound platform profile authorizing both stacks, project-label equality, and the content set |
| [fleet-pipelines](https://github.com/rknightion/grafana-cloud-vending-machine/tree/main/examples/catalog/fleet-pipelines/) | Selection of a platform-owned Fleet baseline pipeline profile | Fleet entitlement, approved profile, and stack reference |
| [alerting-bundle](https://github.com/rknightion/grafana-cloud-vending-machine/tree/main/examples/catalog/alerting-bundle/) | Stack-scoped alert rules, contact points, mute timings, templates, and inhibitions | Folder UID, recipient, rules, and the deliberate provenance mode |
| [agent-observability](https://github.com/rknightion/grafana-cloud-vending-machine/tree/main/examples/catalog/agent-observability/) | Separate platform guards and workload-owned evaluation resources | Plugin/permission prerequisites and reviewed workload policy |
| [asserts](https://github.com/rknightion/grafana-cloud-vending-machine/tree/main/examples/catalog/asserts/) | Platform-owned Asserts profile for nine namespaced provider kinds | Asserts entitlement, a Ready same-namespace stack, per-stack ProviderConfig, and platform-profile Secret references |
| [assistant-governance](https://github.com/rknightion/grafana-cloud-vending-machine/tree/main/examples/catalog/assistant-governance/) | Terms-gated Assistant rules and MCP allow-list | Accepted terms, reviewed platform profiles, endpoint, and Secret-backed headers |
| [datasource-access](https://github.com/rknightion/grafana-cloud-vending-machine/tree/main/examples/catalog/datasource-access/) | One datasource's authoritative team Query grants and aggregated LBAC tree | Observed team UID and numeric ID, basic-auth connection Secret, entitlement, and rules |
| [observability-products](https://github.com/rknightion/grafana-cloud-vending-machine/tree/main/examples/catalog/observability-products/) | Stack-request product activation toggles | Organization, stack identity, and product-specific configuration outside this API |
| [provisioning-connection](https://github.com/rknightion/grafana-cloud-vending-machine/tree/main/examples/catalog/provisioning-connection/) | Secret-store-backed GitHub App connection for Git Sync | Ready stack, configured consumer secret store, and reviewed decrypter identity |
| [provisioning-repository](https://github.com/rknightion/grafana-cloud-vending-machine/tree/main/examples/catalog/provisioning-repository/) | Preview Git-provisioned dashboard subtree | Separately vended Grafana Connection, Git provider settings, and exclusive subtree ownership |
| [sso-create-only](https://github.com/rknightion/grafana-cloud-vending-machine/tree/main/examples/catalog/sso-create-only/) | OAuth initialization followed by administrator ownership | Approved OAuth profile and handoff policy |
| [sso-azuread](https://github.com/rknightion/grafana-cloud-vending-machine/tree/main/examples/catalog/sso-azuread/) | Enforced Azure AD OAuth with group role mapping | Tenant/application values, group claims, role expression, and client-secret path |
| [sso-saml](https://github.com/rknightion/grafana-cloud-vending-machine/tree/main/examples/catalog/sso-saml/) | Enforced SAML metadata and role mapping | Metadata, attributes, signing requirements, and a tested administrator login path |
| [alerting-routing](https://github.com/rknightion/grafana-cloud-vending-machine/tree/main/examples/catalog/alerting-routing/) | Complete notification-policy tree, ordinary rules, and observed OnCall receiver reference | Whole-tree ownership, folder UID and same-stack OnCall request |
| [oncall](https://github.com/rknightion/grafana-cloud-vending-machine/tree/main/examples/catalog/oncall/) | Rotating schedule, escalation chain, inbound-email integration and catch-all route | Existing responder usernames, explicit UTC anchor, one request per stack |
| [cloud-integrations](https://github.com/rknightion/grafana-cloud-vending-machine/tree/main/examples/catalog/cloud-integrations/) | Budgeted AWS, Azure and endpoint telemetry configuration | Platform account/credential profiles and organization ProviderConfig registry |
| [pdc](https://github.com/rknightion/grafana-cloud-vending-machine/tree/main/examples/catalog/pdc/) | PDC networks, bounded tokens and attached datasources | Approved region, lifetime ceiling and external credential store |
| [service-accounts](https://github.com/rknightion/grafana-cloud-vending-machine/tree/main/examples/catalog/service-accounts/) | Rotating in-stack identities and authoritative permission sets | Approved role/profile and observed permission-target IDs |
| [frontend-observability](https://github.com/rknightion/grafana-cloud-vending-machine/tree/main/examples/catalog/frontend-observability/) | Platform-profiled Faro browser app | Approved origins and browser-visible endpoint handling |
| [ml](https://github.com/rknightion/grafana-cloud-vending-machine/tree/main/examples/catalog/ml/) | Capped forecasting jobs, outlier detectors and holidays | Datasource UIDs, queries and allowed running-resource count |
| [k6-project](https://github.com/rknightion/grafana-cloud-vending-machine/tree/main/examples/catalog/k6-project/) | Bounded k6 project | Approved limits and load zones; review the directory's exact test/schedule contract |
| [synthetic-monitoring](https://github.com/rknightion/grafana-cloud-vending-machine/tree/main/examples/catalog/synthetic-monitoring/) | Budgeted checks and optional provider-native alert criteria | Targets, probes and alert criteria; private probes remain excluded |
| [golden-slo](https://github.com/rknightion/grafana-cloud-vending-machine/tree/main/examples/catalog/golden-slo/) | Stack request with a separate platform-owned SLO profile | Approved queries, datasource and objective profile |
| [promotion-ladder](https://github.com/rknightion/grafana-cloud-vending-machine/tree/main/examples/catalog/promotion-ladder/) | Ordered stack promotion through Git-provisioned rungs | Repository connection, rung identities and reviewed promotion direction |

Each directory's own `README.md` explains what its manifests own, the expected reconciliation
behaviour, and every value that must be replaced.

The `comprehensive` directory remains a renderable base for the original stack/access surface; the
specialist modules intentionally have their own catalog directories because each has a different
prerequisite and lifecycle. A catalog example demonstrates an activation or ownership choice, not
a production configuration.

## Enabling an example

Install Crossplane, the Grafana provider and vending function, ESO, the secret store, and the
ProviderConfigs for every registered organization first. Then:

1. Copy one catalog directory to a uniquely named subdirectory of top-level `enabled/`.
2. Replace `platform.example.org`, all placeholders, the stack organization, region, and usage.
   The organization registry must recognize the organization and permit both the selected region
   and usage.
3. Remove optional resources whose entitlement, connection, plugin, profile, or other prerequisite
   is unavailable.
4. Render and review the directory before committing it.

```bash
cp -R examples/catalog/minimal enabled/my-stack
kubectl apply --dry-run=server -k enabled/my-stack
kubectl apply -k enabled/my-stack
```

Grafana Cloud stack slugs are globally unique. `metadata.name` and `spec.slug` must remain
identical. A stack is in one organization, but the platform installation may serve several
registry entries. Generated credentials use
`{outputSecretPrefix}/{organization}/{usage}/{slug}` so secret-store IAM can be scoped to an
organization. Keep real enabled requests and organization credential Secrets in a private GitOps
repository rather than publishing stack identities, recipients, users, groups, or environment
profile names in a public fork.

Deleting an enabled request uses `spec.lifecycle.externalResources: Retain` by default: it prunes
Kubernetes objects and orphans external resources. `Delete` requires an exact request
namespace/name/UID/profile entry in platform-owned `deletionAuthorizations` (empty by default). The decommission has three
reviewed stages: arm Delete and reach `status.deletionReady=true`; remove dependent access claims
and merge/sync until their Kubernetes objects and finalizers are gone while the Stack still exists;
then remove the request. MR-owned in-cluster connection Secrets are garbage collected in either
lifecycle when their managed-resource owners are removed; external retention does not retain them.
Before approving any MR removal, complete the [Secret-retention proof](../secrets.md#connection-secret-lifetime-and-removal-approval).
See the [Governance → decommission runbook](../governance.md#decommission-runbook).

## Governance catalog bases

- `golden-slo`: stack request and separate platform ratio objective. See [Golden SLO](../governance.md#golden-slo) for configuring the profile.
- `k6-project`: project with platform-capped limits and allowed load zones.
- `synthetic-monitoring`: explicit consuming-team checks and independent installation verification.
- `promotion-ladder`: immutable rung identities with explicit branch-promotion direction.

Each is an inert Kustomize base rendered by the repository gate. See [Governance](../governance.md) and each catalog README for prerequisites.
