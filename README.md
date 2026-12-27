# susynth-glicol-module

Glicol as a module for [susynth](https://github.com/CurtisD4q/susynth): the language as a
folder you add to susynth and take away again, without building susynth.

**susynth needs this module to play `.glicol` sets.** susynth comes with no language of its
own: until this is added it plays nothing, and says so. This is version 0.4.2 and holds all of
Glicol: its reader, what runs a set's JavaScript, its engine, its samples, and the source of
each.

If you have updated susynth from 1.5.2 or older, which had Glicol inside it, your sets play
again once you have added this. A set that uses an effect in a comment line (`// keys through
reverb`) needs the [Sonic Pi module](https://github.com/CurtisD4q/susynth-sonicpi-module) as
well.

## Add it

```sh
git clone https://github.com/CurtisD4q/susynth-glicol-module
susynth modules add susynth-glicol-module
susynth modules                                # lists glicol 0.4.2
susynth modules check glicol my-set.glicol     # its parts and mistakes, read by the module
susynth modules remove glicol                  # takes it away
```

`add` copies `module.json` and the files it names into susynth's modules folder and nothing
else, and refuses the module if a file is not the one `module.json` says it is. The folder
you cloned can then be deleted.

Or without git, from [its releases](https://github.com/CurtisD4q/susynth-glicol-module/releases),
which hold the same as one archive with the licences beside it:

```sh
curl -fLO https://github.com/CurtisD4q/susynth-glicol-module/releases/download/v0.4.2/glicol-0.4.2.tar.gz
tar xzf glicol-0.4.2.tar.gz
susynth modules add glicol
```

## What is in it

| File | What it is |
| --- | --- |
| `module.json` | what the module says of itself, and the SHA-256 of each file |
| `reader.wasm` | Glicol's reader: it reads a set, checks it, answers what the editor and the commands ask of a language, and makes a set ready for the engine. A WebAssembly file susynth runs shut in a sandbox |
| `expander.wasm` | what runs a set's JavaScript (between `##` and `#`), as glicol.org does. It is apart from the reader because most of it is a JavaScript engine, and susynth loads it only for a set that has any |
| `engine.wasm` | Glicol 0.13.4's engine, which makes the sound |
| `engine-0-13-5.wasm` | Glicol 0.13.5's engine, for a set that asks for it (`// glicol: 0.13.5`) |
| `samples.zip` | 53 samples, by the names glicol.org gives its own, as FLAC files: `sp \808bd` plays a bass drum, though not the one glicol.org plays |
| `SAMPLES.md` | where each sample is from: its maker, its licence, a link, and what was done to it |
| `glicol/`, `glicoljs/`, `reader/`, `expander/` | the Go source of the reader and of what runs JavaScript |
| `engine/` | the Rust source of the engine: a plain C interface over Glicol (`engine/src`), Glicol 0.13.4 with the changes `engine/vendor/PATCHES.md` lists, and the crates for 0.13.5 and for Glicol's own repository |
| `samples/` | the files the samples are made from, the table of them (`samples.tsv`), and the Go program that makes `samples.zip` and `SAMPLES.md` from it |
| `build.sh` | builds the four `.wasm` files and the samples from that source, and writes their sums into `module.json` |
| `pack.sh` | packs the module as a release holds it, with the licences, into `dist/` |
| `RELEASE-NOTES.md` | the text of the next release; its first line names the version, and `release-notes.sh` checks it |
| `THIRD-PARTY.md` | what others made that is in here, and its licences: the Rust crates of Glicol's engine, the Go code, the samples |

susynth gives the reader and the expander no files, no network, no arguments and no
environment, bounds their memory and the time they may take, and checks what they answer. The
engine is on the path the sound takes, and is not bounded that way; susynth loads it only if
`module.json` gives its SHA-256 and the file has it.

## How the files are built

```sh
./build.sh
```

It needs `go`, `rustup`, `jq` and `sha256sum`, and fetches Go 1.26.12 and Rust 1.97.0 itself.
It was checked on Linux, x86-64.

The build repeats: the same source gives the same four files, byte for byte. CI builds them
twice, on two machines, on every push, and fails if either build is not the files that are
here (`.github/workflows/ci.yml`). The files here were themselves built by a workflow from the
source beside them (`.github/workflows/build.yml`), not on anyone's own machine.

What it takes to make them repeat is said at the top of `build.sh`. Two things are worth
knowing:

- **The engines are built in one fixed folder** (`/tmp/susynth-glicol-module-build`), because
  cargo writes the folder into what it builds.
- **The engines' hash tables are keyed by the build.** One of the engine's crates, aHash,
  picked random keys for every hash table while it was compiled. So no two builds were ever
  the same file; and since Glicol adds up its nodes' sound in the order a hash table gives
  them, no two sounded the same to the last bit either (about one part in ten million, in 19
  of the 76 sets susynth keeps the sound of). The copy of aHash in `engine/vendor/ahash`
  takes the keys from `build.sh` instead. They are the keys of the two engine files susynth
  carried before this source came here, read out of those files, so each engine here sounds
  as that file did.

The Go source was susynth's `internal/glicol` and `internal/glicoljs`, as they were at susynth
commit `b040900`. It lives here now, and susynth holds no copy.

The Go source is built on susynth's kit (`github.com/CurtisD4q/susynth/kit/...`, the version
`go.mod` names): the kit is what a language is written against, and holds no Glicol.

## Changing the engine

`engine/` is a small Rust crate around Glicol 0.13.4, whose source is in `engine/vendor` with
the changes `engine/vendor/PATCHES.md` lists. The same source is built on each Glicol a set can
ask for, and `engine/src/ver.rs` holds what differs between them:

| Crate | Glicol | Given out as |
| --- | --- | --- |
| `engine/` | 0.13.4, from `engine/vendor`, with its changes | `engine.wasm`: plays every set that names none |
| `engine/v0135/` | 0.13.5, as crates.io has it | `engine-0-13-5.wasm`: for `// glicol: 0.13.5` |
| `engine/next/` | Glicol's repository at the commit its `Cargo.toml` names (0.14.0-dev) | not given out: tested only |

`engine/tests/any.rs` is what every one of them must do. Three tools run the crate natively:

```sh
cd engine
cargo run --release --example bench -- set.glicol        # Glicol's own speed
cargo run --example events -- set.glicol 8 then.glicol   # every note and chain change the host is told
cargo run --release --example render -- set.glicol 8 samples/ out.wav   # Glicol's own sound
```

`render` takes its samples from a folder of `.wav` files (Glicol's own are in its repository's
`js/assets`), so a change of Glicol release can be heard or compared sample for sample. The sets
in `engine/testdata/events` are kept with what `events` says of them, and `cargo test` compares
(`UPDATE_EVENTS=1 cargo test` keeps the new).

## What was tested

- **The sound.** With this module, susynth's own tests render the
  76 sets whose sound it keeps (`internal/live/testdata/sound.txt`) and every one is the same,
  sample for sample, as with the Glicol that was then built in. That is on Linux, x86-64. One
  set, `glass_circuit`, has been listened to.
- **The editor and the commands.** susynth's tests of its editor and of its commands pass
  with this module.
- **The source's own tests** run here on every push: the Go tests, and the engine's tests on
  each of the three Glicols.
- **The samples have been changed since the sound was compared.** The sets among the 76 that use
  a sample sound different now, and what they give has not been written down again.
- Not tested: any system but Linux on x86-64, and a build of these files on another system.
  Nobody has listened to the new samples.

## The samples

`samples.zip` holds 53 samples under the names glicol.org gives its own, so that a Glicol set
finds them: `sp \808bd`, `sp \guitar`. **They are not glicol.org's sounds.** Those come from
Dirt-Samples, which states no licence for them, and earlier versions of this module (0.4.2 and
older) carried them. Each has been replaced by a sound of its kind, near it in length, level and
pitch, whose maker has put it under
[CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/). A set that uses samples sounds
different for it, and different from the same set at glicol.org.

[`SAMPLES.md`](SAMPLES.md) has a row for each: the file it is from, its maker, its licence in the
source's own words, a link, what was done to it, and how it differs from the one before. Some are
not what the name says: `\moog`, `\sid` and the three `\casio…` are other synthesizers' sounds,
and `\giveit` is a voice that says something else.

One of the 54 names is not here: `\latibro`. What it was is not known, so nothing could take its
place. A set that names it does not play until you have a folder of that name among your own
samples. The module says so of the set: `susynth modules check glicol my-set.glicol`.

To change a sample: put its file in `samples/from/`, change its row in `samples/samples.tsv`, and
run `./build.sh samples`. A row without a maker, a licence, its words or a link is refused, and so
is a licence other than CC0 1.0. The archive is the same file every time it is made: the files in
order of name, stored as they are, with one fixed date.

## Licence

MIT, the licence Glicol itself has: see `LICENSE`. Glicol is by its own authors, under
their MIT licence. One table of figures in `reader.wasm`, the sung vowels' formants, is Sonic
Pi's, under the Eclipse Public License 2.0: `THIRD-PARTY.md` says where it is from. The samples
are under CC0 1.0, by the makers `SAMPLES.md` names.
