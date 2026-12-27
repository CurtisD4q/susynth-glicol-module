# What others made that is in this module

A list of what is there. It is not legal advice.

The licence files themselves, of everything built into the four `.wasm` files, are in
`LICENSE-TEXTS.txt`. `license-texts.sh` writes it, and has to be run again when a lock file of
the engines or `go.mod` changes.

**What this covers.** The 85 Rust crates that `engine/Cargo.lock` names: Glicol's engine and
everything it is built with. The list was made from that lock file as susynth held it at
commit `1c29860`, and the crates are the same here. One of them, aHash, is kept beside the
engine with one change (`engine/vendor/ahash`, `engine/vendor/PATCHES.md`); it is under the
MIT or Apache-2.0 licence, at its taker's choice, and its licence files are with it.

The second engine, `engine-0-13-5.wasm`, is built with the same crates but for a few: see "The
crates that only the second engine has". Rust puts its own library and a C library into both, which
no lock file names: see "What Rust itself puts in".

**The Go code** in `reader.wasm` and `expander.wasm` is not in the list below. Besides this
repository's own source (MIT) and Go's library (BSD-3-Clause), it is:

| Module | Licence | In |
| --- | --- | --- |
| `github.com/CurtisD4q/susynth` (its `kit/` only) | Apache-2.0 | both |
| `github.com/dop251/goja` | MIT | `expander.wasm` |
| `github.com/dlclark/regexp2/v2` | MIT | `expander.wasm` |
| `github.com/go-sourcemap/sourcemap` | BSD-2-Clause | `expander.wasm` |
| `github.com/google/pprof` | Apache-2.0 | `expander.wasm` |
| `golang.org/x/text` | BSD-3-Clause | `expander.wasm` |

The versions are those `go.mod` and `go.sum` name. This table was written by hand and has to
be made again if they change.

**A table of figures in susynth's `kit/`.** `reader.wasm` holds the table of sung vowels'
formants, 125 frequencies and 125 widths, from `kit/voice/formants.go`; `expander.wasm` does not.
The table is copied from Sonic Pi's vowel effect, and is under the licence of the design it is in,
not under MIT: the Eclipse Public License 2.0 or, as its Secondary License, GPL 2.0 or later with
the Classpath Exception. That licence and Sonic Pi's notices are in `licenses/formants.txt`, and in
`LICENSE-TEXTS.txt`. susynth's `LICENSES.md` says what is known of where the figures come from.

**The samples** in `samples.zip` are not this repository's own. Each of the 53 is made from a file its
maker has put under CC0 1.0, which asks for nobody to be named. `SAMPLES.md` names them all the same,
sample by sample, with each source's own words and a link. In all they are: ani_music, Bernard Gray,
Ben Burnes, Billy Messenger, The Black Dog, Halgrimm, IanStarGem, looppool, maqsim, menegass, The Motion
Monkey, Roberto (for FreePats), Snapper4298, TheEndOfACycle, Toto (uploaded by hullum), Versilian
Studios LLC and Zach Lannes. The text of CC0 1.0 is in `licenses/CC0-1.0.txt`, and in
`LICENSE-TEXTS.txt`.

## What to look at

- **smartstring 1.0.1 is under MPL-2.0 (or later), and it is in the engine.** It comes in
  through rhai. It is the only crate in the list whose licence is not one of MIT, Apache-2.0,
  BSD, ISC, Zlib, Unicode or CC0, with no such licence offered as a choice. MPL-2.0 has
  conditions of its own about the source of the files it covers.
- **ar_archive_writer 0.5.5** is under Apache-2.0 with the LLVM exception added. It is not
  used when the engine is built for WebAssembly.
- **r-efi 7.2.0** and **memchr 2.8.4** each offer a licence outside that list (LGPL-2.1 or
  later; the Unlicense) as one choice among several, and MIT is among the choices of both.
