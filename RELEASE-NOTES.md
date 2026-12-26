# Glicol module 0.4.2

> **susynth needs this module to play `.glicol` sets.** susynth comes with no language of its
> own. If you have updated susynth from 1.5.2 or older, your sets play again once you have
> added this.

## Add it

Download `glicol-0.4.2.tar.gz` from this release, then:

```
tar xzf glicol-0.4.2.tar.gz
susynth modules add glicol
```

Or without a download, from the repository:

```
git clone https://github.com/CurtisD4q/susynth-glicol-module
susynth modules add susynth-glicol-module
```

Then start susynth again. If you added an older version of this module, write
`susynth modules add -replace` in place of `susynth modules add`. The folder and the download can
then be deleted.

It is about 36 MB (a download of about 10 MB, or 14 MB by `git clone`). susynth keeps about 40 MB
more of it compiled for your computer, made the first time it is used, and 75 MB more once a set
with JavaScript is read.

## New since 0.4.1

- A set that uses `mix ~t..` (every chain whose name begins so) can be mixed out. It was
  refused, with "there is no chain called ~t..".
- While two sets are mixed, a `mix ~m..` of the new set takes none of the old set's chains, and a
  key of the new set's section moves none of the notes the old set picks from a `~a`.
- A set with swing or humanise whose `seq` picks notes from a chain (`~n: choose 72 75`) can be
  mixed out, and so can one that writes `~n_60`. Both were refused, with "there is no chain
  called ~n".
- In a song with sections, `// humanise` no longer plays the first note of a `seq` early. Early,
  it fell in the section before: a section could begin with that one's chord, and the first
  notes of the song could be missing. A set with no sections plays as it did.
- A song is made ready many times sooner, and the keys wait less at Alt+Enter: for one of 48
  sections and 28 chains up to 30 seconds before, and about 1 now. A song of 128 sections and
  34 chains plays with all its chords, patterns and drums, and the keys wait about 2.
- Limits for sections. A set past them plays as it is written, and is told what there is too
  much of: sections, chords and patterns, or the drummer's notes.

Every set plays the same sound as with 0.4.1.

## What it is

All of [Glicol](https://glicol.org) for susynth, in one folder:

- **the language**: it reads a set, says what is wrong in it, and answers what the editor asks;
- **the engine** that makes the sound: Glicol 0.13.4, the release glicol.org runs, and 0.13.5
  for a set that asks for it (`// glicol: 0.13.5`);
- **what runs a set's JavaScript** (between `##` and `#`), as glicol.org does;
- **Glicol's 54 samples**, by the names glicol.org gives them (`sp \808bd`).

Sets sound exactly as they did when Glicol was inside susynth: 76 sets were rendered both ways
and are the same, sample for sample (on Linux, x86-64).

It holds no effects: `// keys through reverb` needs the
[Sonic Pi module](https://github.com/CurtisD4q/susynth-sonicpi-module) as well.

## Which susynth it needs

susynth 2.0.0 or newer. Version 1.5.2 and older have Glicol
inside them, know no modules, and need nothing from here.

## Is it safe to add?

Its code runs shut in a sandbox inside susynth, with no files and no network. The engine makes
the sound, so unlike the rest it is not stopped if it takes too long. `module.json` gives each
file's SHA-256, and susynth refuses a file that is not the one named there; that does not show
who made the module.

## Licence

MIT, as Glicol is; Glicol is by Qichao Lan and its other authors. **No licence is stated for the
samples** by those who made them: the README says where they come from. One table of
figures in the reader, for sung vowels, is copied from Sonic Pi and is under the Eclipse Public
License 2.0. `THIRD-PARTY.md` says more of it, and lists the Rust crates in the engine.

## Not checked

- Any system but Linux on x86-64. On arm64, under emulation, 24 of the 76 sets were not the
  same to the last sample.
- One set, `glass_circuit`, has been listened to.
- The download itself. An archive made the same way was tried before this release was out, and
  susynth took it.
