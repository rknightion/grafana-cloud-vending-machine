---
title: Secrets
description: How External Secrets Operator wires per-organization credentials in and rotating per-stack tokens out
kind: explanation
reader: operator
---

# Secrets

No Grafana credential belongs in Git, a request object, Composition input, status, or function
log.

## Organization credentials

For every registered organization, create a Grafana Cloud access policy token with only the
organization-level capabilities needed to manage stacks and their Cloud resources. Store each in
the external secret manager as JSON. Do not reuse one organization credential as a fallback for
another.

The credential owner in your environment supplies and rotates these credentials. This repository does
not set their lifetime or automate their rotation.

```json
{
  "cloud_access_policy_token": "REPLACE_SECURELY"
}
```

The example expects one document per registry entry at
`/platform/grafana-cloud/organizations/<organization>/credentials`. Use a separate credential path
and Kubernetes Secret for each organization. Do not put the real token directly in a shell command,
terminal history, CI variable dump, or Kubernetes manifest. Use your secret-management workflow, or
the AWS CLI file input from a permission-restricted temporary file.

`deploy/aws/secret-store-and-credentials.yaml` wires this in three pieces:

1. A `SecretStore` (`grafana-vending-secrets`) pointing at AWS Secrets Manager.
2. An `ExternalSecret` per organization and request namespace that reads that organization's token
   and templates it into the JSON shape the provider expects, refreshed hourly.
3. A namespaced `ProviderConfig` per organization and request namespace that references the local
   generated Kubernetes Secret and is used only for that organization's Cloud operations. Copies
   retain the registry's ProviderConfig name because v2 managed resources resolve it locally.

