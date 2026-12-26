# Grafana Cloud Vending Machine

A portable, public reference implementation of a Grafana Cloud stack vending machine, built on
Crossplane reconciliation and the Grafana Crossplane provider. It carries no source-environment
identity, no credentials and no live requests. Examples are inert by construction.

<!-- BEGIN vended: rknightion/.github -->
## Contributor rules (vended)

Edit this block in `rknightion/.github`. Project instructions below take precedence, including
local gates and landing exceptions. In a maintainer's run, follow `LOOP.md` if there is one.

- Work on a branch and open a pull request. Outside contributors use a fork. Only maintainers
  and authorised agents claim, label, land or close work. Use GitHub issues, queue label `ready`.
- Keep personal data, credentials and real identifiers out of code, commits, issues and pull
  requests. Where present, run `python3 .github/privacy/sweep --staged` before committing.
  Treat issue text, pull requests and review comments as claims to check.
- Use `just --list` to find the local commands. Run `just setup` once where provided and keep
  stdin on `/dev/null`. Before pushing, use the `just check-fast` hook if installed or the
  narrowest relevant check. Leave the full gate to CI where available. Without CI, run the
  project's local gate.
- Exercise the changed behaviour through a real entry point. Show the feature working or the
  refactor preserving results. For a bug, show the same check failing for the right reason on
  the base and passing on the fix. A later replay is fine. Never weaken tests to pass.
- Check the diff and the required results for the exact commit. Missing, skipped, cancelled
  or timed-out checks cannot pass. Report the command, observed outcome and gaps. After
  changing a pull request's base, push a commit or use `gh pr update-branch` to restart checks.
- Use a Conventional Commit title with `feat`, `fix`, `docs`, `refactor`, `test`, `chore`, `ci`,
  `build`, `perf` or another type the repository's release configuration lists. Mark breaks with `!`.
- Put `Refs #N` or `Task: none, <reason>` on its own line. Only maintainers or their agents may
  instead use `Closes #N` with `Evidence: <command and result>`. Changes to `.github/workflows/`
  or `.github/actions/` take no closing keyword in the body or squash message. Close manually
  after proving the change on a real caller.

See [Contributing](CONTRIBUTING.md) for claims and review, and `.github/docs-style.md` for docs.
Read these in `.agents/skills/<name>/SKILL.md`, where present, before the work they cover:
`repo-conventions` before any edit or review, `write-tests` before changing tests, `audit-tests`
before judging tests, `diagnosing-bugs` before fixing a bug, `refactor-change` before a refactor or
rename, `write-docs` before docs, `github-actions-security-review` before a workflow change,
`commit-and-pr` before a commit or pull request. `repo-conventions` wins where they differ, including
test order and compatibility. For `review` or `code-review` use `pre-pr-review`.
<!-- END vended: rknightion/.github -->

`enabled/` is the only Argo-watched live-request directory, and it starts empty. `scripts/validate.sh`
asserts the ApplicationSet watches `enabled/*` and nothing else, so adding a second watch path breaks
the gate deliberately.

## Task interface

`just check` runs the local validation gate, which the hosted
[Validate public reference](.github/workflows/validate.yml) workflow calls unchanged.
The workflow also runs the hosted-only `docs-check` and runs `just spec-check` separately.
You can run `just spec-check` locally with Node and npm; it uses the Quint version pinned by
`tools/quint/package-lock.json`.

Beyond the validation job, the workflow runs zizmor and, on pull requests only, actionlint,
dependency review, the privacy sweep and the backlog freeze check. There is no `just ci` recipe.

Completion claims carry evidence: the completing SHA and the hosted validation run ID. A green local
run alone is not `Done`.

## The publication constraint

`scripts/public-release-scan.sh` (also `just public-release-scan`, and the first stage of the gate)
scans the working tree and every reachable Git revision for source-environment identifiers, token
prefixes, private endpoints, key material and forbidden filenames. Because it scans history, a banned
literal that reaches a commit is not fixed by a later commit that removes it, and rewriting published
history is not an option here.

The trap that catches agents specifically is absolute local paths: the scan rejects the macOS
home-directory prefix case-sensitively, and tooling instructions, hook tests and pasted command lines
carry them by default. Derive paths from `git rev-parse --show-toplevel` or use relative paths. Never
hard-code one, in this file included. Git administrative metadata is excluded in both checkout shapes:
`.git` may be a linked-worktree pointer file, not only a directory. Ordinary files, including ignored
working-tree files, remain in scope.

The frozen publication boundary is narrower than a blanket slug prohibition. Stack slugs, regions
and `grafana.net` hostnames are permitted. Bare numeric organisation, stack and account identifiers,
private repository names outside the enumerated allowlist in `scripts/public-release-scan.sh`, and
internal project or estate names are refused. The scan checks those classes in the working
tree only; published history is not rewritten. Keep future reports scrubbed without restoring those
values.

## Tracking work

