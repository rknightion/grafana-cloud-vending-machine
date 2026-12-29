set shell := ["bash", "-euo", "pipefail", "-c"]

# renovate: datasource=github-releases depName=kubernetes-sigs/controller-tools extractVersion=^envtest-v(?<version>.*)$
export ENVTEST_KUBERNETES_VERSION := "1.37.0"

# renovate: datasource=github-releases depName=golangci/golangci-lint
GOLANGCI_LINT_VERSION := "2.16.0"

# show the task surface
default:
    @just --list

# verify the local toolchain the repo's recipes assume is present
setup:
    @command -v rg >/dev/null
    @command -v ruby >/dev/null
    @command -v kubectl >/dev/null
    @command -v go >/dev/null
    @command -v golangci-lint >/dev/null
    @actual_lint_version="$(golangci-lint version --short)"; test "$actual_lint_version" = "{{ GOLANGCI_LINT_VERSION }}" || { echo "Expected golangci-lint {{ GOLANGCI_LINT_VERSION }}, found $actual_lint_version" >&2; exit 1; }
    @test -x "${KUBEBUILDER_ASSETS:?Run just envtest, then export the KUBEBUILDER_ASSETS path it prints}/kube-apiserver" && test -x "${KUBEBUILDER_ASSETS}/etcd" || { echo 'KUBEBUILDER_ASSETS has no kube-apiserver and etcd. Run just envtest and export the path it prints.' >&2; exit 1; }
    @actual_version="$("${KUBEBUILDER_ASSETS}/kube-apiserver" --version)"; expected_version="Kubernetes v${ENVTEST_KUBERNETES_VERSION}"; test "$actual_version" = "$expected_version" || { echo "Expected envtest $expected_version, found $actual_version" >&2; exit 1; }
    cd platform/function && go mod download