- Every other crate is under MIT, Apache-2.0, BSD-2-Clause, CC0-1.0 or Unicode-3.0, alone or
  as a choice.

## How it was checked, and what was not confirmed

- **Confirmed for 81 crates:** the crate file cargo downloaded has the SHA-256 the lock file
  names, and the licence in the table is the one that crate's own `Cargo.toml` declares.
- **The other 4 are not from crates.io.** glicol, glicol_parser and glicol_synth 0.13.4 are
  the source kept in susynth's `glicol/vendor/`, each with Glicol's MIT `LICENSE` file;
  glicol-host is susynth's own wrapper, which its `Cargo.toml` says is MIT.
- **Not confirmed: that each licence file says what the declaration says.** The declarations
  were read, and the licence texts were not compared with them, but for Glicol's own four
  crates and smartstring. Glicol's four (glicol, glicol_parser, glicol_synth, glicol_macros)
  declare a file and not a name; that file is the MIT licence.
- **12 crates have no file called a licence in their package,** only the declaration. Their texts
  are in `LICENSE-TEXTS.txt` all the same, each from the crate's own repository, at the commit that
  its package names as the one it was made from (read on 27 December 2026; `licenses/crates/SOURCES.txt`):

  | Crates | From | What is there |
  | --- | --- | --- |
  | dasp_envelope, dasp_frame, dasp_interpolate, dasp_peak, dasp_rms, dasp_signal and dasp_slice 0.11.0 | `github.com/RustAudio/dasp` at `221b8103` | `LICENSE-MIT`, the whole text; `LICENSE-APACHE`, which is the short notice that names the Apache License 2.0 and not its whole text |
  | dasp_ring_buffer and dasp_sample 0.11.0 | the same at `97c3bb9b` | the same two files |
  | dasp_window 0.11.1 | the same at `e4d53532` | the same two files |
  | r-efi 7.2.0 | `github.com/r-efi/r-efi` at `c0371abf` | `AUTHORS`, which has the MIT text whole, the short notices of the other two licences, and the copyright holders. It is in the package too, under that name |
  | rhai_codegen 3.3.0 | `github.com/rhaiscript/rhai` at `aaf90906` | `LICENSE-MIT.txt`, which names no copyright holder, and `LICENSE-APACHE.txt`, both whole |

  The package of rhai_codegen says that it was made with changes that were not in that commit yet;
  what they were is not known. For the others it does not say so.
- **Not confirmed by a second source:** but for these 12, nothing was looked up on crates.io or in the
  crates' repositories.
- **"Where it goes" is this list's own reading** of cargo's dependency graph for the target
  the engine is built for (`wasm32-wasip1`), not something cargo states: 45 crates are linked
  into the engine, 16 are used only while building it (macros and build scripts, whose
  code is not in the engine but whose output can be), and 24 are named by the lock file
  for other kinds of computer or for features that are off, and are not built at all.

## The crates

