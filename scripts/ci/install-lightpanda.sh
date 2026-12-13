#!/bin/sh
# Lightpanda, the headless browser the client handoff check drives, pinned by
# release and digest. The bob runner image runs this when it is built; a job
# runs it to fetch the same binary on a runner without it.
#
#   install-lightpanda.sh DIR
#
# Does nothing when the pinned release is already on PATH. Otherwise installs
# DIR/lightpanda and, inside a GitHub Actions job, adds DIR to PATH.
set -eu
version=1.0.8
sha256=7352e539aa1e2f86355a1e29f07c93f39567302f183f0bc2ec36ffc6f1792eaa
dir=${1:?usage: install-lightpanda.sh DIR}

if [ "$(lightpanda version 2>/dev/null)" = "$version" ]; then
	echo "Lightpanda $version is $(command -v lightpanda)"
	exit 0
fi
mkdir -p "$dir"
curl -fsSL -o "$dir/lightpanda.download" "https://github.com/lightpanda-io/browser/releases/download/$version/lightpanda-x86_64-linux"
echo "$sha256  $dir/lightpanda.download" | sha256sum -c -
chmod +x "$dir/lightpanda.download"
mv "$dir/lightpanda.download" "$dir/lightpanda"
if [ -n "${GITHUB_PATH:-}" ]; then
	echo "$dir" >> "$GITHUB_PATH"
fi