# Provision the pinned local toolchain and warm the function's build cache.
[script('bash')]
cloud-bootstrap:
    set -euo pipefail
    assets_output="$(just envtest </dev/null)"
    printf '%s\n' "$assets_output"
    assets_export="${assets_output##*$'\n'}"
    assets_prefix='export KUBEBUILDER_ASSETS='
    [[ "$assets_export" == "$assets_prefix"* ]]
    assets_encoded="${assets_export#"$assets_prefix"}"

    cache="${XDG_CACHE_HOME:-$HOME/.cache}/grafana-cloud-vending-machine"
    assets_dir=''
    # Match envtest's quoted output to a real directory without evaluating it.
    for candidate in "$cache"/envtest/*/controller-tools/envtest; do
        if [[ -d "$candidate" && "$(printf '%q' "$candidate")" == "$assets_encoded" ]]; then
            assets_dir="$candidate"
            break
        fi
    done
    test -d "$assets_dir"

    tools="$cache/cursor"
    go_version="$(awk '$1 == "go" { print $2 }' platform/function/go.mod)"
    [[ "$go_version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]
    go_root="$(GOTOOLCHAIN="go$go_version" go env GOROOT)"
    mkdir -p "$tools/bin"
    ln -sfn "$go_root/bin/go" "$tools/bin/go"
    ln -sfn "$go_root/bin/gofmt" "$tools/bin/gofmt"

    settings="$(mktemp "$tools/environment.bash.XXXXXXXX")"
    printf 'export PATH=%q:$PATH\nexport GOTOOLCHAIN=local\nexport KUBECONFIG=/dev/null\nexport KUBEBUILDER_ASSETS=%q\n' \
        "$tools/bin" "$assets_dir" > "$settings"
    mv -f "$settings" "$tools/environment.bash"
    source "$tools/environment.bash"

    just setup </dev/null
    go -C platform/function build -mod=readonly -o /dev/null ./...
    CGO_ENABLED=1 go -C platform/function test -mod=readonly -race -cover -c -o /dev/null ./...

# format Go source and the justfile in place
[group('check')]
fmt:
    cd platform/function && golangci-lint fmt
    just --fmt

# verify formatting without mutating; never modifies files
[group('check')]
[no-exit-message]
fmt-check:
    cd platform/function && golangci-lint fmt --diff
    just --fmt --check

# run golangci-lint, deadcode reachability, go vet, and the go.mod/go.sum tidiness check
[group('check')]
[no-exit-message]
lint:
    cd platform/function && golangci-lint run ./...
    cd platform/function && { out="$(go tool deadcode -test ./...)" && test -z "$out" || { printf '%s\n' "$out" >&2; exit 1; }; }
    cd platform/function && go vet ./...
    cd platform/function && go mod tidy
    cd platform/function && git diff --exit-code -- go.mod go.sum

# race-enabled Go test suite with coverage; optional filter=<pattern> narrows by -run
[group('check')]
[no-exit-message]
test filter="":
    cd platform/function && CGO_ENABLED=1 go test -race -cover {{ if filter != "" { "-run " + quote(filter) } else { "" } }} ./...

# run the Argo CD Lua health fixtures offline
[group('check')]
test-argocd filter="":
    go -C deploy/argocd test -mod=readonly -count=1 {{ if filter != "" { "-run " + quote(filter) } else { "" } }} .

# scan the working tree and reachable Git history for source-environment identifiers
[group('check')]
public-release-scan:
    ./scripts/public-release-scan.sh

# typecheck, simulate invariants, and run scenario tests for the OnCall migration-journal Quint model
[group('check')]
[no-exit-message]
spec-check:
    #!/usr/bin/env bash
    set -euo pipefail
    command -v node >/dev/null 2>&1 || { echo "node is required for spec-check" >&2; exit 1; }
    expected_version="$(node -e 'console.log(require("./tools/quint/package.json").devDependencies["@informalsystems/quint"])')"
    quint_bin="tools/quint/node_modules/.bin/quint"
    if [[ ! -x "$quint_bin" ]] || [[ "$("$quint_bin" --version)" != "$expected_version" ]]; then
      command -v npm >/dev/null 2>&1 || { echo "npm is required to install pinned quint ${expected_version} from tools/quint/package-lock.json" >&2; exit 1; }
      npm ci --prefix tools/quint --ignore-scripts --no-audit --no-fund
    fi
    spec="platform/function/oncallidentity_journal.qnt"
    "$quint_bin" run "$spec" --backend=typescript --main=oncallidentity_journal --invariant=safetyInvariants --max-samples=250 --max-steps=25 --seed=0x20260380 --verbosity=1
    "$quint_bin" test "$spec" --backend=typescript --main=oncallidentity_journal --seed=0x20260380 --verbosity=1

# verify the signed function and compare release inputs with its source on main
[group('check')]
[script('bash')]
check-release-function:
    set -euo pipefail
    manifest=platform/function/install.yaml
    source_sha=$(awk '/^  # Package source: / {print $4}' "$manifest")
    package=$(awk '/^  package: / {print $2}' "$manifest")
    [[ $source_sha =~ ^[0-9a-f]{40}$ && $package =~ ^ghcr\.io/[^[:space:]]+@sha256:[0-9a-f]{64}$ ]]
    git merge-base --is-ancestor "$source_sha" HEAD
    verifier=$(awk '$1 == "-" && $2 ~ /@sha256:/ {print $2}' "$manifest")
    [[ $verifier == "$package" ]] || { echo 'Function and verifier must pin the same package' >&2; exit 1; }
    cosign verify --certificate-oidc-issuer=https://token.actions.githubusercontent.com \
        --certificate-identity=https://github.com/rknightion/grafana-cloud-vending-machine/.github/workflows/publish-function.yml@refs/heads/main \
        --certificate-github-workflow-sha="$source_sha" "$package" >/dev/null

    # Match the publish workflow: test imports can move a module between require blocks.
    modules() {
        git show "$1:platform/function/go.mod" | awk '
            {sub(/\/\/ indirect/, ""); sub(/^[[:space:]]+/, ""); sub(/[[:space:]]+$/, "")}
            NF && $0 != "require (" && $0 != ")"' | sort
    }
    published=$(modules "$source_sha")
    release=$(modules HEAD)
    [[ $published == "$release" ]] || { echo 'Function module versions differ' >&2; exit 1; }
    git diff --exit-code --name-only --no-renames "$source_sha" HEAD -- \
        'platform/function/*.go' ':!platform/function/*_test.go' platform/function/go.sum \
        platform/function/Dockerfile platform/function/.dockerignore platform/function/package/

# run the local validation gate shared with hosted CI
[group('check')]
[no-exit-message]
check:
    ./scripts/validate.sh
    just test-argocd </dev/null

# build the composition function binary for the host platform
[group('build')]
build:
    cd platform/function && go build -trimpath -o bin/function-server .

# build the function's runtime container image locally (no push)
[group('build')]
image tag="function-grafana-vending:dev":
    docker buildx build --platform linux/amd64 --target image -t {{ tag }} platform/function

# download and verify the pinned envtest API-server assets the admission gate needs
[group('dev')]
envtest:
    #!/usr/bin/env bash
    set -euo pipefail
    version="${ENVTEST_KUBERNETES_VERSION}"
    os="$(uname -s | tr '[:upper:]' '[:lower:]')"
    case "$(uname -m)" in
      x86_64 | amd64) arch=amd64 ;;
      arm64 | aarch64) arch=arm64 ;;
      *) echo "No published envtest asset for machine type $(uname -m)" >&2; exit 1 ;;
    esac

    # Outside the repository tree deliberately: the gate walks every YAML document
    # under the working directory and the publication scan walks it for forbidden
    # filenames, so vendored third-party binaries have no business inside it.
    cache_root="${XDG_CACHE_HOME:-${HOME}/.cache}/grafana-cloud-vending-machine/envtest"

    # XDG_CACHE_HOME is caller-controlled, so prove the resolved location really
    # is outside the tree before writing 50 MB of binaries into it. Resolve
    # symlinks on both sides: an inside-the-tree cache is invisible to git and
    # fully visible to the two walks above.
    probe="$cache_root"
    while [[ ! -d "$probe" && "$probe" != "/" ]]; do probe="$(dirname "$probe")"; done
    resolved_cache="$(cd "$probe" && pwd -P)"
    resolved_repo="$(cd "$(git rev-parse --show-toplevel)" && pwd -P)"
    if [[ "$resolved_cache" == "$resolved_repo" || "$resolved_cache" == "$resolved_repo"/* ]]; then
      echo "Refusing to provision envtest assets inside the repository at ${cache_root}." >&2
      echo "Set XDG_CACHE_HOME to a location outside ${resolved_repo}." >&2
      exit 1
    fi
    extract_path="${cache_root}/envtest-v${version}-${os}-${arch}"
    assets_path="${extract_path}/controller-tools/envtest"
    expected_kubernetes_version="Kubernetes v${version}"

    if [[ -x "${assets_path}/kube-apiserver" && -x "${assets_path}/etcd" ]] &&
       [[ "$("${assets_path}/kube-apiserver" --version)" == "$expected_kubernetes_version" ]]; then
      echo "Pinned envtest assets already present."
    else
      release_url="https://github.com/kubernetes-sigs/controller-tools/releases/download/envtest-v${version}"
      archive_name="envtest-v${version}-${os}-${arch}.tar.gz"
      download_dir="$(mktemp -d)"
      trap 'rm -rf "$download_dir"' EXIT
      archive_path="${download_dir}/${archive_name}"

      curl --fail --location --retry 3 --retry-all-errors --output "$archive_path" "${release_url}/${archive_name}"
      curl --fail --location --retry 3 --retry-all-errors --output "${archive_path}.sha512" "${release_url}/${archive_name}.sha512"

      # The published sidecar is a single `<hash>  /<asset>` line. Anything else is
      # a changed release convention, not a checksum to guess at.
      expected_sha512="$(awk -v asset="/${archive_name}" '
        NR == 1 && $1 ~ /^[[:xdigit:]]+$/ && length($1) == 128 && $2 == asset && NF == 2 { print $1; next }
        { exit 1 }
        END { if (NR != 1) exit 1 }
      ' "${archive_path}.sha512")" || { echo "Published checksum sidecar has an unexpected format" >&2; exit 1; }

      # sha512sum is GNU-only; shasum ships with macOS. Never transcribe the hash.
      if command -v sha512sum >/dev/null; then checksum_check=(sha512sum --check -); else checksum_check=(shasum -a 512 --check -); fi
      printf '%s  %s\n' "$expected_sha512" "$archive_name" | (cd "$download_dir" && "${checksum_check[@]}")
      echo "Verified ${archive_name} against ${release_url}/${archive_name}.sha512"

      rm -rf "$extract_path"
      mkdir -p "$extract_path"
      tar --extract --gzip --file "$archive_path" --directory "$extract_path"
    fi

    test -x "${assets_path}/kube-apiserver" || { echo "Extracted archive has no kube-apiserver at ${assets_path}" >&2; exit 1; }
    test -x "${assets_path}/etcd" || { echo "Extracted archive has no etcd at ${assets_path}" >&2; exit 1; }
    kube_apiserver_version="$("${assets_path}/kube-apiserver" --version)"
    test "$kube_apiserver_version" = "$expected_kubernetes_version" || { echo "Expected envtest ${expected_kubernetes_version}, found ${kube_apiserver_version}" >&2; exit 1; }

    echo "kube-apiserver: ${kube_apiserver_version}"
    echo "etcd: $("${assets_path}/etcd" --version | head -n 1)"
    echo
    echo "Export this before running the gate:"
    # %q so a cache path containing a space stays copy-pasteable.
    printf 'export KUBEBUILDER_ASSETS=%q\n' "$assets_path"

# report repository-pinned envtest processes and leaked temporary directories over the ceiling
[group('dev')]
[no-exit-message]
envtest-process-check max_age_seconds="900":
    ENVTEST_PROCESS_MODE=check ENVTEST_PROCESS_MAX_AGE_SECONDS={{ quote(max_age_seconds) }} scripts/envtest-processes.sh

# reap only old, ownerless repository-pinned envtest processes and directories
[group('dev')]
[no-exit-message]
envtest-process-reap max_age_seconds="900":
    ENVTEST_PROCESS_MODE=reap ENVTEST_PROCESS_MAX_AGE_SECONDS={{ quote(max_age_seconds) }} scripts/envtest-processes.sh

# GitHub issues and the rknightion Project; maintainers only (needs the tracker tools and credentials)
[group('tracker')]
[positional-arguments]
tracker *args:
    #!/usr/bin/env bash
    set -euo pipefail
    export TRACKER_REPO=rknightion/grafana-cloud-vending-machine TRACKER_PROJECT_OWNER=rknightion TRACKER_PROJECT=7
    export TRACKER_ISSUE_IDENTITY=app TRACKER_PROJECT_IDENTITY=user
    exec tracker-with-token "$@"

# print the issue a legacy board id (GCV-0001) became
[group('tracker')]
issue id:
    TRACKER_REPO=rknightion/grafana-cloud-vending-machine tracker legacy {{ quote(id) }}
