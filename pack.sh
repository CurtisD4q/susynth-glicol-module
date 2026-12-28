#!/bin/sh
# Packs the module as a release holds it: one archive that unpacks to a
# folder, glicol, that susynth takes, with the licences beside the files:
#
#   ./pack.sh           # then: dist/glicol-0.6.0.tar.gz
#   ./pack.sh 0.6.0     the same, and fails if module.json gives another version
#
# What is in addons/ is not packed: no add-on comes with the module.
# It builds nothing: the files are the ones here, which CI holds to the
# source beside them (build.sh). It fails if one is not the file module.json
# names. The version is module.json's, so that whoever adds the module from
# the repository and whoever adds it from a release have the same one.
# The same files give the same archive. It needs jq, sha256sum and GNU tar.
set -eu
cd "$(dirname "$0")"

version=$(jq -er .version module.json)
want=${1:-$version}
if [ "$want" != "$version" ]; then
	echo "pack.sh: module.json says version $version, not $want: change it there first" >&2
	exit 1
fi

out=dist/glicol
rm -rf dist
mkdir -p "$out"
jq -r '.files[] | "\(.sha256)  \(.name)"' module.json > dist/sums
sha256sum --strict -c dist/sums
for f in $(jq -r '.files[].name' module.json) module.json LICENSE THIRD-PARTY.md LICENSE-TEXTS.txt; do
	cp "$f" "$out/$f"
done
rm dist/sums
chmod 755 "$out"
chmod 644 "$out"/*

archive=dist/glicol-$version.tar.gz
tar -C dist --sort=name --owner=0 --group=0 --numeric-owner --mtime=2000-01-01T00:00:00Z \
	-cf - glicol | gzip -n -9 > "$archive"
echo "packed $archive:"
tar -tvzf "$archive"
