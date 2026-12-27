#!/bin/sh
# Builds the module's files from the source beside this script, the same
# byte for byte each time:
#
#   reader.wasm            Glicol's reader (glicol/, reader/), Go
#   expander.wasm          what runs a set's JavaScript (glicoljs/, expander/), Go
#   engine.wasm            Glicol 0.13.4's engine (engine/), Rust
#   engine-0-13-5.wasm     Glicol 0.13.5's engine (engine/v0135), Rust
#
# and writes the SHA-256 of each into module.json.
#
#   samples.zip            the samples a set can name (samples/), and SAMPLES.md,
#                          the table of where each is from
#
#   ./build.sh          build all of them
#   ./build.sh go       only the two Go files
#   ./build.sh samples  only the samples
#   ./build.sh engine   only the two engines
#
# What makes the files the same each time:
#   - Go and Rust are the versions named below, and no other.
#   - Go builds with -trimpath, no build id and no version-control stamp,
#     from the versions go.sum holds.
#   - The engines are built in a folder that is the same on every machine
#     ($ENGINE_BUILD), with a cargo home of their own inside it, from
#     Cargo.lock; cargo writes the folder into what it builds, so another
#     folder gives other bytes. The keys of their hash tables, which one
#     of their crates picked by chance while it was compiled, are given
#     (KEYS_0134 and KEYS_0135 below).
# It needs: go (any; it fetches the one named), rustup, jq, sha256sum.
# Checked on Linux, x86-64.
set -eu

GO_VERSION=go1.26.12
RUST_VERSION=1.97.0
ENGINE_BUILD=/tmp/susynth-glicol-module-build
SEED=susynth-glicol-module
# The keys of the engines' hash tables (engine/vendor/ahash, fixed_keys.rs).
# Glicol adds up its nodes' sound in the order a hash table gives them, so
# the keys reach the last bit of the sound. These are the keys of the two
# engine files susynth carried before the source came here (built by its
# own workflow from 41f0471), read out of those files: with them each
# engine sounds as that file did, sample for sample. The last four of each
# are not used by anything in the engine.
KEYS_0134=99753558d19fddc0,e46f3ea27190cb06,d319b62eeb686413,efd2aa825ac1bd45,452821e638d01377,be5466cf34e90c6c,c0ac29b7c97c50dd,3f84d5b5b5470917
KEYS_0135=a4cdb6db8ea02598,3842698b1bc2ffdd,e4adbf1411ff6995,8763c4acd518fcb6,452821e638d01377,be5466cf34e90c6c,c0ac29b7c97c50dd,3f84d5b5b5470917

here=$(cd "$(dirname "$0")" && pwd)
cd "$here"
what=${1:-all}

build_go() {
	for f in reader expander; do
		GOTOOLCHAIN=$GO_VERSION GOOS=wasip1 GOARCH=wasm CGO_ENABLED=0 GOFLAGS=-mod=readonly GOWORK=off \
			go build -buildmode=c-shared -trimpath -buildvcs=false -ldflags='-s -w -buildid=' \
			-o "$f.wasm" "./$f"
		rm -f "$f.h"
	done
}

build_samples() {
	(cd samples && GOTOOLCHAIN=$GO_VERSION GOFLAGS=-mod=readonly GOWORK=off go run .)
}

build_engine() {
	rm -rf "$ENGINE_BUILD"
	mkdir -p "$ENGINE_BUILD"
	cp -R engine "$ENGINE_BUILD/engine"
	rm -rf "$ENGINE_BUILD/engine/target" "$ENGINE_BUILD/engine/v0135/target" "$ENGINE_BUILD/engine/next/target"
	rustup toolchain install "$RUST_VERSION" --profile minimal --target wasm32-wasip1 >/dev/null
	for dir in . v0135; do
		keys=$KEYS_0134
		[ "$dir" = v0135 ] && keys=$KEYS_0135
		(cd "$ENGINE_BUILD/engine/$dir" &&
			env -u RUSTFLAGS -u CARGO_ENCODED_RUSTFLAGS -u CARGO_TARGET_DIR -u CARGO_BUILD_TARGET_DIR \
				CARGO_HOME="$ENGINE_BUILD/cargo" CONST_RANDOM_SEED="$SEED" RUSTUP_TOOLCHAIN="$RUST_VERSION" \
				SUSYNTH_GLICOL_HASH_KEYS="$keys" \
				cargo build --locked --release --target wasm32-wasip1)
	done
	cp "$ENGINE_BUILD/engine/target/wasm32-wasip1/release/glicol_host.wasm" engine.wasm
	cp "$ENGINE_BUILD/engine/v0135/target/wasm32-wasip1/release/glicol_host.wasm" engine-0-13-5.wasm
}

case "$what" in
all) build_go; build_samples; build_engine ;;
go) build_go ;;
samples) build_samples ;;
engine) build_engine ;;
*) echo "usage: ./build.sh [go|samples|engine]" >&2; exit 2 ;;
esac

# module.json: the sha256 of each file it names that is here
tmp=$(mktemp)
cp module.json "$tmp"
for role in $(jq -r '.files | keys[]' module.json); do
	name=$(jq -r --arg r "$role" '.files[$r].name' module.json)
	[ -f "$name" ] || continue
	sum=$(sha256sum "$name" | cut -d' ' -f1)
	jq --arg r "$role" --arg s "$sum" '.files[$r].sha256 = $s' "$tmp" > "$tmp.new" && mv "$tmp.new" "$tmp"
done
cp "$tmp" module.json
rm -f "$tmp"
jq -r '.files | to_entries[] | "\(.value.sha256 // "-")  \(.value.name)"' module.json