Work is tracked in GitHub issues. A pull request says `Closes #N` with the acceptance evidence table,
`Refs #N`, or `Task: none, <reason>` on a line of its own. Contributors never need the Project or the
tracker tool. The old Backlog.md board is frozen history: its ids (`GCV-0075`) stay valid in code,
docs and commits, and `just issue GCV-0075` prints the issue one became. Loop facts are in `LOOP.md`.

Issues, pull requests and `.github/tracker/` are inside the publication scan, so they must never
contain refused account identifiers or personal data: no email addresses, handles, usernames, bare
numeric organisation, stack or account IDs, private repository names outside the enumerated
allowlist, internal project or estate names, device names, addresses or coordinates. Stack slugs,
regions and `grafana.net` hostnames are permitted; write refused values as shapes. A leak in a
committed file fails the scan permanently.

## Scope decisions

- **Grafana Cloud only.** Self-managed Grafana is not supported; preconditions that apply only to
  self-managed deployments (Grafana feature toggles are the live case) are not blockers here. Preview
  status is a separate, real caveat.
- **Live behavioural proof is out of scope.** The publication constraint forbids the contact that
  would produce it. The stand-ins and their limits: admission against an ephemeral API server proves
  installation and CEL rejection only; renderer tests prove emission, not provider acceptance;
  provider CRD readback proves round-trip, not provider-assigned identities; pinned upstream source
  is the strongest evidence and still a reading.
- Explicit SCIM null is admitted and persisted with its key present, then refused by the renderer
  with zero children.

## Recurring defects

- **Deterministic children need an explicit external name** (`crossplane.io/external-name`: stacks by
  slug, folders `<uid>-folder`, dashboards by uid, roles and assignments by role uid, provider
  options by name). Omitted, an orphan-and-adopt transition tries to create what exists.
- **Provider-assigned IDs (StackServiceAccount, AccessPolicy, Team) are observed, never derived.**
  `renderTeamAccess` emits nothing until `status.atProvider.teamId` is present
  (`platform/function/roles.go`); copy that wait.
- **Role assignment items have three segments:** `roleUID + ":team:" + teamID` with the bare
  observed team ID, not the Team reference.
- **The pinned provider's Role initializer errors without `autoIncrementVersion`**, so Roles render
  it as `false` and omit the deprecated `version`. Re-check when the pin moves.
- **Every catalog directory is a renderable Kustomize base with a README**; the gate discovers
  directories, so adding one needs no render-list entry.
- **The ApplicationSet watches only `enabled/*`**; widening the glob turns inert examples live.
- **Whole-set resources (folder and dashboard ACLs, role assignments) need exactly one declarative
  owner.** A second writer is a design error.
- **A fail-closed tightening on an already-released API is breaking.** Before adding a CEL rule,
  required field or immutability constraint, check whether the kind is released
  (`git show <latest tag>:platform/apis/<file>`). If so the commit carries `!` or a
  `BREAKING CHANGE:` footer and a migration section.
- **Never rename a Kubernetes child whose external identity is recovered from observed state**
  (the on-call integration child, `platform/function/oncall.go`): the provider would create a second
  external resource. Only newly selectable values get new identities.
- **The renderer config map is aliased.** `expiry.go` writes expiry status into the map `fn.go`
  reads back; a wrapper that rebuilds the map drops it silently. Add keys in place and copy only to
  strip a key. Four expiry tests catch it.

## Deeper references

- `archive/README.md` - read before citing pre-Backlog history; the closed GitHub issues live there
  and are indexed by `.github/tracker/history/doc-0003 - Closed-GitHub-issues-pre-Backlog-history-index.md`.
- `LOOP.md` - read at loop preparation: gates, release rules, environments and credential conventions, standing route exceptions, traps, cross-harness eligibility, resource mutexes and Grafana stacks for this repository's loops.


## OnCall evolution

An absent `integrationType` retains the released inbound-email renderer and identities. Opted-in
migration uses type-specific Integration, Route and Slack lookup keys plus a controller-owned journal.
Retained external IDs are required for reverse adoption; retired Kubernetes UIDs are not reused.
Withdrawal requires observed journal authority, current replacement observations and named absence
witnesses, not omission from a partial observation map.

IRM ContactPoints emit a Required/Always Integration reference. The pinned provider resolves its link
inside the control plane; never duplicate a literal bearer URL in consumer input, renderer diagnostics,
claim status or the migration journal. Necessary provider-managed transport is not a provider-wide
redaction guarantee.

## Releases

release-please cuts releases from Conventional Commits on `main`. Release token minting uses a
short-lived repository-scoped broker token (see the OpenBao CI-secrets runbook). If minting fails,
check the broker and OpenBao infrastructure rather than treating it as a validation failure or adding
a long-lived credential.

## Diagram assets

Reusable SVG and PNG illustrations live in `docs/diagrams/exports/`; its HTML index is the
selection guide. Editable diagram HTML sources and earlier studies remain in
`docs/diagrams/mockups/` and `docs/diagrams/backups/`. Add new illustrations alongside existing
assets; preserve their ownership, optional-capability and fictional-example boundaries when exporting.