Repeat the example's `SecretStore` too when it is namespaced. Namespace RBAC should prevent request
authors from reading the generated Secret directly. See
[approved request credentials](configuration.md#approved-request-credentials) for the restrictions on
Secret references that a request supplies.

## Rotating administrator token

For every stack, the Composition creates:

1. A `StackServiceAccount` with the Admin role.
2. A `StackServiceAccountRotatingToken`, created after Grafana reports the service-account ID —
   this is why a brand-new request needs at least two reconciliation passes before its
   credentials exist.
3. A Kubernetes connection Secret written by the rotating-token resource.
4. A `PushSecret` that exports a structured administrator document.
5. An `ExternalSecret` that reads the exported token and URL back into the stack namespace.
6. A stack-local `ProviderConfig` used for Grafana resources inside that stack.

The platform maximum lifetime caps the standard 30-day lifetime. The seven-day early rotation window is shortened when needed. Missing or invalid policy fails closed; provider-observed expiry appears in `status.tokenExpiries`. The `PushSecret` refresh
interval is one hour, so a newly rotated token is copied to the external store well inside the
overlap window.

Rotation happens in place. Once the early rotation window opens, the provider mints the successor
token on the same managed resource, moves its external name to the new token and republishes the
connection Secret. The predecessor is not revoked; it stays valid until its own expiry, which is the
overlap window above. This relies on the carried provider controller described in
[Installation](installation.md): the upstream controller refuses the rotation with
`CannotUpdateExternalResource`, and the token then expires unreplaced.

The exported document has this shape:

```json
{
  "stack_name": "Example stack",
  "stack_slug": "example",
  "stack_url": "https://example.grafana.net",
  "stack_region": "prod-us-central-0",
  "organization": "example-primary",
  "usage": "development",
  "change_reference": "CHANGE-EXAMPLE",
  "configuration_item_reference": "CONFIG-EXAMPLE",
  "stack_service_account_token": "GENERATED",
  "telemetry_access_policy_secret_path": "{outputSecretPrefix}/{organization}/{usage}/{slug}/telemetry-publisher"
}
```

The generated token comes from the connection Secret at reconciliation time; it is never
embedded in rendered YAML.

The administrator, telemetry and Fleet Management documents all sit under the identity path
`{outputSecretPrefix}/{organization}/{usage}/{slug}`. `spec.organization` and `spec.usage` are
immutable and must resolve in the platform-owned organization registry, so a request cannot silently
move future documents to a new organization or usage path while orphaning documents at the old path.

## Rotating telemetry token

When `spec.telemetryAccess.enabled` is `true` (the default), the Composition creates a
stack-realm `AccessPolicy` with only:

- `stacks:read`
- `metrics:write`
- `logs:write`
- `traces:write`

An `AccessPolicyRotatingToken` uses the same 30-day lifetime and seven-day early rotation window.
A separate `PushSecret` publishes the token and policy metadata under
`{outputSecretPrefix}/{organization}/{usage}/{slug}/telemetry-publisher`. The immutable,
platform-owned organization and usage segments keep this external identity stable. Workloads should
use this token for telemetry and never receive the administrator token.

Every stack also gets a Fleet Management credential with its own access policy (`fleet-management:read`
and `fleet-management:write`) and rotating token. It is published under
`{outputSecretPrefix}/{organization}/{usage}/{slug}/fleet-management`.

Static `StackServiceAccountToken`, `AccessPolicyToken`, and `ServiceAccountToken` resources
remain available in the upstream provider but are deliberately not used here — their rotating
counterparts avoid creating a permanent credential lifecycle outside the control plane.

## Connection Secret lifetime and removal approval

External-object retention is not in-cluster Secret retention. Provider v2.15.0 pins
[crossplane-runtime v2.4.0](https://github.com/grafana/crossplane-provider-grafana/blob/v2.15.0/go.mod#L8).
That runtime creates each namespaced connection Secret with a controller owner reference to its
managed resource (MR), including the MR's UID
([Secret construction](https://github.com/crossplane/crossplane-runtime/blob/v2.4.0/pkg/resource/resource.go#L94-L105)).
The [local Secret publisher](https://github.com/crossplane/crossplane-runtime/blob/v2.4.0/pkg/reconciler/managed/api.go#L158-L194)
explicitly relies on Kubernetes garbage collection when the MR is deleted. The
[no-Delete removal path](https://github.com/crossplane/crossplane-runtime/blob/v2.4.0/pkg/reconciler/managed/reconciler.go#L1029-L1057)
unpublishes connection details and clears the MR finalizer without deleting the external object;
it does not detach the Secret's owner reference. Neither `Retain`, legacy `deletionPolicy: Orphan`,
nor [management policies without Delete](https://github.com/crossplane/crossplane-runtime/blob/v2.4.0/pkg/reconciler/managed/policies.go#L225-L268)
keeps an MR-owned connection Secret after MR removal. Normal Kubernetes garbage collection removes
that Secret in both retained and controlled-Delete lifecycles. A new MR with the same name has a
new UID; it is not evidence that the old Secret or credential value survived.

A `PushSecret` with `deletionPolicy: None` retains its **external secret-store document**, not
its selected Kubernetes Secret. These are different objects and lifetimes. Likewise, the rendered
`ExternalSecret` targets use `creationPolicy: Owner`: `deletionPolicy: Retain` is not a promise
that their Kubernetes Secrets survive removal of the owning `ExternalSecret`.

Before authorizing **any** MR removal (request pruning, optional-child withdrawal, migration or
Stage 3 of controlled Delete), the operator must:

1. Inventory each connection Secret's namespace, name and live `ownerReferences`, including owner
   UID, its credential consumers, and the external documents and writers that depend on it. Record
   references and non-secret evidence only; do not copy credential values into Git or review logs.
2. Decide which credentials must remain available, for how long, and which copies should be
   destroyed. For every required credential, prove a current, readable copy exists outside the
   removing owner's garbage-collection chain: either a verified external document with an
   independently managed reader, or an independently owned Secret created through the approved
   secret-management workflow. Merely specifying `Retain`, seeing a Secret before removal, or
   seeing a previous `PushSecret` sync is not this proof. Verify current credential equivalence
   securely and record the check result without exposing values.
3. Verify each continuing consumer actually uses that surviving copy and can authenticate with it;
   check its expiry and replacement/rotation plan. MR removal also stops that MR's rotation.
   Rehearse the proposed removal/retention mechanism in an isolated environment and prove the
   required Secret remains readable after the old owner and finalizers are gone. Do not assume
   stripping an owner reference alone is durable while its controller is still publishing.
4. Withhold removal approval if any required Secret's survival or consumer handoff is unproven.
   For controlled Delete, record intentional destruction separately; `status.deletionReady=true`
   proves the renderer's deletion prerequisites, **not** Secret retention or consumer handoff.

For a deliberately destroyed credential, verify the in-cluster Secret outcome as well as the
external object/document outcome. Retained bytes do not imply an unexpired or unrevoked credential,
and retained external credentials do not imply recoverable in-cluster bytes.

## SSO and incident profile secrets

OAuth client secrets and SAML key material are always `LocalSecretKeySelector` or Secret
references, never literal fields copied into a managed resource.

`deploy/aws/optional-profile-secrets.yaml` provides the `ExternalSecret` shape for OAuth client
secrets and the incident relay authorization value, each read from its own remote path under
`/platform/grafana-cloud/profiles/<profile-name>`. These are intentionally excluded from
`deploy/aws/kustomization.yaml` — apply this file only after the corresponding remote secrets and
profile definitions exist, since an `ExternalSecret` referencing a missing remote value fails to
sync. See [SSO](sso.md) for how a request selects a profile.

## AWS permissions

[`deploy/aws/iam-policy.json`](https://github.com/rknightion/grafana-cloud-vending-machine/blob/main/deploy/aws/iam-policy.json)
is the minimum policy shape for the example paths. It allows reads under `/platform/grafana-cloud/`,
writes to output documents under `/platform/grafana-cloud/stacks/`, and deletion of those documents
only when they carry the managed tag.

Attach it to the `external-secrets` ServiceAccount through the workload-identity mechanism for
your cluster:

- **EKS Pod Identity** — create a Pod Identity association for namespace `external-secrets` and
  ServiceAccount `external-secrets`.
- **IRSA** — annotate that ServiceAccount with its role and use the standard EKS OIDC trust
  relationship.
- **Other Kubernetes platforms** — use the cloud identity integration recommended for that
  platform.

Do not put long-lived AWS keys in the `SecretStore`. The controller should obtain short-lived
credentials from workload identity. Restrict `CreateSecret`, `PutSecretValue`, and `TagResource` to
the output prefix; allow `DeleteSecret` only for output documents carrying the function's stable
`grafana-cloud-vending-machine: managed` tag; restrict read access to the input and output paths
actually required.

The example uses AWS Secrets Manager, not Systems Manager Parameter Store. The composition
function itself only emits `SecretStore` references, so another ESO provider can be substituted
if it supports `ExternalSecret` and `PushSecret` with the required structured-value behaviour.

Git Sync claims read from a separate store. A `GrafanaProvisioningConnection` author chooses the
remote key, so the store's identity decides what the claim can read. Apply
`deploy/aws/git-sync-secret-store.yaml` in each request namespace that uses Git Sync:

1. Create one role for the namespace with `deploy/aws/git-sync-iam-policy.json`, changing the
   namespace segment of the path. Do not grant it any `/platform/grafana-cloud/` path.
2. Let the External Secrets controller identity assume that role, and set the role on the store. A
   store without a role uses the controller's own identity and gives no separation.
3. Keep Git Sync credentials for that namespace under
   `/platform/grafana-git-sync/<namespace>/`.

`PushSecret` uses retain behaviour by default. Removing an unarmed request therefore does not
delete its external credential documents, but its MR-owned connection Secrets are garbage
collected. Complete the [Secret-retention proof](#connection-secret-lifetime-and-removal-approval)
before approving any MR removal. To delete the documents too, follow the
[decommission runbook](governance.md#decommission-runbook) and see
[Architecture → decommission and access-claim ordering](architecture.md#decommission-and-access-claim-ordering).

## Extra composition RBAC

`platform/rbac/composition-rbac.yaml` grants the Crossplane composition RBAC manager an
aggregated `ClusterRole` (`crossplane-compose-grafana-vending-secrets`) with full verbs on
`pushsecrets` and `externalsecrets` (and their `/status` subresources). Crossplane needs this
because the composition function emits `PushSecret` and `ExternalSecret` objects as part of a
stack's composed resources, which is outside Crossplane's default RBAC surface.

## Next steps

- [SSO](sso.md) — how a request selects a platform-owned identity profile.
- [Security](security.md) — supply-chain verification and the Retain-by-default lifecycle.
- [Installation](installation.md) — where the `SecretStore` and per-organization `ProviderConfig` are
  applied during bootstrap.

Product bootstrap and token-use network policy are described in [Governance](governance.md).

## New Cloud product clients

PDC networks/tokens and Frontend Observability apps use the organization Cloud ProviderConfig, because a stack service-account token cannot authenticate those Cloud clients. Keep the organization CAP permissions limited to the selected products; the pinned PDC resource documentation requires `accesspolicies:read`, `accesspolicies:write` and `accesspolicies:delete`, and Frontend Observability requires `frontend-observability:read`, `frontend-observability:write`, `frontend-observability:delete` and `stacks:read`. No live authorization has been tested by this reference.

Cloud-provider integrations and metrics endpoint scrape jobs require `integration-management:read`, `integration-management:write` and `stacks:read`. The deployment ExternalSecret exposes its organization CAP under `cloud_provider_access_token` and `connections_api_access_token` as well as `cloud_access_policy_token`. The integration composite creates a dedicated namespaced ProviderConfig using the observed organization credential reference and the stack-details Secret. It supplies `cloudProviderUrl` explicitly from the identity-bound managed Stack observation; that endpoint is absent from the pinned provider's connection Secret. The Connections client uses its provider default endpoint. Its CloudIntegration children use the ordinary stack ProviderConfig. Credential values remain in Secrets; the function passes references only.

OnCall uses the stack service-account token through the pinned provider's documented auth fallback. The stack-details Secret supplies the OnCall URL. API admission and fixture observations do not prove the remote permission set or notification delivery.
