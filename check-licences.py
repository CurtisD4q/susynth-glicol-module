#!/usr/bin/env python3
"""check-licences.py holds a module archive to the lists of licences here.

  ./pack.sh && ./check-licences.py dist/glicol-*.tar.gz

It opens the archive that is given out and looks at what is in it:

  - every file at its top
  - every file inside an archive in it, where there is one
  - every Rust crate linked into the two engines
  - what Rust itself puts into them: its library, the crates in that, and
    the C library (these are read out of the .wasm files)
  - every Go library in reader.wasm and expander.wasm, Go's own among them
  - the folders of files that this repository's Go code carries inside itself

A file has to be named in THIRD-PARTY.md or LICENSE-TEXTS.txt, and code from
elsewhere in both. What is not, fails this check, but for those that
licenses/missing.txt names: things known to have no entry. A line there is not an
entry and does not say that anything is all right: it says what is missing. One
that is no longer missing fails too, until its line is taken out.

It says whether there is an entry. It does not say whether the entry is true.
It needs cargo and go, and the internet the first time.
"""
import io, os, re, subprocess, sys, tarfile, zipfile

here = os.path.dirname(os.path.abspath(__file__))
os.chdir(here)


def read(path):
    with open(path, encoding="utf-8") as f:
        return f.read()


table, texts = read("THIRD-PARTY.md"), read("LICENSE-TEXTS.txt")
rows = set(re.findall(r"^\| ([\w-]+) \| (\d\S*) \|", table, re.M))
PAGES = {"LICENSE", "THIRD-PARTY.md", "LICENSE-TEXTS.txt"}
OURS = {"module.json"}  # written here, and under LICENSE as the rest of this repository is

found = {}  # what has no entry -> where it is, and which list wants it


def want(item, where, ok, lists="THIRD-PARTY.md"):
    global looked
    looked += 1
    if not ok:
        found.setdefault(item, (lists, []))[1].append(where)


def said(item):
    where = found[item][1]
    return f"{', '.join(where)}: not in {found[item][0]}"


looked = 0
EITHER = "THIRD-PARTY.md or LICENSE-TEXTS.txt"


def quoted(name):  # named in the list as a file is: `name`
    return f"`{name}`" in table


def named(name):  # a file that is given out: named in either list
    return re.search(rf"(?<![\w./-]){re.escape(name)}(?![\w/-]|\.\w)", table + "\n" + texts) is not None


def run(args, cwd=None, **env):
    return subprocess.run(args, cwd=cwd, env={**os.environ, **env}, check=True, stdout=subprocess.PIPE, text=True).stdout


def lists(*have):  # which of the two lists has not got it
    return " or ".join(n for n, ok in zip(("THIRD-PARTY.md", "LICENSE-TEXTS.txt"), have) if not ok)


# the archive's own files, and those in the archives in it
if len(sys.argv) != 2:
    sys.exit(__doc__)
files = {}
with tarfile.open(sys.argv[1]) as tar:
    for m in tar:
        if m.isfile():
            files[m.name.split("/", 1)[1]] = tar.extractfile(m).read()
        elif not m.isdir():
            sys.exit(f"{m.name} is neither a file nor a folder")
for page in sorted(PAGES - files.keys()):
    sys.exit(f"the archive has no {page}")
for name, data in sorted(files.items()):
    if name in PAGES | OURS:
        continue
    want(name, "in the archive", named(name), EITHER)
    if zipfile.is_zipfile(io.BytesIO(data)):
        for inner in zipfile.ZipFile(io.BytesIO(data)).namelist():
            if not inner.endswith("/"):
                want(f"{name}: {inner}", "in the archive", named(inner), EITHER)

# the crates cargo links into each engine: no macros, build scripts or tests
ENGINES = {"engine.wasm": "engine", "engine-0-13-5.wasm": "engine/v0135"}
for wasm, folder in ENGINES.items():
    tree = run(["cargo", "tree", "--quiet", "--locked", "--target", "wasm32-wasip1",
                "-e", "normal,no-proc-macro", "--prefix", "none", "-f", "{p}"], cwd=folder)
    for name, version in sorted({tuple(line.split()[:2]) for line in tree.splitlines()}):
        version = version.lstrip("v")
        if name.startswith("glicol-host"):
            continue  # this repository's own
        a = (name, version) in rows
        b = re.search(rf"^{re.escape(name)} {re.escape(version)}: ", texts, re.M) or f"  {name} {version}\n" in texts or \
            re.search(rf"^Glicol {re.escape(version)} \(.*\b{re.escape(name)}\b", texts, re.M)
        want(f"{name} {version}", f"in {wasm}", a and b, lists(a, b))

    # and what Rust adds, which cargo does not say
    data = files[wasm]
    if b"/library/std/src/" in data:
        name = "Rust's standard library"
        want(name, f"in {wasm}", name in table and name in texts, lists(name in table, name in texts))
    for crate in sorted(set(re.findall(rb"/rust/deps/([\w-]+?)-(\d[\w.+-]*)/", data))):
        name = " ".join(c.decode() for c in crate)
        want(f"{name}, in Rust's standard library", f"in {wasm}", name in texts, "LICENSE-TEXTS.txt")
    if b"Result not representable\0" in data:  # musl's words for an error, which wasi-libc has
        name = "wasi-libc"
        want(name, f"in {wasm}", name in table and name in texts, lists(name in table, name in texts))

# the Go libraries, and the files that Go code here carries inside itself
own = run(["go", "list", "-m"]).strip()
for wasm, package in {"reader.wasm": "./reader", "expander.wasm": "./expander"}.items():
    deps = run(["go", "list", "-deps", "-f",
                '{{if .Standard}}std{{else}}{{.Module.Path}} {{.Module.Version}}{{range .EmbedFiles}}\t{{$.ImportPath}}/{{.}}{{end}}{{end}}',
                package], GOOS="wasip1", GOARCH="wasm", CGO_ENABLED="0")
    for line in sorted(set(deps.splitlines())):
        module, *embedded = line.split("\t")
        if module == "std":
            want("Go's standard library", f"in {wasm}", "Go's library" in table and "Go's standard library and runtime: LICENSE" in texts)
            continue
        path, _, version = module.partition(" ")
        if path != own:
            a, b = quoted(path), f"  {path} {version}\n" in texts
            want(f"{path} {version}", f"in {wasm}", a and b, lists(a, b))
            continue
        for folder in sorted({os.path.dirname(e)[len(own) + 1:] + "/" for e in embedded}):
            want(folder, f"files carried in {wasm}", quoted(folder))

# held to what is known to be missing
known = {}
for line in read("licenses/missing.txt").splitlines():
    if line.strip() and not line.startswith("#"):
        item, _, why = line.partition(" | ")
        known[item.strip()] = why.strip()
print(f"{sys.argv[1]}: {len(files)} files; {looked} things looked for in the lists")
for item in sorted(found.keys() & known.keys()):
    print(f"missing, and known to be: {item} ({said(item)})")
bad = 0
for item in sorted(found.keys() - known.keys()):
    print(f"FAIL  {item} has no entry ({said(item)})")
    bad = 1
for item in sorted(known.keys() - found.keys()):
    print(f"FAIL  {item} is not missing any more: take its line out of licenses/missing.txt")
    bad = 1
if bad:
    print("\nSay what it is, where it is from and its licence in the list. Where nothing states a licence,\n"
          "leave the thing out: do not write an entry on a guess.")
sys.exit(bad)
