---
title: Troubleshooting
description: Common problems vending or reconciling a Grafana Cloud stack, and how to diagnose them
kind: guide
reader: operator
---

# Troubleshooting

## Request never becomes Ready

**Cause.** `GrafanaCloudStackRequest` becomes `Ready` only when every currently desired composed
resource is ready. An observed Grafana `ProviderConfig` counts as ready without a `Ready`
condition; other composed resources need `Ready=True`. Rotating-token resources (`StackServiceAccountRotatingToken`,
`AccessPolicyRotatingToken`) are intentionally rendered one reconciliation *after* Grafana
reports the parent service-account or access-policy ID — a brand-new request is expected to take
at least two reconciliation passes.

**Diagnosis.**

```bash
kubectl describe grafanacloudstackrequest -n grafana-vending <slug>
kubectl get managed -n grafana-vending
```

Look for any composed resource stuck `Synced=False` — its condition message names the upstream
API error.

## Request waiting for a referenced stack

**Diagnosis.** Inspect the request's `ReferencedStackReady` condition. A false condition can
report `StackLookupPending`, `StackNotFound`, `StackNotReady`, `StackDeleting`,
`StackDeletionArmed` or `StackContextPending`. The last reason means the stack is Ready but
the trusted context needed by the request is still pending.

`StackLookupPending` means Crossplane has not yet returned the lookup result. Wait for the
lookup to complete; `StackNotFound` means it returned no matching stack. For existing product
resources, a completed lookup that cannot provide the required context stops reconciliation
before existing children are applied or removed.

**Fix.** Check that `spec.stackRef.name` names a stack request in the same namespace and API
version. Inspect that stack's conditions and deletion status. For `StackContextPending`, check
its observed stack identity and the dependencies needed by the request, including the organisation
ProviderConfig and managed Stack for Cloud Integrations. Wait for reconciliation after correcting
the missing dependency. An armed or deleting stack cannot admit new dependent resources.

