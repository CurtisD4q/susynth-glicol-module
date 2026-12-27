#!/bin/sh
# license-texts.sh writes LICENSE-TEXTS.txt: the licence files of what is
# built into this module's files. That is Glicol, this repository's own code,
# the Rust crates in the two engines, what Rust itself puts into them (its
# standard library and the C library: licenses/rust), and, in reader.wasm and expander.wasm,
# Go, susynth's kit and the Go libraries go.mod names, and the licence of
# the samples.
#
#   ./license-texts.sh
#
# Run it again when engine/Cargo.lock, engine/v0135/Cargo.lock, the Rust that
# build.sh names, go.mod or samples/samples.tsv changes. It needs cargo, go and Python 3. It fetches the crates the lock
# files name, checked against them, and the Go libraries, into a folder of its
# own, and takes Go's two files from the Go that go.mod asks for.
# GO_LICENSES names another folder with those two, and GO_VENDOR a vendor
# folder that has the Go libraries already, at the versions go.mod names
# (KIT_LICENSE is then a folder with susynth's LICENSE).
set -eu

cd "$(dirname "$0")"
root=$(pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
golic=${GO_LICENSES:-$(go env GOROOT)}
vendor=${GO_VENDOR:-$tmp/vendor}
[ -n "${GO_VENDOR:-}" ] || go mod vendor -o "$vendor"

cp -R engine "$tmp/engine"
for d in . v0135; do
	(
		cd "$tmp/engine/$d"
		cargo vendor --quiet --locked --versioned-dirs "$tmp/crates" --no-delete >/dev/null
		# what is linked in: no build scripts, no macros, no tests
		cargo tree --quiet --locked --target wasm32-wasip1 \
			-e normal,no-proc-macro --prefix none -f '{p}' |
			awk '{ sub(/^v/, "", $2); print $1, $2 }' | sort -u
	) >"$tmp/tree-$d"
done
(
	cp -R licenses/rust/crates "$tmp/rust-crates"
	cd "$tmp/rust-crates"
	cargo vendor --quiet --locked --versioned-dirs "$tmp/crates" --no-delete >/dev/null
)

python3 -I - "$root" "$tmp" "$golic" "$vendor" <<'PY'
import json, os, re, sys, tomllib

root, tmp, golic, vendor = sys.argv[1:]
engines = {"0.13.4": "tree-.", "0.13.5": "tree-v0135"}
crates = {}
for engine, tree in engines.items():
    for line in open(os.path.join(tmp, tree)):
        name, version = line.split()[:2]
        crates.setdefault((name, version), []).append(engine)

texts = []  # [text, [whose]], a text that several share given once
licence = re.compile(r"(licen[cs]e|copying|copyright|notice|unlicense|patents|attrib)", re.I)


def add(whose, path):
    text = open(path, encoding="utf-8").read().replace("\r\n", "\n")
    text = "\n".join(l.rstrip() for l in text.split("\n")).strip("\n")
    for t in texts:
        if t[0] == text:
            t[1].append(whose)
            return
    texts.append([text, [whose]])


glicol = f"{root}/engine/vendor/glicol/LICENSE"
add("Glicol 0.13.4 (glicol, glicol_parser, glicol_synth)", glicol)
for d in ("glicol_parser", "glicol_synth"):
    if open(f"{root}/engine/vendor/{d}/LICENSE").read() != open(glicol).read():
        sys.exit(f"engine/vendor/{d}/LICENSE is no longer the same as glicol's")
add("this module's own code", f"{root}/LICENSE")
add("the table of sung vowels' formants in susynth's kit/ (in reader.wasm)", f"{root}/licenses/formants.txt")
add("the samples in samples.zip (SAMPLES.md names their makers)", f"{root}/licenses/CC0-1.0.txt")
add("Go's standard library and runtime: LICENSE", f"{golic}/LICENSE")
add("Go's standard library and runtime: PATENTS", f"{golic}/PATENTS")

# the Go libraries: every licence file in each one's folder, those of a part
# of it too
mod = open(f"{root}/go.mod").read()
wanted = dict(re.findall(r"^\s*(?:require\s+)?(\S+\.\S+/\S+) (v\S+)", mod, re.M))
have = dict(re.findall(r"^# (\S+) (v\S+)", open(f"{vendor}/modules.txt").read(), re.M))
kit = "github.com/CurtisD4q/susynth"
golibs = []
for name, version in sorted(wanted.items()):
    if have.get(name) != version and not (name == kit and name not in have):
        sys.exit(f"{vendor} has {name} {have.get(name)}, and go.mod asks for {version}")
    d = f"{vendor}/{name}"
    if name == kit:
        d = os.environ.get("KIT_LICENSE") or d
    found = 0
    for at, _, files in sorted(os.walk(d)):
        for f in sorted(files):
            if licence.match(f) and not f.endswith(".go"):
                add(f"{name} {version}: {os.path.relpath(f'{at}/{f}', d)}", f"{at}/{f}")
                found += 1
    if not found:
        sys.exit(f"no licence file is in {d}")
    golibs.append(f"  {name} {version}")

# the crates with no licence file in their package: their texts are in
# licenses/crates, from each one's own repository (SOURCES.txt there)
kept = {}
for l in open(f"{root}/licenses/crates/SOURCES.txt"):
    if l.strip() and not l.startswith("#"):
        crate, source, files = (p.strip() for p in l.split("|"))
        kept[tuple(crate.split())] = source.split() + [[p.split(" = ") for p in files.split(", ")]]


def add_kept(name, version, d):
    repository, commit, files = kept[(name, version)]
    made = json.load(open(f"{d}/.cargo_vcs_info.json"))["git"]["sha1"]
    if made != commit:
        sys.exit(f"{name} {version} was made from {made}, and licenses/crates/SOURCES.txt says {commit}")
    for here, there in files:
        add(f"{name} {version}: {there}, from {repository} at {commit[:12]}", f"{root}/licenses/crates/{here}")
    return f"\n    licence texts: {', '.join(f[1] for f in files)} from {repository} at {commit[:12]}"




def licence_files(d):
    return [f for f in sorted(os.listdir(d)) if licence.match(f) and os.path.isfile(f"{d}/{f}")]


inlibrary = tomllib.load(open(f"{root}/licenses/rust/crates/Cargo.toml", "rb"))["dependencies"]
rows, others = [], []
for (name, version), where in sorted(crates.items()):
    if name.startswith("glicol-host") or (name.startswith("glicol") and version == "0.13.4"):
        continue  # this repository's own, and Glicol's above
    d = f"{tmp}/crates/{name}-{version}"
    if not os.path.isdir(d):  # kept beside the engine
        d = f"{root}/engine/vendor/{name}"
    pkg = tomllib.load(open(f"{d}/Cargo.toml", "rb"))["package"]
    if pkg["version"] != version:
        sys.exit(f"{d} is {name} {pkg['version']}, and the engine has {version}")
    declares = pkg.get("license") or "the file " + pkg["license-file"]
    files = licence_files(d)
    for f in files:
        add(f"{name} {version}: {f}", f"{d}/{f}")
    texts_from = ""
    if not files:
        if (name, version) not in kept:
            sys.exit(f"{name} {version} has no licence file in its package, and licenses/crates/SOURCES.txt does not name it")
        texts_from = add_kept(name, version, d)
    rows.append(f"  {name} {version}\n    declares {declares}; in the engine for Glicol {' and '.join(where)}\n"
                f"    source: https://crates.io/crates/{name}/{version}"
                + (f" ({pkg['repository']})" if pkg.get("repository") else "")
                + ("; changed here: engine/vendor/PATCHES.md" if d.startswith(root) else "") + texts_from)
for name, version in sorted(kept.keys() - crates.keys()):  # named by the lock file, and not linked in
    if name in inlibrary:  # in Rust's library: below
        continue
    d = f"{tmp}/crates/{name}-{version}"
    pkg = tomllib.load(open(f"{d}/Cargo.toml", "rb"))["package"]
    others.append(f"  {name} {version}\n    declares {pkg['license']}\n"
                  f"    source: https://crates.io/crates/{name}/{version} ({pkg['repository']})" + add_kept(name, version, d))

# what Rust puts in: the texts in licenses/rust, and the crates its library is built with
rust, rustcrates = {}, []
built = {c.decode() for w in ("engine.wasm", "engine-0-13-5.wasm")
         for c in re.findall(rb"/rustc/([0-9a-f]{40})/library/", open(f"{root}/{w}", "rb").read())}
for l in open(f"{root}/licenses/rust/SOURCES.txt"):
    if l.strip() and not l.startswith("#"):
        what, source, files = (p.strip() for p in l.split("|"))
        repository, commit = source.split()
        if repository.endswith("/rust-lang/rust") and built != {commit}:
            sys.exit(f"the engines were built with Rust {sorted(built)}, and licenses/rust/SOURCES.txt says {commit}")
        for here, there in (p.split(" = ") for p in files.split(", ")):
            add(f"{what}: {there}, from {repository} at {commit[:12]}", f"{root}/licenses/rust/{here}")
        rust[what] = f"  {what}\n    source: {repository} at {commit}"
for name, v in sorted(inlibrary.items()):
    version = (v if isinstance(v, str) else v["version"]).lstrip("=")
    d = f"{tmp}/crates/{name}-{version}"
    pkg = tomllib.load(open(f"{d}/Cargo.toml", "rb"))["package"]
    texts_from = ""
    for f in licence_files(d):
        add(f"{name} {version}, in Rust's standard library: {f}", f"{d}/{f}")
    if not licence_files(d):
        if (name, version) not in kept:
            sys.exit(f"{name} {version} has no licence file in its package, and licenses/crates/SOURCES.txt does not name it")
        texts_from = add_kept(name, version, d)
    rustcrates.append(f"  {name} {version}\n    declares {pkg['license']}\n"
                      f"    source: https://crates.io/crates/{name}/{version} ({pkg['repository']})" + texts_from)

# the samples, each with its maker and its licence, from the table they are made by
samples = [l.rstrip("\n").split("\t") for l in open(f"{root}/samples/samples.tsv", encoding="utf-8")]
columns = samples.pop(0)
samples = [dict(zip(columns, l)) for l in samples]

line = "=" * 78
out = ["""Licences of what is built into the Glicol module for susynth
Written by license-texts.sh; do not change it by hand.

What this holds: the licence files of Glicol, of this module's own code, of
the Rust crates linked into its two engines (engine.wasm, engine-0-13-5.wasm),
and of what is in its two Go files (reader.wasm, expander.wasm): Go, susynth's
kit and the Go libraries named below, and of what Rust itself puts into the
two engines: its standard library and the C library. Then the licence of the samples
(samples.zip). THIRD-PARTY.md says what was looked at.

Each crate's files are those at the top of its package on crates.io. Where a
package has none, they are from the crate's own repository, at the commit the
package says it was made from, and that is said. A text that several share is
given once, under all their names.

The Go libraries, as go.mod names them (of susynth, its kit/ only):
""", "\n".join(golibs), "\nThe crates, with the licence each one's own Cargo.toml declares:\n", "\n".join(rows),
       "\nTwo more, which the engines' lock file names and which are not linked into them"
       "\n(THIRD-PARTY.md says what each is for):\n",
       "\n".join(others),
       "\nWhat Rust puts into the two engines, which cargo does not name (THIRD-PARTY.md, \"What Rust"
       "\nitself puts in\"):\n",
       "\n".join(rust.values()),
       "\nThe crates Rust's standard library is built with for this kind of program, with the"
       "\nlicence each one's own Cargo.toml declares:\n",
       "\n".join(rustcrates),
       "\nThe samples in samples.zip, each with the maker of the file it is made from and its licence\n(SAMPLES.md has the links, and what was done to each):\n",
       "\n".join(f"  {s['name']}.flac: {s['maker']}, {s['licence']}" for s in samples)]
for text, whose in texts:
    out += ["\n" + line, "\n".join(whose), line + "\n", text]
with open(f"{root}/LICENSE-TEXTS.txt", "w", encoding="utf-8") as f:
    f.write("\n".join(out) + "\n")
print(f"LICENSE-TEXTS.txt: {len(rows)} crates, {len(golibs)} Go libraries, {len(texts)} texts, {len(kept)} crates' texts from their own repositories")
PY
