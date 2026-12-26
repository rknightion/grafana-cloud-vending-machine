#!/usr/bin/env bash
set -euo pipefail
source_root=$1
cd "$2"

# Run just check in a disposable checkout. Keep Kustomize and just real, but
# stand in for the unrelated scans, Ruby checks and Go suite in this probe.
cp -R "$source_root"/{deploy,examples,platform,justfile} .
mkdir scripts bin home
cp "$source_root/scripts/validate.sh" scripts/
printf '#!/usr/bin/env bash\nexit 0\n' > bin/pass
chmod +x bin/pass
for tool in ruby go golangci-lint kube-apiserver etcd; do ln -s pass "bin/$tool"; done
for scan in public-release-scan refused-shapes; do ln -s ../bin/pass "scripts/$scan.sh"; done
export HOME="$PWD/home" KUBECONFIG=/dev/null KUBEBUILDER_ASSETS="$PWD/bin" PATH="$PWD/bin:$PATH"
git init --quiet --template=

just check </dev/null
patch=deploy/monitoring/provider-runtime-metrics-patch.yaml
cp "$patch" patch.backup
printf 'not-a-patch: true\n' > "$patch"
if output=$(just check </dev/null 2>&1); then
  echo 'validation accepted a broken monitoring patch' >&2
  exit 1
fi
if [[ "$output" != *'unable to parse SM or JSON patch'* ]]; then
  printf 'expected a Kustomize patch error, got:\n%s\n' "$output" >&2
  exit 1
fi
printf 'validation rejected a broken monitoring patch\n'
mv patch.backup "$patch"

printf '\nformat-probe:\n  @true\n' >> justfile
if output=$(just check </dev/null 2>&1); then
  echo 'validation accepted an unformatted justfile' >&2
  exit 1
fi
if [[ "$output" != *'error: formatted file '* || "$output" != *' differs from original'* ]]; then
  printf 'expected a justfile formatting error, got:\n%s\n' "$output" >&2
  exit 1
fi
printf 'validation rejected an unformatted justfile\n'