| Crate | Version | Licence, as declared | From | Where it goes | Note |
| --- | --- | --- | --- | --- | --- |
| ahash | 0.8.17 | MIT OR Apache-2.0 | crates.io | in the engine |  |
| ar_archive_writer | 0.5.5 | Apache-2.0 WITH LLVM-exception | crates.io | not used for this build | Apache-2.0 with an added exception |
| arrayvec | 0.7.9 | MIT OR Apache-2.0 | crates.io | in the engine |  |
| autocfg | 1.5.1 | Apache-2.0 OR MIT | crates.io | used to build it |  |
| bitflags | 2.13.2 | MIT OR Apache-2.0 | crates.io | in the engine |  |
| bumpalo | 3.20.4 | MIT OR Apache-2.0 | crates.io | not used for this build |  |
| cc | 1.13.0 | MIT OR Apache-2.0 | crates.io | not used for this build |  |
| cfg-if | 1.0.5 | MIT OR Apache-2.0 | crates.io | in the engine |  |
| const-random | 0.1.20 | MIT OR Apache-2.0 | crates.io | in the engine |  |
| const-random-macro | 0.1.18 | MIT OR Apache-2.0 | crates.io | used to build it |  |
| crunchy | 0.2.4 | MIT | crates.io | used to build it |  |
| dasp_envelope | 0.11.0 | MIT OR Apache-2.0 | crates.io | in the engine |  |
| dasp_frame | 0.11.0 | MIT OR Apache-2.0 | crates.io | in the engine |  |
| dasp_interpolate | 0.11.0 | MIT OR Apache-2.0 | crates.io | in the engine |  |
| dasp_peak | 0.11.0 | MIT OR Apache-2.0 | crates.io | in the engine |  |
| dasp_ring_buffer | 0.11.0 | MIT OR Apache-2.0 | crates.io | in the engine |  |
| dasp_rms | 0.11.0 | MIT OR Apache-2.0 | crates.io | in the engine |  |
| dasp_sample | 0.11.0 | MIT OR Apache-2.0 | crates.io | in the engine |  |
| dasp_signal | 0.11.0 | MIT OR Apache-2.0 | crates.io | in the engine |  |
| dasp_slice | 0.11.0 | MIT OR Apache-2.0 | crates.io | in the engine |  |
| dasp_window | 0.11.1 | MIT OR Apache-2.0 | crates.io | in the engine |  |
| equivalent | 1.0.3 | Apache-2.0 OR MIT | crates.io | in the engine |  |
| fasteval | 0.2.4 | MIT | crates.io | in the engine |  |
| find-msvc-tools | 0.1.17 | MIT OR Apache-2.0 | crates.io | not used for this build |  |
| fixedbitset | 0.4.2 | MIT/Apache-2.0 | crates.io | in the engine |  |
| freeverb | 0.1.0 | MIT | crates.io | in the engine |  |
| futures-core | 0.3.34 | MIT OR Apache-2.0 | crates.io | not used for this build |  |
| futures-task | 0.3.34 | MIT OR Apache-2.0 | crates.io | not used for this build |  |
| futures-util | 0.3.34 | MIT OR Apache-2.0 | crates.io | not used for this build |  |
| getrandom | 0.4.4 | MIT OR Apache-2.0 | crates.io | in the engine |  |
| glicol | 0.13.4 | MIT (its `LICENSE` file) | susynth, `glicol/vendor/` | in the engine |  |
| glicol-host | 0.1.0 | MIT | susynth, `glicol/` | in the engine |  |
| glicol_macros | 0.13.5 | MIT (its `LICENSE` file) | crates.io | used to build it |  |
| glicol_parser | 0.13.4 | MIT (its `LICENSE` file) | susynth, `glicol/vendor/` | in the engine |  |
| glicol_synth | 0.13.4 | MIT (its `LICENSE` file) | susynth, `glicol/vendor/` | in the engine |  |
| hashbrown | 0.13.2 | MIT OR Apache-2.0 | crates.io | in the engine |  |
| hashbrown | 0.17.2 | MIT OR Apache-2.0 | crates.io | in the engine |  |
| indexmap | 2.14.2 | Apache-2.0 OR MIT | crates.io | in the engine |  |
| js-sys | 0.3.107 | MIT OR Apache-2.0 | crates.io | not used for this build |  |
| lcs-diff | 0.1.1 | MIT | crates.io | in the engine |  |
| libc | 0.2.191 | MIT OR Apache-2.0 | crates.io | not used for this build |  |
| memchr | 2.8.4 | Unlicense OR MIT | crates.io | in the engine | one of its two choices is the Unlicense; MIT is the other |
| no-std-compat | 0.4.1 | MIT | crates.io | in the engine |  |
| num-traits | 0.2.19 | MIT OR Apache-2.0 | crates.io | in the engine |  |
| object | 0.39.1 | Apache-2.0 OR MIT | crates.io | not used for this build |  |
| once_cell | 1.21.4 | MIT OR Apache-2.0 | crates.io | in the engine |  |
| pest | 2.9.7 | MIT OR Apache-2.0 | crates.io | in the engine |  |
| pest_derive | 2.9.7 | MIT OR Apache-2.0 | crates.io | used to build it |  |
| pest_generator | 2.9.7 | MIT OR Apache-2.0 | crates.io | used to build it |  |
| pest_meta | 2.9.7 | MIT OR Apache-2.0 | crates.io | used to build it |  |
| pest_stack_guard | 1.0.1 | MIT OR Apache-2.0 | crates.io | in the engine |  |
| petgraph | 0.6.5 | MIT OR Apache-2.0 | crates.io | in the engine |  |
| pin-project-lite | 0.2.19 | Apache-2.0 OR MIT | crates.io | not used for this build |  |
| portable-atomic | 1.15.0 | Apache-2.0 OR MIT | crates.io | in the engine |  |
| proc-macro2 | 1.0.107 | MIT OR Apache-2.0 | crates.io | used to build it |  |
| psm | 0.1.32 | MIT OR Apache-2.0 | crates.io | not used for this build |  |
| quote | 1.0.47 | MIT OR Apache-2.0 | crates.io | used to build it |  |
| r-efi | 7.2.0 | MIT OR Apache-2.0 OR LGPL-2.1-or-later | crates.io | not used for this build | one of its three choices is LGPL; MIT and Apache-2.0 are the others |
| rhai | 1.27.0 | MIT OR Apache-2.0 | crates.io | in the engine |  |
| rhai_codegen | 3.3.0 | MIT OR Apache-2.0 | crates.io | used to build it |  |
| rustversion | 1.0.23 | MIT OR Apache-2.0 | crates.io | not used for this build |  |
| shlex | 2.0.1 | MIT OR Apache-2.0 | crates.io | not used for this build |  |
| slab | 0.4.12 | MIT | crates.io | not used for this build |  |
| smallvec | 1.16.6 | MIT OR Apache-2.0 | crates.io | in the engine |  |
| smartstring | 1.0.1 | MPL-2.0+ | crates.io | in the engine | **flagged: MPL-2.0** |
| spin | 0.5.2 | MIT | crates.io | in the engine |  |
| stacker | 0.1.25 | MIT OR Apache-2.0 | crates.io | not used for this build |  |
| static_assertions | 1.1.0 | MIT OR Apache-2.0 | crates.io | in the engine |  |
| syn | 1.0.109 | MIT OR Apache-2.0 | crates.io | used to build it |  |
| syn | 2.0.119 | MIT OR Apache-2.0 | crates.io | used to build it |  |
| syn | 3.0.10 | MIT OR Apache-2.0 | crates.io | used to build it |  |
| thin-vec | 0.2.21 | MIT OR Apache-2.0 | crates.io | in the engine |  |
| tiny-keccak | 2.0.2 | CC0-1.0 | crates.io | used to build it |  |
| ucd-trie | 0.1.8 | MIT OR Apache-2.0 | crates.io | in the engine |  |
| unicode-ident | 1.0.27 | (MIT OR Apache-2.0) AND Unicode-3.0 | crates.io | used to build it |  |
| version_check | 0.9.5 | MIT/Apache-2.0 | crates.io | used to build it |  |
| wasm-bindgen | 0.2.130 | MIT OR Apache-2.0 | crates.io | not used for this build |  |
| wasm-bindgen-macro | 0.2.130 | MIT OR Apache-2.0 | crates.io | not used for this build |  |
| wasm-bindgen-macro-support | 0.2.130 | MIT OR Apache-2.0 | crates.io | not used for this build |  |
| wasm-bindgen-shared | 0.2.130 | MIT OR Apache-2.0 | crates.io | not used for this build |  |
| web-time | 1.1.0 | MIT OR Apache-2.0 | crates.io | in the engine |  |
| windows-link | 0.2.1 | MIT OR Apache-2.0 | crates.io | not used for this build |  |
| windows-sys | 0.61.2 | MIT OR Apache-2.0 | crates.io | not used for this build |  |
| zerocopy | 0.8.66 | BSD-2-Clause OR Apache-2.0 OR MIT | crates.io | in the engine |  |
| zerocopy-derive | 0.8.66 | BSD-2-Clause OR Apache-2.0 OR MIT | crates.io | not used for this build |  |

