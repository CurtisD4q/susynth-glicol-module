# Glicol module 0.5.0

> **susynth needs this module to play `.glicol` sets.** susynth comes with no language of its
> own. If you have updated susynth from 1.5.2 or older, your sets play again once you have
> added this.

## Add it

Download `glicol-0.5.0.tar.gz` from this release, then:

```
tar xzf glicol-0.5.0.tar.gz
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

## New since 0.4.2

- **The samples are new sounds.** Glicol's own come from Dirt-Samples, which states no licence
  for them. 53 of the 54 names now play a sound whose maker has put it under CC0 1.0:
  `SAMPLES.md` says whose each is. A set that uses samples sounds different from before, and
  from the same set at glicol.org. `\latibro` is no longer there: what it was is not known, so
  nothing could take its place.
- The 808 names (`\808bd` and the others) play synthesized drums, not recordings of the machine.
- The licence texts of 12 more Rust crates are in `LICENSE-TEXTS.txt`, each from the crate's
  own repository.
- Each build is checked for anything in the download that no list of licences names.
  `licenses/missing.txt` says what is still without an entry: Rust's own library, the C library
  it links, and six crates that only the engine for Glicol 0.13.5 has.

A set that uses no samples plays the same sound as with 0.4.2: of 76 sets rendered with both,
61 are the same sample for sample and the 15 that use samples sound different. Every note is the
same.

## What it is

All of [Glicol](https://glicol.org) for susynth, in one folder:

- **the language**: it reads a set, says what is wrong in it, and answers what the editor asks;
- **the engine** that makes the sound: Glicol 0.13.4, the release glicol.org runs, and 0.13.5
  for a set that asks for it (`// glicol: 0.13.5`);
- **what runs a set's JavaScript** (between `##` and `#`), as glicol.org does;
- **53 samples**, under the names glicol.org gives its own (`sp \808bd`). They are not
  glicol.org's sounds: each is another sound of its kind, under CC0 1.0.

A set with no samples sounds exactly as it did when Glicol was inside susynth. One that uses
samples has the same notes and other sounds.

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

MIT, as Glicol is; Glicol is by Qichao Lan and its other authors. The samples are each under
CC0 1.0: `SAMPLES.md` names the maker of each. One table of
figures in the reader, for sung vowels, is copied from Sonic Pi and is under the Eclipse Public
License 2.0. `THIRD-PARTY.md` says more of it, and lists the Rust crates in the engine.

## Not checked

- Any system but Linux on x86-64. On arm64, under emulation, 24 of the 76 sets were not the
  same to the last sample.
- One set, `glass_circuit`, has been listened to. Nobody has listened to the new samples: they
  were chosen by name, by spectrogram and by measurement.
- The download itself. An archive made the same way was tried before this release was out, and
  susynth took it.
