---
title: Migration and adoption
description: Schema-led migration across the repository's breaking API boundaries, and the non-destructive adoption path
kind: guide
reader: operator
---

# Migration and adoption

This page carries every breaking migration this repository has published. Read
the section for the boundary you are crossing. [Migrating to 4.0](#migrating-to-40)
is the current one. To adopt, consume or transfer a stack that already exists, see
[Existing stacks](existing-stacks.md).

## Migrating to 4.0

4.0 changes platform configuration and one fixed-role rule. No request field is
added, removed or renamed.

### Git Sync connections read from a consumer secret store

`GrafanaProvisioningConnection` no longer uses `secretStoreRef`. Its Composition
input must set `consumerSecretStoreRef` with a `name` and `kind`, and that store
cannot be the platform store. `GrafanaProjectContent` still uses
`secretStoreRef`.

Before upgrading:

1. Create a store named `grafana-git-sync-secrets` in each request namespace that
   uses Git Sync, following [AWS permissions](secrets.md#aws-permissions).
2. Copy each Git Sync credential to a path that store can read.
3. If you patch the Composition input, replace `secretStoreRef` with
   `consumerSecretStoreRef`.

After upgrading, point each claim's `credential.remoteRef.key` at the new path and
confirm the `ExternalSecret` is Ready.

**Outcome: refused** while the store is not configured. The renderer returns an
error and leaves existing composed resources in place. A store that is configured
but cannot read the key leaves the last synced Secret in place, because the
`ExternalSecret` keeps its target when the source is unavailable.

### Request Secrets need platform approval

`GrafanaCloudIntegrations` metrics-endpoint jobs, `GrafanaDatasourceAccess`
connections and `GrafanaAssistantGovernance` MCP servers may reference a Secret only
when `approvedCredentials` in that kind's Composition input lists it. The shipped
list is empty.

Before upgrading, list every Secret these requests reference, review each one, and add
an entry with its namespace, name and endpoint hosts. See
[Approved request credentials](configuration.md#approved-request-credentials). Change
any `http://` endpoint that uses a Secret to HTTPS.

**Outcome: refused** for a request that references an unlisted Secret or host. The
renderer returns an error and leaves existing composed resources in place. Requests
that reference no Secret are unaffected by this approval rule, but a datasource connection
that sets a URL also needs an approved Secret reference. Check the
[datasource migration steps](reference/request-schema.md#migration-from-v4) before upgrading.

### The public-dashboard fixed role follows the platform profile

`GrafanaTeamAccess` can assign `fixed:dashboards.public:writer` (UID
`fixed_f_GHHRBciaqESXfGz2oCcooqHxs`) only when the referenced stack's profile is in
`publicDashboardProfiles`. Custom roles already follow that list. Other fixed roles
and the basic roles are unaffected.

Before upgrading, remove that UID from `spec.fixedRoleUids`, or add the stack's
profile to `publicDashboardProfiles` in the `GrafanaTeamAccess` Composition input.
Removing the UID from the request does not remove an existing assignment from
Grafana, because the common management policies retain external resources. Remove
the assignment in Grafana as well.

**Outcome: refused** for a request that still assigns the role without an allowed
profile. The renderer returns an error and leaves existing composed resources in
place, so other changes to that request also wait until it is corrected.

## Migrating to 2.0

2.0 changes one request kind: `GrafanaProvisioningRepository`. Every other
request API is unaffected, and no 1.x request of any other kind needs an edit.

### `GrafanaProvisioningRepository` provider settings moved into a typed block

1.x accepted exactly one repository shape: `url`, `branch` and `path` were
required directly on `spec.repository`.

```yaml
spec:
  repository:
    uid: example-application-overview
    title: Example application overview
    url: https://github.com/example/grafana-dashboards
    branch: main
    path: application-overview
    connectionRef:
      name: existing-grafana-connection
```

2.0 accepts six provider shapes, so those three fields moved into a block named
by a required `type` discriminator. `spec.repository.required` is now `uid`,
`title`, `type`, `connectionRef`, `sync` and `workflows`. The request above
becomes:

```yaml
spec:
  repository:
    uid: example-application-overview
    title: Example application overview
    type: github
    github:
      url: https://github.com/example/grafana-dashboards
      branch: main
      path: application-overview
    connectionRef:
      name: existing-grafana-connection
    sync:
      enabled: true
      target: folder
      intervalSeconds: 60
    # Empty means this Git-provisioned subtree is read-only from Grafana.
    workflows: []
```

`type` accepts `local`, `github`, `githubEnterprise`, `git`, `bitbucket` and
`gitlab`. A fail-closed admission rule requires exactly the block matching
`type` and refuses every other provider block, so a request naming `github`
while carrying a `gitlab` block is rejected rather than silently pruned.

**Outcome: rejected.** Every 1.x request is refused at admission until it is
restructured, because `url`, `branch` and `path` no longer exist on
`spec.repository` and `type`, `sync` and `workflows` are all required.

### `sync` and `workflows` are required, not defaulted

1.x hard-coded the sync block in the renderer and emitted no change workflows at
all. 2.0 takes both from the request and supplies no default, so both keys are
required.

`sync` requires `enabled`, `target` and `intervalSeconds` together.
`sync.target` accepts `folder` and `folderless`; `instance` is present in the
schema enum but refused by a fail-closed admission rule, because an
instance-target repository claims the whole instance rather than one folder
subtree, which is the two-owner conflict GCV-0023's decision exists to prevent.

`workflows` items are `write` and `branch`. An explicit empty list keeps the
subtree read-only from Grafana, which is the behaviour 1.x had with no way to
express anything else.

**Outcome: rejected** if either key is omitted.

### `stackRef.name` and `repository.uid` are immutable

Both were mutable in 1.x. In 2.0 an update that changes either is refused.

The guard closes a retargeting path: `repository.uid` and the stack reference
together are the external identity of an already-created Grafana repository, so
changing one on an existing request pointed a live external resource at a
different stack or a different repository rather than creating a new one.
**Outcome: rejected on update.** An existing object retains its current values
without an edit; to change either, delete the request and create a new one under
the decommission contract.

### `secure` fields take a name, never a credential

The `create` form of every `secure.<key>` field is unrepresentable, on this kind
and on `GrafanaProvisioningConnection`. A credential reaches Grafana only as a
secure value the composition itself creates from a Kubernetes Secret, referenced
by name. HTTPS URLs also reject userinfo, so a credential cannot be smuggled
through `https://user:token@host`. **Outcome: rejected** for any request that
carried a credential literal; no 1.x request could have, because the field did
not exist.

### Verification after the 2.0 migration

Apply each restructured request and confirm it is admitted, then confirm the
rendered `RepositoryV0Alpha1` carries the provider block you selected. A request
refused at admission names the exact rule that refused it.

## Migrating to 1.0

This historical section compares the pre-breaking 0.x checkout baseline
`85c4344a5146eea98b4bfa9fb1c110858cd1f152` with the 1.0 `platform/apis/` schemas.
That baseline is an earlier 0.x checkout, not a `v0.1.0` tag: the parent of the
first breaking commit already contained the multi-organization schema seam, so
this comparison deliberately includes it rather than treating that seam as a
compatible starting point.

The original admission defects from the 1.0 release cycle were repaired before
release: the agent-observability `collectionRefs` set-list items have the
required atomic map declaration, and every XRD installs into the pinned real
API-server harness.

The explicit-null boundary is measured separately. Under the shipped
`nullable: true` schema, Kubernetes persists `spec.scim: null` with the key
present. CEL `has()` does not see that null-valued field, so admission accepts
it. The renderer sees the persisted key, refuses the request and emits no
children. Omitted `scim` stays absent. This reconcile-time fail-closed boundary
was accepted by the owner on 2026-09-08; it is not an unresolved schema repair
or supported SCIM configuration.

The guide uses these outcomes precisely:

- **Rejected** means the current schema or request renderer refuses a create,
  apply, or reconciliation until the request is changed.
- **Silently changed** means the old schema accepted an input but pruned it;
  it never represented an active request setting.
- **Unaffected** means an existing object can retain its old shape. An added
  API kind has no existing object to migrate.

## Migration order

1. Inventory `GrafanaCloudStackRequest` objects and the platform organization
   registry before applying the new XRDs.
2. Choose one registered organization key for every existing stack request and
   add it in a reviewed change. The key must permit that request's existing
   region and usage.
3. Remove any attempted `spec.scim` input. Use the supported external-group
   mapping APIs instead.
4. Decide whether the old stack must be replaced to gain retention or expiry.
   Those choices cannot be added after creation.
5. Rehearse the same-identity organization move in a disposable environment
   first. Freeze automated promotion and inventory the request, existing
   managed children, their external identities, connection Secrets, provider
   configuration, output writers and readers. Keep external deletion protection
   on throughout; this move is not the [cross-cluster ownership transfer](existing-stacks.md#transfer-full-stack-ownership-between-clusters).
6. Apply the new XRDs and use a reviewed adoption mapping or dedicated migration
   Composition to attach the **existing managed children** to the migrated
   request. A plain re-apply is not the proven route. Preserve the external
   stack identity and original children: never delete or recreate a managed
   resource or its connection Secret during the move. Keep ProviderConfigs and
   ExternalSecrets in place, and do not remove finalizers. Stop on a Create
   attempt for an inventoried object, identity change or deletion event.
7. Verify fresh publication at the organization-segmented output path. Retain
   legacy output documents under their unchanged `None`/`Retain` policies;
   moving the writer does not authorize deleting the old documents. Cut
   accessible readers over to the new path before declaring completion.
8. Collect the completion witness below, then restore automation only after
   the original children are re-attached and the steady-state checks pass.

This inert shape illustrates the required addition; `example-primary` is a
placeholder registry key, not a deployable identity.

```yaml
apiVersion: platform.example.org/v1beta1
kind: GrafanaCloudStackRequest
metadata:
  name: examplestack01
  namespace: example-vending
spec:
  displayName: Example stack
  slug: examplestack01
  region: prod-us-central-0
  usage: development
  organization: example-primary
```

## Existing request kinds

The baseline already exposed `GrafanaCloudStackRequest`,
`GrafanaCustomRoleBinding`, `GrafanaTeamAccess`, and
`GrafanaContentAccessPolicy`. The custom-role definition moved from the old
combined stack file into its own file, but its kind and schema are unchanged.
`GrafanaTeamAccess` and `GrafanaContentAccessPolicy` are also unchanged, so
their existing requests are **unaffected**.

### Stack request changes

| Change | Before shape | 1.0 shape and adopter action | Existing 0.x request outcome |
| --- | --- | --- | --- |
| Organization | `spec` required `displayName`, `slug`, `region`, and `usage`. | `spec.organization` is additionally required, is 1-63 lowercase DNS-label characters, and is immutable. Add a permitted registry key before the next reconciliation; changing that key later requires a replacement request. | **Rejected** while absent: the current schema requires it and the renderer also refuses a stack claim without it. |
| Output identity consequence | Output identity was based on `{prefix}/{region}/{usage}/{slug}`. | The organization requirement makes the output identity `{prefix}/{organization}/{usage}/{slug}`. Review external-secret access and consumers after migration. | **Unaffected** until the reviewed organization migration is applied; that deliberate update then selects a different output location. |
| Product switches | No `products` object. | Optional `spec.products.applicationObservability`, `kubernetesObservability`, and `databaseObservability`, each defaulting to `false`. Set only the switches the platform has approved. | **Unaffected** when omitted; all three default to disabled. |
| SCIM compatibility input | No declared `spec.scim`; an unknown field was pruned by the structural schema. | `spec.scim` is preserved for the intended presence rejection, `!has(self.scim)`. It is not supported configuration. Remove it and use external-group mappings. | The old attempted input was **silently changed** by pruning. Non-null input is **rejected**. Explicit null is admitted and persisted with its key present, then **rejected at reconcile** with zero children. This is the accepted fail-closed boundary, not supported SCIM configuration. |
| Retention | No retention selection. | Optional `spec.retention`, but if selected it requires `class`. Its presence cannot be added or removed after creation and the value is immutable. Choose it only for a newly created replacement request. | **Unaffected** when omitted. An existing request cannot be updated to add it; that update is **rejected**. |
| Expiry | No expiry selection. | Optional `spec.expiry`, but if selected it requires RFC3339 `expiresAt`. Presence is creation-time-only; `expiresAt` is immutable. `extensions` defaults to `[]`, requires `extendedTo`, `reason`, `requestedBy`, and `recordedAt` per entry, and is append-only. Create a replacement request if an existing stack needs expiry. | **Unaffected** when omitted. Adding or removing it, changing the original deadline, or removing/changing an extension is **rejected**. |

The creation-time-only rules are intentionally stricter than ordinary
immutability. `retention` and `expiry` cannot be selected later, so a failed
attempt cannot be repaired with a second update. Plan a replacement request,
including any required data or credential handoff, before making either
selection.

## New request APIs

The following APIs illustrate additions since the baseline. The complete current
inventory is in [Request schema](reference/request-schema.md). They do not alter an existing
0.x object and are therefore **unaffected** until an adopter deliberately
creates one. The required shape below is the create contract; nested required
fields apply only when their optional enclosing list or object is supplied.

| New kind | 1.0 create contract | Adopter action and existing-object outcome |
| --- | --- | --- |
| `GrafanaStackInventory` | `stackRef.name` is required. Each optional `declared` entry requires `apiVersion` and `kind`, and must identify an object with `externalName`, `name`, `email`, or `login`. | Create only for reviewed, observe-only inventory. No legacy kind exists, so existing requests are **unaffected**. |
| `GrafanaFleetPipelines` | `stackRef.name` and `profile` are required. | Select a platform-owned profile; it is a new request and existing requests are **unaffected**. |
| `GrafanaAlertingBundle` | `stackRef.name` and `provenance` are required. Optional contact points, mute timings, templates, inhibition rules, and rule groups have their own required names and payload fields. | Choose `enforced` or `createOnly` provenance before creating it. Existing requests are **unaffected**. |
| `GrafanaAgentObservability` | `stackRef.name` is required. Optional guard and workload lists have required identities and, for evaluators, `evaluatorId`, `kind`, `config`, `outputKeys`, and `version`. | Create a separate opt-in request; do not expect a stack request to infer workload rules. Existing requests are **unaffected**. |
| `GrafanaAssistantGovernance` | `stackRef.name` and `termsAcceptance.accepted` are required. Rules and MCP servers default to empty lists; supplied entries require their names and scopes. | Record acceptance, then create this separate request. Existing requests are **unaffected**. |
| `GrafanaDatasourceAccess` | `stackRef.name`, `datasource.uid`, `datasource.name`, `datasource.type`, `datasource.authMode`, and `teams` are required. `metadata.name` must equal `datasource.uid`; the UID and stack reference are immutable. | Create one namespace-local owner for a datasource. The immutability rule rejects later UID or stack-reference changes, but there is no 0.x object to migrate. |
| `GrafanaProvisioningRepository` | `stackRef.name` and `repository.uid`, `title`, `url`, `branch`, `path`, and `connectionRef.name` are required. A `dashboard` field is rejected. | Create it for a Git-provisioned subtree and keep classic Dashboard ownership on the stack request. Existing requests are **unaffected**. |
| `GrafanaK6Project` | `stackRef.name`, `grafanaUser`, and `allowedLoadZones` are required. | Create a dedicated project request after the referenced stack is ready. Existing requests are **unaffected**. |
| `GrafanaSyntheticMonitoring` | `stackRef.name` is required and `metadata.name` must equal it. Each supplied check requires `name`, `type`, `target`, `frequencySeconds`, and `probeNames`; HTTP checks require only `http.method`, and browser checks require only `browser.script`. The stack reference is immutable. | Create a separate check-set owner. Invalid check-mode combinations and later stack-reference changes are **rejected**; existing requests are **unaffected**. |
| `GrafanaStackLadder` | `organization`, `region`, `promotionDirection`, `rungs`, and `repository` are required. A repository requires `url` and `path`; each rung requires `name`, `slug`, `displayName`, `usage`, `branch`, and `connectionRef.name`. Organization, region, rung names/order, and rung slugs are immutable. | Define the complete ladder at creation. Later changes to those identities are **rejected** and require a separately reviewed migration; existing requests are **unaffected**. |

## What is newly required, immutable, and optional

The distinctions matter during adoption:

- **Newly required on the existing stack kind:** `spec.organization`. It is
  also immutable, so validate the selected registry key before applying it.
- **Newly creation-time-only on the existing stack kind:** the presence of
  `spec.retention` and `spec.expiry`. Within them, `retention.class` and
  `expiry.expiresAt` are immutable; expiry extension records can only be
  appended.
- **Newly optional on the existing stack kind:** `spec.products` and its three
  false-defaulted switches. Leaving them absent does not enable a product.
- **Newly immutable on newly introduced kinds:** datasource UID and stack
  reference, synthetic-monitoring stack reference, and ladder organization,
  region, rung identities, and rung order. These constrain updates only after
  the adopter has chosen to create that new kind.

## Verification after migration

Use the current XRDs as the contract, then check the request rather than only
the apply exit code:

```bash
kubectl apply --dry-run=server -f migrated-stack.yaml
kubectl get grafanacloudstackrequest -n example-vending examplestack01 -o yaml
```

Confirm that the selected organization resolves in the platform registry, that
the rendered output location uses the organization segment, and that no
rejected compatibility or creation-time-only change remains in the request.
Keep all examples outside the live-request directory until that review is
complete.

For the same-identity organization move, collect a dated completion witness:

- The request and its dependents report `Synced=True` and `Ready=True` for
  their **current generations**, with the original managed children attached
  and their inventoried external identities unchanged. An old green condition
  or a successful apply is not enough.
- The new-path publication status is current-generation and fresh after the
  move. For a PushSecret, check ESO's `Ready=True` with reason `Synced` and
  its publication freshness, rather than assuming Crossplane conditions apply.
  Compare a hash of the delivered credential with the source connection Secret
  without recording the credential value.
- An accessible reader census shows no reader configured for the old path;
  record the census scope and the new path used by each reader. This does not
  establish the state of readers outside the accessible environment.
- The in-stack orphan census is empty, and the inventoried original children
  survived without managed-resource or connection-Secret deletion/recreation,
  ProviderConfig or ExternalSecret deletion/recreation, or finalizer removal.
- Legacy documents remain covered by the unchanged `None`/`Retain` policies,
  and automation has been restored after the checks. Policy evidence is not a
  direct readback of the legacy remote documents.

This witness proves the scoped move and fresh delivery, not natural credential
rotation. Do not infer direct legacy remote readback, outside-host reader
cutover or natural rotation from it.

## Existing-stack ownership and cross-cluster consumption

Adopting an existing stack, consuming it from a second cluster and transferring its ownership
are not version upgrades. See [Existing stacks](existing-stacks.md).