## The sets that `reader.wasm` carries

The Glicol code has 23 short sets inside it. **All are this project's own, under MIT as this repository is** (`LICENSE`).
Read from the history on 27 December 2026.

| Folder | What | First written in |
| --- | --- | --- |
| `glicol/presets/` | 18 presets: `arp-pluck`, `bass-acid`, `bass-pluck`, `bass-reese`, `bass-sub`, `bell-glass`, `drums-808`, `drums-hats`, `drums-kick`, `drums-snare`, `fx-wash`, `keys-electric`, `keys-stab`, `lead-saw`, `lead-soft`, `lead-square`, `pad-drone`, `pad-warm` | `github.com/CurtisD4q/susynth` at `ddccabf`, 18 December 2026 |
| `glicol/starters/` | 5 starters: `template-ambient`, `template-dnb`, `template-house`, `template-lofi`, `template-techno` | the same at `bd48e2e`, 18 December 2026 |

- **Whose they are:** both commits are by Claude, the AI that this project's owner, Curtis D4Q, has write its code. They
  say that they add the sets, and name no source. susynth was under MIT then, in its owner's name. The sets came here on
  25 December 2026 (`2c71a90`), and each file is byte for byte what it first was.
- **Not Glicol's:** no line of code in them is in Glicol's own repository (`github.com/chaosprint/glicol` at `36873c2`).
- **They hold no sound.** Five play samples by name (`drums-808`, and the starters but for `template-ambient`): those are in `SAMPLES.md`.