For k6, an `unknown organization` or a region or usage refusal can mean that the referenced
stack's organisation is missing or disallowed in the k6 Composition's own registry. Update that
registry to match the approved stack configuration and wait for reconciliation. The function
stops reconciliation before applying or deleting children on this error. See
[Platform configuration](configuration.md#platform-configuration).

## Alerting routing waiting for OnCall

An existing `GrafanaAlertingRouting` request waits while Crossplane looks up its referenced
OnCall receiver and, for `grafana_alerting`, the managed Integration. If the lookup completes
without the required receiver or Integration, or the receiver is not ready, reconciliation
stops to preserve existing children. Check that `onCallRef.name` selects a ready OnCall request
in the same namespace and stack, and inspect its Integration when applicable. Wait for
reconciliation after restoring the dependency.

## Git provisioning connection waits for its credential

An existing `GrafanaProvisioningConnection` waits for Crossplane to look up its credential
Secret. If the lookup completes without a usable credential and both the Securevalue and
Connection have been observed, reconciliation reports
`provisioning credential is not materialised; refusing to withdraw the existing connection`
and preserves the children. Check the `ExternalSecret` and its target Secret named
`<request-name>-credential` in the request's namespace. The Secret must contain a non-empty
`privateKey` entry. Restore the secret-store source and wait for reconciliation.

## Two controllers fighting over the same resource

**Cause.** Argo CD's default label-based resource tracking claims Crossplane-generated children
as its own, because it inherits ownership by label rather than annotation. This produces a loop
where Argo CD and Crossplane each try to reconcile the same object toward different desired
state.

**Fix.** Set `application.resourceTrackingMethod: annotation` in the Argo CD `argocd-cm`
ConfigMap, as shipped in `deploy/argocd/argocd-values.yaml`. See
[Installation → Argo CD installation](installation.md#argo-cd-installation).

## Request stuck `Progressing` in the Argo CD UI

**Cause.** The default Argo CD health check has no opinion on Crossplane `Composition`,
`CompositeResourceDefinition`, `ProviderConfig`, or the `platform.example.org/*` custom
resources, so it may report a state that does not match actual readiness.

**Fix.** Apply the `resource.customizations` health Lua scripts from
`deploy/argocd/argocd-values.yaml`. They teach Argo CD to read Crossplane's own `Synced`/`Ready`
conditions and treat a request as `Progressing` until its composed resources are ready, `Healthy`
once they are, and `Degraded` on a `Synced=False` condition.
While a request is `Progressing`, the customisation shows a referenced-stack wait message when
available. It can also show a persistent managed-child sync failure without changing the health
classification. A request's own `Synced=False` takes precedence and makes it `Degraded`.

## Rendered request has the wrong API group

**Cause.** Every XRD, Composition, and example in this repository ships with the placeholder API
group `platform.example.org`. If a fork has not replaced it consistently, some manifests apply
against the placeholder group while others reference the real one, and the composite resource
never matches its Composition.

**Fix.** Follow the [API group replacement checklist](configuration.md#replace-the-api-group).
Use the same group in the request manifests, platform definitions and admission policy match rules.

## `PushSecret` fails to create an AWS Secrets Manager target

**Cause.** ESO 2.7.0 and 2.8.0 carry an open regression
([external-secrets/external-secrets#6593](https://github.com/external-secrets/external-secrets/issues/6593))
that sends an empty replica-region request when creating a new AWS Secrets Manager `PushSecret`
target, which AWS rejects.

**Fix.** Stay on ESO Helm chart 2.6.0 until a fixed release exists, and prove creation of a
brand-new remote secret against the fixed release before removing the pin. Do not add a replica
region merely to work around the symptom — see the pinned-versions note in
[Getting started](getting-started.md#pinned-versions).

## SSO profile Secret never syncs

**Cause.** `deploy/aws/optional-profile-secrets.yaml` is deliberately excluded from
`deploy/aws/kustomization.yaml`. Applying it before the corresponding remote secret and profile
exist leaves the `ExternalSecret` unable to resolve its `remoteRef`, and it never syncs.

**Fix.** Confirm the remote secret exists at the profile's path
(`/platform/grafana-cloud/profiles/<profile-name>`) before applying
`optional-profile-secrets.yaml`. See [Secrets → SSO and incident profile secrets](secrets.md#sso-and-incident-profile-secrets).

## An administrator's SSO change keeps getting reverted

**Cause.** `spec.sso.mode: enforced` makes Crossplane the sole owner of OAuth/SAML settings —
any UI edit is treated as drift and repaired on the next reconciliation.

**Fix.** This is expected behaviour for `enforced` mode. If stack administrators should own later
SSO edits, move the request to `createOnly` — see
[Architecture → reconciliation and out-of-band changes](architecture.md#reconciliation-and-out-of-band-changes)
for the complete mode table, and [SSO](sso.md) for the handoff semantics.

## A deleted request left the stack and tokens behind

**Cause.** This is intentional in the default mode, not a bug. Unless the request was armed with
an authorized `spec.lifecycle.externalResources: Delete`, pruning a `GrafanaCloudStackRequest`
uses `Retain`: the Kubernetes composite and composed objects disappear, while the Stack, credential
resources, and external secret-store documents are orphaned. MR-owned in-cluster connection Secrets
are not retained: Kubernetes garbage collection removes them with their owners. Before approving
any MR removal, complete the [Secret-retention proof](secrets.md#connection-secret-lifetime-and-removal-approval).
Do not treat a surviving external token or document as evidence that its local Secret survived.
Stack-local content is also retain/orphan because
deleting the Stack destroys it. `Delete` is rejected unless the request namespace, name, UID, and
immutable profile exactly match a platform-owned `deletionAuthorizations` entry; the list is empty by default.

**Diagnosis.** Inspect the request status before assuming the intent was accepted:

```bash
kubectl get grafanacloudstackrequest -n grafana-vending <slug> -o yaml
```

`status.deletionArmed=true` confirms accepted intent. Do not remove the request until
`status.deletionReady=true`; that condition means observed provider state reports
`deleteProtection=false` and ESO has finalized and successfully synced every enabled credential
PushSecret at its current generation. Arming itself never deletes anything.

**Fix.** If destruction is approved, follow the
[decommission runbook](governance.md#decommission-runbook).

## A stack consumer never produces a token

**Cause.** A `GrafanaStackConsumer` starts with one non-creating managed
`Stack` observer. It does not render the AccessPolicy, rotating token, or
PushSecret until that observer reports a positive `status.atProvider.id`. This
can fail because the selected platform profile does not authorize the exact
slug and region, its organization ProviderConfig cannot observe the stack, the
stack does not exist, or management policies were disabled on the provider.

**Diagnosis.** Inspect the consumer and its observer, then check the provider
runtime arguments and environment. Provider v2.15.0 defaults
`--enable-management-policies` to true; disabling it makes an `Observe` policy
invalid rather than safe.

```bash
kubectl get grafanastackconsumer -n <namespace> <profile> -o yaml
kubectl get stacks.cloud.grafana.m.crossplane.io -n <namespace>
kubectl get deployment -n crossplane-system -l pkg.crossplane.io/provider=provider-grafana -o yaml
```

**Fix.** Correct the platform-owned profile or provider configuration, then
wait for the observer's provider-assigned ID. Do not add a request-supplied ID,
change the realm to an organization, or create an ordinary Stack as a
workaround. The source semantics are documented in
[Consume a stack without transferring it](existing-stacks.md#consume-a-stack-without-transferring-it).

## Credential documents conflict during a stack handoff

**Cause.** A source and target full-stack Composition, or a source stack
credential and a consumer credential, are writing the same remote secret path
with `PushSecret` `Replace` behavior. They can overwrite each other's document
even while both Kubernetes resources appear healthy.

**Fix.** Freeze promotion and identify every writer and remote key. Keep
consumer credentials on their distinct profile-owned output path. Retire the
source writer and wait for its finalizer before starting a target writer for an
existing path; otherwise move consumers to a new verified path first. Follow
the ordered [full ownership transfer](existing-stacks.md#transfer-full-stack-ownership-between-clusters) procedure before resuming reconciliation.

## Running the validation gate

Run the complete local gate before opening a change. It needs the pinned envtest assets, so run
`just envtest` first and export the `KUBEBUILDER_ASSETS` path it prints.

```bash
just check
```

It performs:

- [public-release scanning](security.md#public-release-scanning);
- repository consistency checks on the platform manifests, examples and documentation;
- justfile and Go formatting, linting, dead-code and module consistency checks;
- race-enabled tests with coverage, including admission tests against an envtest API server;
- go vet;
- YAML syntax parsing;
- Kustomize rendering for the platform, AWS examples, monitoring overlay, and every catalog example.

The unit tests pin the desired-resource contracts, deterministic external identities, gating behavior for observed IDs, rotating-token parameters, least-privilege scopes, output-document shape, reconciliation modes, OAuth and SAML rendering, SSO Secret references, incident resources, the pinned Role initializer workaround, Team membership, administration and preferences, three-segment custom and fixed-role assignments, whole-target content ACLs, and safe composite status.

## Known limitations

### Permanently refused provider request shapes

A provider child rejected permanently with a 4xx does not become valid on a later reconcile.
Crossplane keeps reconciling the child, so the refusal repeats indefinitely and creates continuous
load on the vendor tenant. If an observed Grafana managed child still in the desired set has
`Synced=False` for at least 10 minutes, the claim can report `ManagedChildSyncHealthy=False`.
The check requires a matching kind and API version, a valid Kubernetes name and a nonzero
transition time. The message lists up to 10 affected Kubernetes kinds and names and the count of
any others, not provider errors. Argo CD can show
this message without changing its health classification. Inspect the named child's `Synced`
and `Ready` conditions and its events for the cause. The claim can still be Ready while a child
is being retried.

Do not wait for retries to repair a known invalid shape. Correct the claim and reapply it. For
`GrafanaProvisioningRepository`, remove `spec.repository.secure.token`, `webhookSecret`, and
`commitSigningKey`; the normal Retain lifecycle leaves the external repository and connection in
place. If correction cannot withdraw the child, use the platform's reviewed controlled-deletion
path rather than deleting the claim as a shortcut. Confirm that the refused child is gone before
expecting provider calls to stop.

Never probe a vendor request shape on a stack that anything depends on. The vendor secret API
ignores `dryRun`; two objects submitted with `dryRun=All` persisted and had to be removed. Assume
every vendor API call mutates. Use a disposable stack, record each object created by the probe, and
remove all residue afterwards. Kubernetes server-side dry run does not make a vendor API call safe.

- The upstream Synthetic Monitoring Installation resource can report Ready/Synced without configuring the product. This module therefore requires an independently observed disabled Check through the derived credential. The full bootstrap chain and the disabled verifier's zero-execution behavior still require deployed validation; no live verification is claimed here.

- The Grafana provider is experimental and may lag the Terraform provider.
- Provider schemas and Grafana APIs may expose fields that do not round-trip cleanly; test drift rather than assuming.
- The pinned provider requires the optional Role autoIncrementVersion field to be present because of an initializer defect; this reference pins it to false and omits version.
- The pinned v2.15.0 release is digest-pinned and signed by the provider's tag workflow; future upgrades must move the tag-scoped certificate identity and both digest occurrences together.
- The provider controller runs a carried build of the package tag that rotates rotating tokens in place. A provider upgrade must also rebuild the carry from the new tag and move its image digest, its verifier digest and its tag-scoped identity together; the gate refuses a carried tag that does not start with the package tag.
- AccessPolicy realm is a Block List at the pinned build where v2.13.0 generated a Block Set. This reference emits exactly one realm entry, so element ordering is not load-bearing here; a multi-realm policy would need to treat order as significant.
- Stack status gained per-service allowlist URL fields at the pinned build. They are endpoint references for retrieving source IP addresses to allow, not a means of restricting inbound access to a stack.
- The reference has no one-command destructive workflow; the authorized Delete path still requires
  three reviewed stages and a readiness wait.
- It does not provision Kubernetes, AWS infrastructure, DNS, identity providers, or incident relays.
- It uses generic starter dashboards rather than a full observability content library.
- Report, Enterprise, OnCall, plugin, and other resources require the relevant Grafana Cloud
  capabilities and entitlements.
- SSO profiles are examples and must be replaced with reviewed identity settings.
- Built-in Viewer, Editor, and Admin definitions cannot be globally rewritten through the current provider; use SSO mapping, fixed/custom roles, and content ACLs.
- Fixed role UIDs and available RBAC actions vary by Grafana version, edition, and entitlement; inventory and test them before assignment.
- FolderPermission, DashboardPermission, RoleAssignment, NotificationPolicy, and similar whole-set APIs need exactly one declarative owner per external target.
- Crossplane readiness reports only the child resources currently desired; an optional disabled domain is not health-checked.
- Secret-store publication is eventually consistent with the configured ESO refresh interval.
- A successful render or unit test does not prove acceptance by a specific Grafana Cloud region or account. Use a disposable stack for live acceptance.
- This is Grafana Cloud only; self-managed Grafana feature toggles and deployment variants are not
  supported.
- Adaptive Metrics, Logs, Traces, and Profiles are deliberately out of scope. Use the UI and
  ticket-based routes until a separately designed module is adopted. The API exposes no
  adaptive-product configuration.
- Datasource LBAC requires Grafana 11.5 or later, a Cloud or Enterprise entitlement, basic auth,
  and governance of inherited/fixed/independently managed grants that can bypass its rules.
- Fleet usage groups are UI-only and Advanced-tier. Agent Observability plugin availability and
  permissions, and Assistant terms, remain environment prerequisites.


## Next steps

- [Architecture](architecture.md) — the full reconciliation-mode table.
- [Secrets](secrets.md) — the credential flow this page's secret-related problems reference.
- [FAQ](faq.md) — shorter, less diagnostic questions.
