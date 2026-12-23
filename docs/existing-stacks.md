---
title: Existing stacks
description: Consume, transfer or adopt a Grafana Cloud stack that already exists, without creating a second one
kind: guide
reader: operator
---

# Existing stacks

This page covers a Grafana Cloud stack that already exists: what a request for a taken slug does,
how to consume a stack from another cluster, how to transfer its ownership and how to adopt its
resources. For breaking schema changes between releases, see
[Migration and adoption](migration-1.0.md).

Consuming and transferring are two deliberately separate operations. A
`GrafanaStackConsumer` creates a new, profile-owned credential for a stack that
another cluster already owns. It does **not** transfer ownership of the stack
or reuse the source stack's credentials. Moving the `GrafanaCloudStackRequest`
itself transfers ownership and must have no overlapping full-stack writers.

## Existing-slug result

**Observed on one live stack: adoption by external name retained the same
external identity.** The [organization move](migration-1.0.md#migration-order) kept external deletion protection on
throughout. Original managed children survived and were re-attached; no managed
resource, connection Secret, ProviderConfig or ExternalSecret was deleted or
recreated, and no finalizer was removed. New-path publication was
current-generation and fresh, its credential hash matched the source, the
accessible reader census had no old-path reader, and the in-stack orphan census
was empty. Legacy documents were retained under unchanged `None`/`Retain`
policies, and automation was restored. This observation does not include direct
legacy remote readback, readers outside the accessible environment or natural
credential rotation.

**Source-derived mechanism: adopt and reconcile; do not duplicate.**
A newly reconciled `GrafanaCloudStackRequest` renders a managed `Stack` with
`crossplane.io/external-name` set to its slug. The pinned Terraform provider
reads that identity through `GetInstance`, so Crossplane can observe an active
existing stack before it considers its Create branch. A found stack therefore
is adopted into reconciliation; if its desired fields differ, the normal
management policy permits an update. The Terraform resource's direct Create
path also rejects an already-taken slug, so a Create branch that is reached
fails as a conflict rather than making a second stack.

The live observation supports the same-identity route above, not every possible
adoption or cross-cluster handoff. The observe-before-create mechanism, drift
update behaviour, and taken-slug Create conflict described here remain
source-derived claims; those branches were not all exercised by that move.
Do not use a production stack to test them. Validate the provider version,
provider configuration, rendered external name and child-attachment plan in a
disposable environment before a production handoff.

The conclusion depends on the pinned provider version and its enabled
management-policy support:

- Provider v2.14.0 pins Crossplane Runtime v2.1.0, Upjet v2.2.0, and Terraform
  Provider Grafana v4.45.1 in its [module definition](https://github.com/grafana/crossplane-provider-grafana/blob/v2.14.0/go.mod#L5-L18).
- Its namespaced Stack controller wires management policies into both the
  connector and reconciler when the feature is enabled
  ([controller](https://github.com/grafana/crossplane-provider-grafana/blob/v2.14.0/internal/controller/namespaced/cloud/stack/zz_controller.go#L44-L64)).
  Provider v2.14.0 defaults `--enable-management-policies` to `true` and also
  accepts `ENABLE_MANAGEMENT_POLICIES`; keep that setting enabled
  ([provider entry point](https://github.com/grafana/crossplane-provider-grafana/blob/v2.14.0/cmd/provider/main.go#L50-L58), [feature activation](https://github.com/grafana/crossplane-provider-grafana/blob/v2.14.0/cmd/provider/main.go#L107-L134)).
- With the feature disabled, Runtime v2.1.0 rejects a non-default policy. With
  it enabled, `Observe` alone has no Create action
  ([validation](https://github.com/crossplane/crossplane-runtime/blob/v2.1.0/pkg/reconciler/managed/policies.go#L148-L170), [action resolution](https://github.com/crossplane/crossplane-runtime/blob/v2.1.0/pkg/reconciler/managed/policies.go#L183-L221)).
- Runtime observes before it reaches Create. In Observe-only mode a missing
  external resource is reported as an error, while Create is entered only when
  `ShouldCreate` is true
  ([observe and missing-resource path](https://github.com/crossplane/crossplane-runtime/blob/v2.1.0/pkg/reconciler/managed/reconciler.go#L1118-L1145), [Create gate](https://github.com/crossplane/crossplane-runtime/blob/v2.1.0/pkg/reconciler/managed/reconciler.go#L1289-L1312)).
  A normal managed Stack updates observed drift when Update is allowed
  ([update gate](https://github.com/crossplane/crossplane-runtime/blob/v2.1.0/pkg/reconciler/managed/reconciler.go#L1451-L1511)).
- The provider explicitly defaults Cloud Stack import identity to the slug,
  uses `ExternalNameAsID`, and disables the name initializer
  ([Cloud configuration](https://github.com/grafana/crossplane-provider-grafana/blob/v2.14.0/config/grafana/cloud.go#L62-L80)).
  Upjet puts that external identity into Terraform parameters, reconstructs a
  missing state with that ID, and refreshes it before reporting ResourceExists
  ([ID parameters](https://github.com/crossplane/upjet/blob/v2.2.0/pkg/controller/external_tfpluginsdk.go#L126-L153),
  [initial state](https://github.com/crossplane/upjet/blob/v2.2.0/pkg/controller/external_tfpluginsdk.go#L242-L306),
  [refresh](https://github.com/crossplane/upjet/blob/v2.2.0/pkg/controller/external_tfpluginsdk.go#L473-L493)).
- The Terraform Stack resource defines the provider-assigned ID and importer
  ([resource schema](https://github.com/grafana/terraform-provider-grafana/blob/v4.45.1/internal/resources/cloud/resource_cloud_stack.go#L67-L92)), reads a stack through its identity
  ([read path](https://github.com/grafana/terraform-provider-grafana/blob/v4.45.1/internal/resources/cloud/resource_cloud_stack.go#L559-L577)), and rejects a taken active slug on Create
  ([Create path](https://github.com/grafana/terraform-provider-grafana/blob/v4.45.1/internal/resources/cloud/resource_cloud_stack.go#L349-L430)).

## Consume a stack without transferring it

Use `GrafanaStackConsumer` only after the platform has approved a profile whose
`providerConfigName`, target slug and region, scopes, consumer name, and output
secret path are all fixed. The request supplies the target slug, region, and
profile; it never supplies a stack ID, provider configuration, scopes, consumer
identity, or output path. Its namespace must equal the profile namespace and its
name must equal the profile name. The stack and profile are immutable.

The consumer first renders the namespaced mutating `Stack` with
`managementPolicies: ["Observe"]` and an external name equal to the slug. It
must emit no AccessPolicy, rotating token, or PushSecret until
`status.atProvider.id` is present. That ID is provider-observed input to an
AccessPolicy realm of type `stack`; an organization realm is not an equivalent
fallback.

1. Confirm the target profile authorizes the exact slug and region and that its
   organization `ProviderConfig` is healthy. Confirm the provider's
   management-policy feature remains enabled.
2. Apply the consumer request and wait for the observer to report a positive
   `status.atProvider.id`. A missing stack is a reconciliation error, not
   permission to create one.
3. Verify that the rendered AccessPolicy realm uses that observed ID, then wait
   for the rotating-token child and its PushSecret to become Ready and Synced.
4. Consume the **new profile-owned output path** only after its document has
   been verified. The consumer profile's name and output path must be unique in
   every cluster targeting that organization and must not be the source stack
   credential path. Admission enforces uniqueness within the local profile list;
   the platform owner must enforce the cross-cluster boundary.

This operation leaves the source `GrafanaCloudStackRequest`, its external
Stack, and its credential documents in place. It is appropriate when a second
cluster needs a separate credential, not when that cluster will own the stack.

## Transfer full stack ownership between clusters

This is a controlled ownership handoff, not a consumer rollout. A source and
target full-stack Composition must never concurrently reconcile the same slug,
and two `PushSecret` resources using `Replace` must never concurrently write
the same remote key.

External-object retention does **not** retain the MR-owned in-cluster connection
Secret. The current provider v2.15.0 pins
[crossplane-runtime v2.4.0](https://github.com/grafana/crossplane-provider-grafana/blob/v2.15.0/go.mod#L8),
which [sets the MR controller owner reference on its connection Secret](https://github.com/crossplane/crossplane-runtime/blob/v2.4.0/pkg/resource/resource.go#L94-L105).
The [local publisher relies on Kubernetes garbage collection](https://github.com/crossplane/crossplane-runtime/blob/v2.4.0/pkg/reconciler/managed/api.go#L158-L194);
the [no-Delete removal path](https://github.com/crossplane/crossplane-runtime/blob/v2.4.0/pkg/reconciler/managed/reconciler.go#L1029-L1057)
clears the MR finalizer without detaching that ownership. Policies
[without Delete](https://github.com/crossplane/crossplane-runtime/blob/v2.4.0/pkg/reconciler/managed/policies.go#L225-L268)
retain the external object, not its local Secret. Normal garbage collection
removes the Secret after MR removal in both Retain and controlled-Delete paths.
A consumer reference or a same-named replacement MR does not prevent this.
This removal-based handoff is separate from the observed same-identity move
above, which preserved the original MRs and connection Secrets.

**Before approving any source MR removal**, complete the
[Secret-retention proof](secrets.md#connection-secret-lifetime-and-removal-approval).
Inventory live Secret ownership and consumers before any owner disappears.
For every credential needed during the handoff, prove a current, readable copy
survives outside the removed owner's garbage-collection chain, and verify that
each continuing consumer has switched to and authenticated with that copy.
Use an independently managed Secret or a verified external document with an
independently managed reader; another `ExternalSecret` scheduled for removal is
not such a reader. Rehearse survival after owner removal and verify expiry and
replacement/rotation coverage, since removing the MR stops its rotation. Record
references and proof results, never credential values. Stop before removal if
any required Secret's survival or consumer handoff is unproven. `Retain`,
`PushSecret: None` and deletion readiness alone do not satisfy this prerequisite.

1. Freeze source and target promotion. Inventory the source request, all
   composed-resource external names, non-secret provider IDs, dependent
   requests, and every remote credential document path. Render the target
   request and compare its proposed ownership and output paths before either
   cluster reconciles it.
2. On the source request, confirm `spec.lifecycle.externalResources: Retain`
   and that deletion is not armed. `Retain` is the default, but an earlier
   approved Delete path must be disarmed before continuing. Record the source
   stack's Ready and Synced conditions and the evidence that the external stack
   exists.
3. If a target cluster needs credentials during the handoff, use the consumer
   procedure above with a distinct profile-owned consumer name and output path.
   Move that consumer to its new document and verify it. Do not point it at, or
   let it replace, the source stack credential document.
4. Before removing any source MR, verify the Secret-retention proof above for
   every required credential, including consumer handoff to its independently
   surviving copy. Inventory all source credential identities and delivered
   copies as described in [Retire the source-held credentials](#retire-the-source-held-credentials)
   before their writers or owners disappear. Remove the source dependent
   requests and their writers through reviewed GitOps changes first, after
   verifying each managed resource uses a non-deleting policy. The Stack
   request's `Retain` field does not configure independent dependent requests.
   Wait for their Kubernetes objects and finalizers to disappear, including
   whole-set and output-document writers.
   Then remove the source full-stack request only after the same Secret proof
   holds for its children. Wait for its composite and composed-resource
   finalizers to disappear, and prove the external Stack still exists and each
   required credential copy remains readable by its continuing consumers.
   Expect the original MR-owned Secrets to be garbage collected; do not rely
   on their continued presence. Do not continue while any source writer remains
   active.
5. Only after step 4, apply the target `GrafanaCloudStackRequest` with the same
   slug and reviewed organization, region, usage, and lifecycle values. Watch
   the managed Stack's external name and conditions. Stop on any Create event,
   changed identity, unexpected update, or external deletion.
6. Check the entire rendered target graph. The full-stack Composition can
   create core service accounts, tokens and content automatically after Stack
   observation; it has no generic one-family-at-a-time adoption switch. Review
   those identities and effects before step 5. Separately owned dependent APIs
   can be reintroduced one at a time after their former writers are gone.
   Provider-assigned credential identities are not inferred from Kubernetes
   names: new credentials may be minted, and retained source credentials must
   be retired through the procedure in
   [Retire the source-held credentials](#retire-the-source-held-credentials)
   once consumers have moved.
7. Handle the generated-credentials path explicitly. A retained source
   PushSecret document can remain in the secret store, but it is no longer a
   current writer. If the target keeps that path, start its writer only after
   the source writer is gone. If the target uses a new path, migrate every
   consumer and verify the new document before retiring access to the old one.
8. Resume promotion only after the target reports Ready and Synced, the final
   inventory matches, each consumer uses its intended path, and rollback has
   been rehearsed without deleting the external Stack.

## Retire the source-held credentials

Step 8 ends with the target owning the stack. It does not end with the source
cluster holding nothing. Under `Retain`, removing a Kubernetes object is
deliberately not a revocation: the external AccessPolicy, its rotating token
and retained external secret-store documents can outlive the cluster that
vended them. A retained token can authenticate with its original scopes until
expiry or revocation; MR removal stops rotation but is not revocation. Its
MR-owned connection Secret does **not** survive owner removal unless an
independent retention mechanism was proved before removal. Retiring the
external identities and any surviving delivered copies is a separate, ordered
step, and it is the last one in the handoff.

Four classes of credential identity or delivered copy are in scope. The first
three carry provider-assigned identities that are never derivable from a
Kubernetes name;
the fourth is the delivered copy of a credential rather than the credential
itself:

- the source `AccessPolicy`, keyed `region:policyID`;
- **every** `AccessPolicyRotatingToken` that policy issued, each keyed
  `region:tokenID`. These are the live secrets. Do not assume one token per
  policy: inventory them from the provider side rather than from the source
  cluster's rendered children, because a token issued out of band is invisible
  to the cluster and is exactly the one that outlives the migration;
- any `StackServiceAccount` the source full-stack Composition created
  automatically, keyed `stackSlug:serviceAccountID`, together with its
  every `StackServiceAccountRotatingToken` issued against it. The service
  account is an identity; its tokens are the administrator credentials the
  stack-local provider configuration authenticates with. Every rotating token
  authenticates on its own, so each is a live secret, and retiring one covers
  none of the others. Track each token and its own consumers separately through
  the replacement proof and the cleanup;
- the delivered copies: the remote secret-store document the source `PushSecret`
  wrote, the original MR-owned connection Secret it read from, and every
  independently retained copy created for the handoff. The original connection
  Secret is inventoried before removal, not assumed to remain afterwards.

Inventory the first three from the managed resource external-name annotations
and provider status before anything is removed. The fourth is not a managed
resource and has no external name, so record it separately from the `PushSecret`
itself: its namespace and name, each
`spec.data[].match.remoteRef.remoteKey` it writes, the `spec.secretStoreRefs`
entry that key is written through together with the backend and tenant that
store resolves to, and the namespace and name of the source Secret in
`spec.selector.secret.name`. Record that Secret's live `ownerReferences` and
owner UID, its consumers, and the references and ownership of any independently
surviving copies. Complete this inventory and the Secret-retention proof
**before** step 4 removes any source MR, not after the transfer is finished.

Record the store identity with every key, and compare on the pair. A
`remoteKey` is only unique within its store: the same key string in two
different stores is two different documents, so comparing keys alone will
either spare a stale source document or delete a live target one. Removing the
`PushSecret` is what makes all of these references unrecoverable, so record them
first and use the recorded values in the cleanup step.

**Check every source `PushSecret` for `spec.deletionPolicy: None` here, during
the inventory, before step 4 of the transfer procedure above removes the
output-document writers.** That is the last moment the check is possible. This
repository renders `Delete` whenever the request has deletion armed, and
removing a `PushSecret` under `Delete` deletes the remote document with it,
destroying the credential delivery before any retirement check has run and
destroying it for the target as well if the target adopted that path. Correct
the policy, or disarm deletion, before any writer is removed.

A credential you did not record here cannot be revoked from any cluster
inventory afterwards, because no cluster names it any more. The Grafana Cloud
organization's own listing is then the authoritative record of its identity, and
the only place you can go to revoke it. That is separate from its *value*, which
may still sit in remote documents, in a CI secret, or in some other out-of-band
copy that no inventory will show you.

**Prove the replacement before retiring anything.** Every one of these must
hold. They are not all observed in the same place, and the difference matters:
points 1 to 5 read the target cluster and the provider identities it reports,
while point 6 can only be answered by the consumers themselves and by
provider-side authentication records. Nothing this repository ships observes any
of it, so treat the whole list as an operator prerequisite. A target composite
reporting Ready and Synced does not by itself prove a distinct credential was
minted or that any consumer has adopted it. This replacement proof precedes
revocation; it does not replace the earlier Secret-survival and consumer-handoff
proof required before source MR removal.

1. the target composite reports Ready and Synced;
2. the target `AccessPolicy` reports a provider-assigned `status.atProvider`
   policy ID that is **different** from the inventoried source policy ID. An
   identical ID means the target adopted the source policy rather than minting
   its own. That retires the *policy* from this procedure and nothing else: its
   rotating tokens, any service-account tokens, and every delivered copy are
   still source-held and still go through the rest of these checks. Skip the
   policy revocation in the retirement steps, and record explicitly that you did
   and why, so the next operator does not read the gap as an omission;
3. **every** target `AccessPolicyRotatingToken` for that policy reports Ready
   and Synced, and each of their provider-assigned token IDs differs from
   **every** source token ID inventoried for the policy. Both sides are sets:
   check all target tokens against all source tokens, not one against one. The
   policy comparison in point 2 does not cover this, because a token is a
   separate provider identity, and a match on any pair means that source token
   is still the live credential. Proceed only when all target tokens are Ready
   and Synced and no pair matches;
4. the target `PushSecret` reports the ESO condition `Ready=True` with reason
   `Synced`. That is ESO's own condition, not the Crossplane `Ready` and
   `Synced` pair used elsewhere in this guide. Then securely compare the target
   remote document with the target token MR's current connection Secret and
   confirm they hold the same target credential without recording its value.
   Verify any independently managed reader or handoff copy used by continuing
   consumers against that credential as well. Do not require the original
   source connection Secret to exist after its MR was removed; it is normally
   garbage collected. A Secret has no Ready/Synced conditions to substitute for
   direct value verification; publication conditions alone are not value proof;
5. for every retained `StackServiceAccount`, and for **every** rotating token
   inventoried against it, the target reports its own provider-assigned
   service-account ID and token IDs, and each of those target IDs differs from
   **every** inventoried source ID for that identity, not from a
   position-matched one. Do not revoke while any target ID matches any source
   ID. These are separate identities from the access policy and they need their
   own comparison; a Ready target composite does not imply they were replaced;
6. every active consumer has demonstrably **reloaded** the target credential.
   Reading the target path is a configuration fact, not a runtime one: a process
   that loaded the source token at start-up keeps presenting it until it
   restarts or refreshes, and it will keep succeeding right up to the moment you
   revoke. A successful call after the write is not enough on its own either,
   because the call succeeds identically on the old credential. Take either an
   explicit per-consumer reload confirmation, or provider-side evidence that the
   successful operation authenticated as the **target** token ID. A configured
   path, a healthy target cluster and a green request are together still not
   this evidence.

**Then retire, in this order.** The order is not cosmetic: removing the
Kubernetes owner first is what stops the source Composition from immediately
re-minting whatever you revoke.

1. Confirm the source `PushSecret` writer is gone. Step 4 of the transfer
   procedure above will normally have removed it already; remove it here if it
   has not, through a reviewed GitOps change. Either way it must have carried
   `spec.deletionPolicy: None` when it was removed, per the inventory check
   above. Under `None` removal does not delete the remote document; that policy
   alone proves neither freshness nor token validity nor local Secret survival.
   Before any remaining writer or MR is removed, verify the earlier independent
   Secret-survival and consumer-handoff proof still holds. Verify any source
   credential still required during the handoff remains unexpired and readable
   through its surviving copy. If a writer was removed under `Delete`, stop and
   verify the backend outcome: required delivery may have been destroyed, so
   recovery rather than credential retirement may be needed.
2. Remove **every** inventoried source rotating token object for that policy,
   then the AccessPolicy object, from the source cluster, still under
   non-deleting policies, and wait for their finalizers to clear. Repeat step 1
   for each token that had a writer of its own. Nothing has been revoked yet at
   this point. Garbage collection can now remove each token MR's connection
   Secret. If these owners were already removed during transfer step 4, verify
   their absence and use the recorded inventory; do not recreate them to make
   this checklist possible. Stop before any new removal lacking the required
   independent-copy and consumer-handoff proof.
3. Revoke at the provider: every inventoried token for that policy first, one at
   a time, and the policy itself only once none remain. Revoking the policy
   invalidates its tokens, so the reverse order leaves a window where the policy
   is gone and each token's failure mode is harder to attribute. A token you
   inventoried from the provider but never saw in the source cluster is revoked
   here like any other; it is the one most likely to be missed.
4. Clean up source-only remote secret-store documents and any surviving
   source-only local credential copies, using the `remoteKey` and original and
   independently retained Secret references recorded in the inventory.

    **Check ownership of each recorded `remoteKey` first, and delete only the
    source-only ones.** Step 7 of the transfer procedure permits the target to
    keep the source output path. Where it did, that path is now the *target's*
    live document with the target's writer behind it, and deleting it destroys a
    working credential delivery. Compare each recorded key against the target's
    own `PushSecret` `remoteKey` set: delete a key only when it appears in the
    source inventory and has no remaining live writer of any kind, matching on
    the store identity and the key together rather than on the key alone. The
    target's `PushSecret` set is the usual second owner but it is not the only
    possible one: a pair still claimed by any writer stays.

    Each recorded local Secret needs its **own, separate** check: the
    `remoteKey` comparison says nothing about it. The original MR-owned Secret
    may already be absent through garbage collection; record that outcome and
    do not recreate it for cleanup. For a Secret that still exists, compare its
    current UID and ownership with the inventory so a same-named replacement
    is not mistaken for the stale source copy. Check remaining owners and
    consumers, including `PushSecret` selectors and workload mounts, before
    deleting any source-only survivor. Do not delete a live replacement or a
    copy still required by a consumer; stop and resolve that consumer's handoff.
    Merely mounting or selecting the original Secret never prevented its
    garbage collection: that protection had to be proved before MR removal.

    This deletion authenticates with the configured `SecretStore`'s own workload
    identity for the selected backend, never with the Grafana token just
    revoked, so confirm that identity can delete the recorded key before
    starting step 3. A revoked token left in a source-only document is an
    operational trap: it will be found, tried, and its failure misread as a
    target-cluster fault.
5. Then, for **each** retained `StackServiceAccount` individually, and only
   once point 5 of the replacement proof holds for that specific service
   account:
   1. remove any writer delivering its token, and confirm it is gone. The same
      retention precondition applies: it must carry `spec.deletionPolicy: None`,
      or removing it takes the remote document with it. Where the target adopted
      that same remote path, the document is the target's and must survive until
      the source-only ownership comparison in point 4 below has cleared it;
   2. remove every inventoried `StackServiceAccountRotatingToken` for it, then
      the `StackServiceAccount` itself, from the source cluster under
      non-deleting policies only after independently surviving required copies
      and consumer handoff are proved, and wait for the finalizers to clear.
      Already-removed owners are checked for absence, not recreated. Their
      MR-owned Secrets are normally garbage collected. Nothing is revoked yet;
   3. revoke at the provider: every one of its tokens first, one at a time, then
      the service account once none remain;
   4. clean up each token's source-only remote document and any surviving
      source-only local copies using their own recorded references and the
      same UID, ownership and consumer checks as step 4 above. Record an
      already-GCed original Secret as absent rather than recreating it.
      A service-account token path the target adopted is the target's document
      now.

   Do not batch these across service accounts and do not carry the access
   policy's replacement evidence across to any of them. Each one is a separate
   provider identity with its own replacement to prove.

**Revoking too early** takes production down with no rollback. A provider
identity is assigned, not chosen, so a revoked policy or token cannot be
restored, and its replacement necessarily has a different ID. Any consumer still
holding the old value fails closed and stays failed until it is repointed by
hand. This is why the replacement evidence above is a precondition and not a
checklist to fill in afterwards.

**Never revoking** is the more common outcome and the worse one. The credential
outlives the cluster that vended it, the GitOps repository that described it and
the reviewers who approved its scopes. Because the source Kubernetes objects are
gone, it appears in no cluster inventory at all: only the Grafana Cloud
organization still knows it exists. A handoff that stops at step 8 leaves
retained credential-bearing state behind. A bounded token eventually expires,
but that is not evidence of deliberate revocation or complete copy cleanup;
external policies and service accounts can remain until explicitly retired.

**Operator prerequisites.** This repository makes no live Grafana Cloud, cluster
or source-environment contact, so none of the following is exercised or proven
here, and each is the operator's to carry out and verify:

- confirming provider-side revocation actually took effect, rather than
  inferring it from the Kubernetes object being gone;
- confirming through the Grafana Cloud organization's own access-policy
  inventory that no retained policy or token from a previous owner remains;
- establishing that no out-of-band copy of a token was taken before revocation,
  which no cluster can determine;
- the rehearsal itself. Rehearse this procedure against a disposable stack
  before running it against one carrying traffic.

## Why `GrafanaStackInventory` is not the handoff mechanism

`GrafanaStackInventory` is explicitly ruled out for this operation.
Its required `spec.stackRef.name` points to a local
`GrafanaCloudStackRequest`, and its provider sets observe objects inside that
stack: folders, dashboards, teams, users, library panels, probes, collectors,
and organization users. It neither observes the Cloud Stack resource nor
supplies its provider-assigned stack ID. Use it for in-stack drift inventory,
not cross-cluster identity or claim-side adoption.

## General existing-resource adoption

Do not point this platform at existing stacks casually. Adoption is a change of controller ownership, not just a manifest deployment.

A safe adoption rehearsal should:

1. render and apply the `GrafanaStackInventory` example for the existing stack, then review its `status.declared`, `status.observedAndManaged`, and `status.observedButUnmanaged` output;
2. back up the existing configuration through the supported Grafana APIs or its current IaC state;
3. render the request and inspect every desired managed resource before applying;
4. begin with create-only or observe-only modes where available;
5. verify that the Stack external name resolves to the intended existing identity;
6. confirm no unrelated service account, token, SSO provider, plugin, role, or dashboard would be claimed;
7. hand over one resource family at a time;
8. retain a tested rollback that removes Kubernetes ownership without deleting external resources; before any MR removal, prove independently surviving required credential copies and consumer handoff using the [Secret-retention proof](secrets.md#connection-secret-lifetime-and-removal-approval).

The inert `examples/catalog/stack-inventory` catalog is the migration entry point. Copy and adapt it
into the deliberate live-request path only after the referenced stack and its per-stack
`ProviderConfig` are healthy. It composes only the provider's observe-only data sources, so it cannot
create, update, or delete Grafana objects. Use its observed lists to identify out-of-band objects
before adding declarations or moving a resource family into an owning Composition.

The provider imports external objects through the crossplane.io/external-name annotation. This reference emits an identity only when it can derive the provider's import key without consulting a live environment:

| Resource | Deterministic external name |
| --- | --- |
| Stack | request slug |
| Baseline Folder | declared Folder UID |
| Baseline Dashboard | UID embedded in the declared dashboard JSON |
| Custom Role | declared role UID |
| Whole-set RoleAssignment | declared role UID |
| RoleAssignmentItem | declared role UID, literal actor type, and the observed bare Team ID: roleUID:team:teamID |
| FolderPermission or DashboardPermission with a direct UID target | declared target UID |

Do not infer the remaining import keys from Kubernetes names, display names, list order, or another resource's UID. Inventory them from the existing managed resource annotation and provider status or from the supported Grafana inventory API. The pinned provider uses keys such as stackSlug:serviceAccountID for StackServiceAccount, region:policyID for AccessPolicy, orgID:teamID for Team, region:tokenID for AccessPolicyRotatingToken, and orgID for OrganizationPreferences. A rotating service-account token and any resource without a documented importer must be recorded verbatim and rehearsed against the pinned provider; do not manufacture an ID. Whole-set content permissions that target another managed resource by reference also require the resolved target UID to be inventoried.

For a non-destructive orphan-and-adopt transition, "non-destructive" refers to
external objects, not MR-owned local Secrets. Before authorizing any MR removal
in the transition or rollback, prove independently surviving required credential
copies and consumer handoff using the
[Secret-retention proof](secrets.md#connection-secret-lifetime-and-removal-approval).
Do not assume an external orphan retains its connection Secret.

1. pause automated promotion and confirm Delete is absent from every external managed resource involved;
2. export a mapping of logical composed-resource name, kind, external-name annotation, relevant non-secret status IDs, and external object URL or UID;
3. render the replacement Composition and compare that mapping before applying it;
4. let this function supply deterministic identities, and add provider-assigned identities through a reviewed adoption field or dedicated migration Composition;
5. move one resource family at a time, requiring the original identity plus Ready and Synced before continuing;
6. stop on any Create attempt for an inventoried object, identity change, duplicate external object, or deletion event;
7. keep provider-assigned adoption inputs durable until the standard Composition can preserve the same identity, then remove migration machinery only after another steady-state check;
8. resume automated promotion after the complete inventory matches and rollback has been tested.

Extend the request API or use a dedicated migration Composition for provider-assigned inputs. Do not patch generated managed resources by hand: the Composition will overwrite the patch and can turn an adoption into an attempted create.