## The crates that only the second engine has

`engine-0-13-5.wasm` is Glicol 0.13.5, built from `engine/v0135/Cargo.lock`. Its other linked crates
are in the table above, at the same versions. These six are not. Read on 27 December 2026: each package has the SHA-256
that lock file names, and the licence files are in it.

| Crate | Version | Licence, as declared | From | Where it goes | Note |
| --- | --- | --- | --- | --- | --- |
| allocator-api2 | 0.2.22 | MIT OR Apache-2.0 | crates.io | in the second engine | its MIT file names no holder; its `Cargo.toml` names Zakarum as author |
| glicol | 0.13.5 | MIT (its `LICENSE` file) | crates.io | in the second engine | the same file, byte for byte, as 0.13.4's: copyright 2020-present Qichao Lan |
| glicol_parser | 0.13.5 | MIT (its `LICENSE` file) | crates.io | in the second engine | the same |
| glicol_synth | 0.13.5 | MIT (its `LICENSE` file) | crates.io | in the second engine | the same |
| hashbrown | 0.14.5 | MIT OR Apache-2.0 | crates.io | in the second engine | copyright 2016 Amanieu d'Antras |
| indexmap | 2.15.0 | Apache-2.0 OR MIT | crates.io | in the second engine | its MIT file says "Copyright (c) 2016--2017" and no name |

That lock file also names autocfg 1.5.2, cc 1.14.0 and find-msvc-tools 0.1.18, where the first has other
versions. They are not linked in.

## What Rust itself puts in

Both engines are built with Rust 1.97.0 for `wasm32-wasip1`. Two things go in that way which are no crate of
the engines'. Their sources were read on 27 December 2026; the texts are in `licenses/rust/`, with the exact place of
each in `SOURCES.txt` there, and in `LICENSE-TEXTS.txt`.

