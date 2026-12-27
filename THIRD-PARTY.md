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
