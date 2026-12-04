# Loop: grafana-cloud-vending-machine
tier: guarded
gate: just check
ci-required: ci-success
ci-budget: 16m
tracker: github
landing: pr
release-on-push: yes
deploy-on-push: no
grafana-stack: none

Issues are public: no hostname, address, email, numeric Grafana id or private repository name in any
issue, pull request or doc. The tracker working model is `~/repos/agent-docs/docs/github-tracker.md`
(maintainers only). Run `just` with stdin from `/dev/null`.

## Queue

- The queue is open issues labelled `ready` (`gh issue list --state open --label ready`).
- A charter selects among ready issues by kind, area, repo-local labels and priority (`p1` to `p3`).
  Never queue a `needs-owner` or
  `needs-triage` issue, or the Dependency Dashboard.
- Only the root writes issues and labels, using `gh`. A lane returns the status and
  the AC ticks it wants.
- A queue row names the issue as `#N`. A legacy board id (`GCV-0075`) resolves with `just issue <ID>`;
  `.github/tracker/id-map.json` is the map.

## Credentials
- The repo carries no source-environment identity, no credentials and no live requests by design;
  examples are inert. `enabled/` is the only Argo-watched live-request directory and starts empty.
- Release token minting uses a short-lived, repository-scoped broker token through OpenBao. If minting
  fails, treat it as a broker problem, not a validation result, and never add a long-lived credential.
- Lanes are network-read-only at most: no live Grafana Cloud contact, no live cluster contact, no
  estate action. A lane may read pinned upstream provider or module source at an exact revision.

## Traps
- `just check` runs `scripts/validate.sh`, byte for byte what the hosted validation workflow runs.
  `just public-release-scan` is its first stage. It scans the tree and every reachable revision, so a
  banned literal that reaches a commit is a permanent failure; published history is never rewritten.
- Absolute macOS home-directory paths fail the scan case-sensitively, in this file too. Derive paths
  from `git rev-parse --show-toplevel` or use relative ones.
- Cluster tooling is always scoped: `KUBECONFIG=/dev/null` or the envtest kubeconfig, with
  `KUBEBUILDER_ASSETS` taken from `just envtest`'s printed export. An unset value is an environment
  gap, not a default. `just envtest` verifies pinned assets; never transcribe its checksum by hand.
  `XDG_CACHE_HOME` must resolve outside the repository tree. A client-side `--dry-run` is not
  evidence of zero network contact (`--validate=true` does schema discovery).
- `just envtest-process-check` and `just envtest-process-reap` find and reap leaked envtest processes.
- A worktree isolates files only: not the Go caches, the envtest assets, the process table or Git refs.
- The provider controller is a carried build: `platform/provider/provider-grafana.yaml` overrides the
  package-runtime image. A provider pin bump (Renovate included) is red until the carry is rebuilt from
  the new tag, with image digest, verifier digest and tag-scoped identity moving together. Never merge
  a pin bump without that rebuild (`docs/installation.md`).
- A new ProviderRevision or FunctionRevision gets a 10-minute grace to report `RuntimeHealthy=True`;
  still False after it, or any True to False flip, is terminal-unhealthy. An image pull error, an Argo
  `Failed` or `Degraded` operation or an XRD not `Established` is an immediate stop. A
  content-identical platform pin does not rerun verifier hooks; fresh hook proof needs one explicitly
  granted one-shot sync.
- Release-please merges at most one release pull request, only as a loop's last publishing act and only
  when the charter grants it. Otherwise leave it for the owner. No comment, label, review, rebase request
  or Renovate-PR merge is authorised outside that merge.
- Live behavioural proof is out of scope for good: report it as "not exercised, and not exercisable
  here", never "unproven". A fixture you wrote cannot testify about provider behaviour; pinned
  upstream source at an exact revision is the strongest evidence. Read every frozen GVK out of the
  pinned artefact before coding against it.
- Completion claims carry the completing SHA and the hosted validation run id.

## Mutexes
- The host's envtest process table and pinned assets path are shared: a lane needing isolation uses a
  lane-private copy.
- Publication (a pull request's auto-merge, the release merge, tags, releases) is root-only. Nothing pushes to main.
- Function package publishing is serialised and single-owner: land the change, let the publish
  workflow sign a multi-platform index, verify against the main publish workflow identity, then pin
  the digest in `platform/function/install.yaml` (twice: the Cosign Job args and the `Function`
  reference) in a follow-up commit. A behaviour change is not delivered until the pin moves.
- One feature area is one file in `platform/function/` (with its own `_test.go`) and one API is one
  file in `platform/apis/`. Wiring-pass owned: the `renderStack` call list in `fn.go`,
  `platform/kustomization.yaml`, the `ManagedResourceActivationPolicy` kind list,
  `platform/rbac/composition-rbac.yaml`, `docs.toml` navigation and `scripts/validate.sh`. The
  provider pin digest appears twice in its manifest and once in the managed-kind map: move together.

## Lane brief

Registries are wiring-pass owned, so a lane writes its source and YAML and leaves heavy/full and
Docker gates (`just check` / `scripts/validate.sh`, `just test` `-race` with envtest, and container
builds) to hosted CI's `ci-success` on the pull request. Before pushing, run changed-file formatting
only (`gofmt -s -w <files>`, plus `just --fmt` if `justfile` changed), with no tests, no compiles, no
`go vet` or typecheck, no full-repo lint, and no local-load or concurrency caps.
Arm auto-merge once the head is clear and move on; wait for CI only when the next step needs the
result (a red proof, an open stacked base, a repair log, a deploy proof). Red proof: push the red
commit as a scratch draft PR on `<lane branch>-red-never-merge` titled `[never merge]`, open the
real PR ready with `--no-auto`, arm it once the red run fails for the right reason, then close the
scratch PR and delete its branch; a local test run is not a red proof. Before each landing read
`main`'s latest `ci-success` state once, without waiting, and land only a fix while it is red; never
wait for `main`'s merge run. Re-sync per run.md, plus when a merged PR changed a wiring-pass file
under Mutexes or the provider pin digest. At stop, check `ci-required` once on final `main`. A lane needing another
lane's file returns the exact edit; a lane that finds `main` red stops.