**Rust's standard library**, from `github.com/rust-lang/rust` at `2d8144b7`, the commit that both files name in their own bytes.
It is under MIT or Apache-2.0, at its taker's choice, as its `COPYRIGHT` says, except for these parts of it:

| Part | Licence | Holder |
| --- | --- | --- |
| its tables of Unicode (`core/src/unicode/unicode_data.rs`) | Unicode-3.0 | Unicode, Inc. |
| `compiler-builtins`, which has what a processor cannot do by itself | MIT and Apache-2.0 with the LLVM exception, both, by its `LICENSE.txt` | LLVM's contributors and Rust's |
| `libm` in it, the maths | MIT; some files keep notices of their own (Sun Microsystems, David Schultz, Alexei Sibidanov), each a free one | Jorge Aparicio, and musl's |
| its channels (`std/src/sync/mpmc`) | MIT or Apache-2.0 | the Crossbeam developers |
| `backtrace` | MIT or Apache-2.0 | Alex Crichton and Rust's developers |

That library is built with 11 crates for this kind of program. Cargo listed them from the library's own source, and each
package has the SHA-256 that Rust's own lock file names:

| Crate | Version | Licence, as declared | Is it in the engines |
| --- | --- | --- | --- |
| hashbrown | 0.17.1 | MIT OR Apache-2.0 | yes: both files name it |
| cfg-if | 1.0.4 | MIT OR Apache-2.0 | not known |
| libc | 0.2.185 | MIT OR Apache-2.0 | not known |
| rustc-demangle | 0.1.27 | MIT/Apache-2.0 | not known |
| wasip1 | 1.0.0 | Apache-2.0 WITH LLVM-exception OR Apache-2.0 OR MIT | not known. Its package has no licence file: the texts are from `github.com/bytecodealliance/wasi` at `e55b3b02`, the commit it names |
| addr2line | 0.25.1 | Apache-2.0 OR MIT | not likely: used only to read a program's debug information, which the library does not do on this target |
| adler2 | 2.0.1 | 0BSD OR MIT OR Apache-2.0 | the same |
| gimli | 0.32.3 | MIT OR Apache-2.0 | the same |
| memchr | 2.7.6 | Unlicense OR MIT | the same |
| miniz_oxide | 0.8.9 | MIT OR Zlib OR Apache-2.0 | the same |
| object | 0.37.3 | Apache-2.0 OR MIT | the same |

**wasi-libc**, the C library that Rust links such a program with, from `github.com/WebAssembly/wasi-libc` at `161b3195`. That is the
one in wasi-sdk 33, which Rust's own recipe for this release names
(`src/ci/docker/host-x86_64/dist-various-2/Dockerfile`). As a whole it is under MIT, Apache-2.0, or Apache-2.0 with the LLVM
exception. Its `LICENSE` names the parts that others made:

| Part | Licence | Holder |
| --- | --- | --- |
| `musl`, most of it | MIT. Files of its maths code keep notices of their own, each a free one that asks to be kept | Rich Felker and others; in the maths: Sun Microsystems, Arm, Stephen L. Moshier, David Schultz, Steven G. Kargl, Bruce D. Evans |
| `cloudlibc` | BSD-2-Clause | Nuxi and contributors |
| `dlmalloc`, which hands out memory | public domain, by CC0 1.0 | Doug Lea |
| `musl-fts` | BSD-3-Clause | the Regents of the University of California |
| `emmalloc` | MIT | the Emscripten authors. It is another choice in place of `dlmalloc`, and is not in this one |

**What is not known of these two.** The names of functions are taken out of the engines, so which files of the two libraries
are in them cannot be read from the bytes. All of it is listed, but for `emmalloc`. That wasi-libc is in them is
known by its table of error messages; which version it is, by Rust's recipe, and not by the bytes. The notices inside musl's code outside its maths (its `crypt`, `regex`, `complex` and
code for other processors) were read, and are free ones too; they are not in `LICENSE-TEXTS.txt`, as Glicol has no use for that code.
