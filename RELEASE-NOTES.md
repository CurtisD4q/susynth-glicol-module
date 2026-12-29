# Glicol module 0.6.0

> **susynth needs this module to play `.glicol` sets.** susynth comes with no language of its
> own. If you have updated susynth from 1.5.2 or older, your sets play again once you have
> added this.

## Add it

Download `glicol-0.6.0.tar.gz` from this release, then:

```
tar xzf glicol-0.6.0.tar.gz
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

It is about 34 MB (a download of about 8 MB). susynth keeps about 40 MB
more of it compiled for your computer, made the first time it is used, and 75 MB more once a set
with JavaScript is read.

## New since 0.5.0

- **The module brings no samples any more.** Only sounds from Glicol's own source would be put in it, and
  those (`\808bd`, `\guitar` and the rest) come from Dirt-Samples, which states no licence. No other sound stands in
  for one: a set that names one plays, is silent there, and says so (with susynth 2.1.0). `susynth check` still counts it as a mistake. To hear such a set, put a sound of
  your own, called what the set calls it, in susynth's samples folder. Or stay with 0.5.0, which has the old sounds
  and works with susynth 2.1.0 too: download it from
  [its release](https://github.com/CurtisD4q/susynth-glicol-module/releases/tag/v0.5.0), unpack it, and
  `susynth modules add -replace glicol`.
- **25 of the sounds of 0.5.0 are an add-on**, by four makers, each under
  CC0 1.0, now under names of their own. They are not in this download. They are in the repository, in
  [`addons/community-sounds`](https://github.com/CurtisD4q/susynth-glicol-module/tree/main/addons/community-sounds),
  with who made each and how to add them.
- **Four of the starter sets and a preset** played samples and now play Glicol's own drum synths, so they sound different:
  `template-house`, `template-techno`, `template-dnb`, `template-lofi`, and `drums-808`, which is now called
  `drums-beat`. What becomes of one that susynth has put in your
  sets folder already, with susynth 2.1.0: one that you never changed is replaced by its new version. One that you changed stays as
  it is, and its drums are silent. So does one that you mixed or gave a plug-in, and the new one is put beside it, as
  `template-house-2.glicol`, say. An older susynth leaves each as it is.

- **A plan's drums are Glicol's own**, with susynth 2.1.0: `kick` is `bd`, `snare` is `sn`, and `hat`,
  `closed hat` and `open hat` are `hh`, let ring for 0.03 or 0.15 seconds. For any other drum word Glicol has no
  sound of its own. susynth plays a sample of yours by that name, and where there is none it says what to do.
- **`s("word")` where no sample has the word in its name** gives a name that no sample has, so the set plays, silent there, and says so.
  It gave nothing, and the set was refused.
- **A `##...#` block that has code in it and returns nothing** is said to give nothing. It was left out without a word.

A set that uses no samples plays as it did: the engine is the same file as in 0.5.0.

## What it is

All of [Glicol](https://glicol.org) for susynth, in one folder:

- **the language**: it reads a set, says what is wrong in it, and answers what the editor asks;
- **the engine** that makes the sound: Glicol 0.13.4, the release glicol.org runs, and 0.13.5
  for a set that asks for it (`// glicol: 0.13.5`);
- **what runs a set's JavaScript** (between `##` and `#`), as glicol.org does.

A set with no samples sounds exactly as it did when Glicol was inside susynth.

It holds no effects: `// keys through reverb` needs the
[Sonic Pi module](https://github.com/CurtisD4q/susynth-sonicpi-module) as well.

## Which susynth it needs

susynth 2.0.0 or newer: sets play in 2.0.0 to 2.0.3 as in 2.1.0. Version 1.5.2 and older have Glicol
inside them, know no modules, and need nothing from here.

Three things need susynth 2.1.0:

- **A set that names one of glicol.org's samples** plays, silent there. susynth 2.0.3 and older do not play it, and say that the
  glicol module "is not added". It is added: the sample is what is not there.
- **The starter sets** that you have already are brought up to date.
- **A plan's drums** are Glicol's own.

## Is it safe to add?

Its code runs shut in a sandbox inside susynth, with no files and no network. The engine makes
the sound, so unlike the rest it is not stopped if it takes too long. `module.json` gives each
file's SHA-256, and susynth refuses a file that is not the one named there; that does not show
who made the module.

## Licence

MIT, as Glicol is; Glicol is by Qichao Lan and its other authors. One table of
figures in the reader, for sung vowels, is copied from Sonic Pi and is under the Eclipse Public
License 2.0. `THIRD-PARTY.md` says more of it, and lists the Rust crates in the engine.

## Not checked

- Any system but Linux on x86-64. On arm64, under emulation, 24 of the 76 sets were not the
  same to the last sample.
- One set, `glass_circuit`, has been listened to. Nobody has listened to the changed starter sets, or to the
  sounds of the add-on: their levels were measured.
- The download itself. An archive made the same way was tried before this release was out, and
  susynth took it.
