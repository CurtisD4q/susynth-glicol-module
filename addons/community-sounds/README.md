# Community sounds: an add-on

32 sounds by 6 makers outside Glicol and susynth. **They are not Glicol's sounds**, they are not in the
module or in its download, and nothing adds them by itself. Each maker has put theirs under
[CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/) (its text is in `CC0-1.0.txt`):

- Bernard Gray: 2
- Billy Messenger: 4
- Roberto, for FreePats: 8
- The Motion Monkey: 6
- Versilian Studios LLC: 11
- Zach Lannes: 1

## Add them

Copy the files in `sounds/` (the files, not the folder) into susynth's samples folder. Settings shows
where that is; on Linux it is `~/.local/share/susynth/samples` unless you have chosen another.

```sh
git clone https://github.com/CurtisD4q/susynth-glicol-module
mkdir -p ~/.local/share/susynth/samples
cp susynth-glicol-module/addons/community-sounds/sounds/*.flac ~/.local/share/susynth/samples/
```

Then start susynth again, and a set plays each by its name below:

```
beat: seq 60 _ 60 _ >> sp \kickmess_deep_4 >> mul 0.6
```

To take one away, delete its file. No name here is one that glicol.org or Sonic Pi has for a sample of its
own, so none of these plays in the place of another sound.

## What they are

This page is written by `go run .` from `samples.tsv`; do not change it by hand. It is a list of what the
sources say, and is not legal advice. The words between quotation marks are the source's own.

| Name | What it is | Seconds | Its maker | From the file | Licence | In the source's words | What was done to it |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `bell_tree` | one bell of a bell tree | 4.67 | Versilian Studios LLC | [BellTree_Hit_D5_rr1_Mid.wav](https://github.com/sgossner/VCSL/blob/7f9e4b50cf48d03092cbcb8091c77bc67cd81409/Idiophones/Struck%20Idiophones/Bell%20Tree/Individual/BellTree_Hit_D5_rr1_Mid.wav) | CC0-1.0 | [“This collection is under a Creative Commons 0 license”](https://github.com/sgossner/VCSL/blob/7f9e4b50cf48d03092cbcb8091c77bc67cd81409/README.md) | the first 9 ms left out, its level × 49.42 (+33.9 dB) |
| `brake_drum` | a car's brake drum, struck | 1.65 | Versilian Studios LLC | [BrakeDrum1_YarnM_v3_rr1_Mid.wav](https://github.com/sgossner/VCSL/blob/7f9e4b50cf48d03092cbcb8091c77bc67cd81409/Idiophones/Struck%20Idiophones/Brake%20Drum/BrakeDrum1_YarnM_v3_rr1_Mid.wav) | CC0-1.0 | [“This collection is under a Creative Commons 0 license”](https://github.com/sgossner/VCSL/blob/7f9e4b50cf48d03092cbcb8091c77bc67cd81409/README.md) | the first 8 ms left out, its level × 3.32 (+10.4 dB) |
| `cowbell` | a cowbell | 0.93 | Versilian Studios LLC | [Cowbell1_Normal_v3_rr1_Mid.wav](https://github.com/sgossner/VCSL/blob/7f9e4b50cf48d03092cbcb8091c77bc67cd81409/Idiophones/Struck%20Idiophones/Cowbells/Cowbell1_Normal_v3_rr1_Mid.wav) | CC0-1.0 | [“This collection is under a Creative Commons 0 license”](https://github.com/sgossner/VCSL/blob/7f9e4b50cf48d03092cbcb8091c77bc67cd81409/README.md) | the first 7 ms left out, its level × 1.50 (+3.5 dB) |
| `cowbell_hit` | a cowbell, struck | 1.15 | Versilian Studios LLC | [Cowbell1_Hit_v3_rr1_Mid.wav](https://github.com/sgossner/VCSL/blob/7f9e4b50cf48d03092cbcb8091c77bc67cd81409/Idiophones/Struck%20Idiophones/Cowbells/Cowbell1_Hit_v3_rr1_Mid.wav) | CC0-1.0 | [“This collection is under a Creative Commons 0 license”](https://github.com/sgossner/VCSL/blob/7f9e4b50cf48d03092cbcb8091c77bc67cd81409/README.md) | the first 8 ms left out, its level × 7.43 (+17.4 dB) |
| `fretless_bass_c2` | a palm-muted note on a fretless bass guitar, C2 | 1.50 | Bernard Gray | [06_c2_palm_mute.wav](https://github.com/cleary/samples-flbass/blob/f0c5f4ee19c2825060a5d5bfda9508f601e81b20/06_c2_palm_mute.wav) | CC0-1.0 | [“"license": "CC0"”](https://github.com/cleary/samples-flbass/blob/f0c5f4ee19c2825060a5d5bfda9508f601e81b20/flbass.cleanmeta) | its level × 1.00 (-0.0 dB) |
| `fretless_bass_c3` | a palm-muted note on a fretless bass guitar, C3 | 1.50 | Bernard Gray | [13_c3_palm_mute.wav](https://github.com/cleary/samples-flbass/blob/f0c5f4ee19c2825060a5d5bfda9508f601e81b20/13_c3_palm_mute.wav) | CC0-1.0 | [“"license": "CC0"”](https://github.com/cleary/samples-flbass/blob/f0c5f4ee19c2825060a5d5bfda9508f601e81b20/flbass.cleanmeta) | its level × 1.00 (-0.0 dB) |
| `hihat_loose` | a hi-hat, half open, struck | 2.76 | Versilian Studios LLC | [HiHat_HitLoose_rr1_Mid.wav](https://github.com/sgossner/VCSL/blob/7f9e4b50cf48d03092cbcb8091c77bc67cd81409/Idiophones/Struck%20Idiophones/Hi-Hat%20Cymbal/HiHat_HitLoose_rr1_Mid.wav) | CC0-1.0 | [“This collection is under a Creative Commons 0 license”](https://github.com/sgossner/VCSL/blob/7f9e4b50cf48d03092cbcb8091c77bc67cd81409/README.md) | the first 6 ms left out, its level × 2.13 (+6.6 dB) |
| `kickmess_deep_4` | a synthesized bass drum, low | 0.31 | Billy Messenger | [Kickmess Deep 4.wav](https://github.com/BillyDM/meadowlark-factory-library/blob/9e99c929508cd6c59bffd8cd953525b712bf9af1/Drums%20-%20One%20Shot/Kicks/Deep/Kickmess%20Deep%204.wav) | CC0-1.0 | [“All samples and presets found in this repo are licensed under the Creative Commons Zero (CC0) license”](https://github.com/BillyDM/meadowlark-factory-library/blob/9e99c929508cd6c59bffd8cd953525b712bf9af1/README.md) | its level × 1.05 (+0.4 dB) |
| `kickmess_deep_6` | a synthesized bass drum, low | 0.19 | Billy Messenger | [Kickmess Deep 6.wav](https://github.com/BillyDM/meadowlark-factory-library/blob/9e99c929508cd6c59bffd8cd953525b712bf9af1/Drums%20-%20One%20Shot/Kicks/Deep/Kickmess%20Deep%206.wav) | CC0-1.0 | [“All samples and presets found in this repo are licensed under the Creative Commons Zero (CC0) license”](https://github.com/BillyDM/meadowlark-factory-library/blob/9e99c929508cd6c59bffd8cd953525b712bf9af1/README.md) | its level × 1.05 (+0.4 dB) |
| `kickmess_distorted_1` | a synthesized bass drum, distorted | 0.47 | Billy Messenger | [Kickmess Distorted 1.wav](https://github.com/BillyDM/meadowlark-factory-library/blob/9e99c929508cd6c59bffd8cd953525b712bf9af1/Drums%20-%20One%20Shot/Kicks/Distorted/Kickmess%20Distorted%201.wav) | CC0-1.0 | [“All samples and presets found in this repo are licensed under the Creative Commons Zero (CC0) license”](https://github.com/BillyDM/meadowlark-factory-library/blob/9e99c929508cd6c59bffd8cd953525b712bf9af1/README.md) | its level × 1.29 (+2.2 dB) |
| `kickmess_snappy_7` | a synthesized bass drum with a click | 0.19 | Billy Messenger | [Kickmess Snappy 7.wav](https://github.com/BillyDM/meadowlark-factory-library/blob/9e99c929508cd6c59bffd8cd953525b712bf9af1/Drums%20-%20One%20Shot/Kicks/Snappy/Kickmess%20Snappy%207.wav) | CC0-1.0 | [“All samples and presets found in this repo are licensed under the Creative Commons Zero (CC0) license”](https://github.com/BillyDM/meadowlark-factory-library/blob/9e99c929508cd6c59bffd8cd953525b712bf9af1/README.md) | its level × 1.25 (+1.9 dB) |
| `retro_attack_9` | a shout from a game, higher | 0.23 | The Motion Monkey | [Attack9.wav](https://github.com/lavenderdotpet/CC0-Public-Domain-Sounds/blob/f2b6264f9ab89fabc266914c3654685d68c5a39b/MMRetroArcadeSoundsPack1_0_5/Vocal/wav/Attack9.wav) | CC0-1.0 | [“The Motion Monkey has waived all copyright and related or neighboring rights”](https://www.themotionmonkey.co.uk/free-resources/retro-arcade-sounds/) | the first 7 ms left out, its level × 1.24 (+1.9 dB) |
| `retro_get_ready_2` | a game's voice: “get ready”, by its file's name | 1.04 | The Motion Monkey | [GetReady2.wav](https://github.com/lavenderdotpet/CC0-Public-Domain-Sounds/blob/f2b6264f9ab89fabc266914c3654685d68c5a39b/MMRetroArcadeSoundsPack1_0_5/Speech/wav/GetReady2.wav) | CC0-1.0 | [“The Motion Monkey has waived all copyright and related or neighboring rights”](https://www.themotionmonkey.co.uk/free-resources/retro-arcade-sounds/) | the first 4 ms left out, its level × 1.09 (+0.7 dB) |
| `retro_hit_10` | a shout from a game, low | 0.37 | The Motion Monkey | [Hit10.wav](https://github.com/lavenderdotpet/CC0-Public-Domain-Sounds/blob/f2b6264f9ab89fabc266914c3654685d68c5a39b/MMRetroArcadeSoundsPack1_0_5/Vocal/wav/Hit10.wav) | CC0-1.0 | [“The Motion Monkey has waived all copyright and related or neighboring rights”](https://www.themotionmonkey.co.uk/free-resources/retro-arcade-sounds/) | its level × 1.27 (+2.1 dB) |
| `retro_impact_19` | a game's impact: a burst of noise | 0.37 | The Motion Monkey | [Impact19.wav](https://github.com/lavenderdotpet/CC0-Public-Domain-Sounds/blob/f2b6264f9ab89fabc266914c3654685d68c5a39b/MMRetroArcadeSoundsPack1_0_5/Impact/wav/Impact19.wav) | CC0-1.0 | [“The Motion Monkey has waived all copyright and related or neighboring rights”](https://www.themotionmonkey.co.uk/free-resources/retro-arcade-sounds/) | its level × 1.26 (+2.0 dB) |
| `retro_old_school_38` | a game's electronic buzz | 0.39 | The Motion Monkey | [OldSchool38.wav](https://github.com/lavenderdotpet/CC0-Public-Domain-Sounds/blob/f2b6264f9ab89fabc266914c3654685d68c5a39b/MMRetroArcadeSoundsPack1_0_5/Misc/wav/OldSchool38.wav) | CC0-1.0 | [“The Motion Monkey has waived all copyright and related or neighboring rights”](https://www.themotionmonkey.co.uk/free-resources/retro-arcade-sounds/) | the first 10 ms left out, its level × 1.16 (+1.3 dB) |
| `retro_swipe_14` | a swipe through the air, from a game | 0.96 | The Motion Monkey | [Swipe14.wav](https://github.com/lavenderdotpet/CC0-Public-Domain-Sounds/blob/f2b6264f9ab89fabc266914c3654685d68c5a39b/MMRetroArcadeSoundsPack1_0_5/Misc/wav/Swipe14.wav) | CC0-1.0 | [“The Motion Monkey has waived all copyright and related or neighboring rights”](https://www.themotionmonkey.co.uk/free-resources/retro-arcade-sounds/) | the first 19 ms left out, its level × 1.10 (+0.9 dB) |
| `snare_mp` | a snare drum, struck neither softly nor hard | 0.48 | Versilian Studios LLC | [snare1_mp_rr1.wav](https://github.com/sgossner/VCSL/blob/7f9e4b50cf48d03092cbcb8091c77bc67cd81409/Membranophones/Struck%20Membranophones/Legacy%20Snares/drum1/snare1_mp_rr1.wav) | CC0-1.0 | [“This collection is under a Creative Commons 0 license”](https://github.com/sgossner/VCSL/blob/7f9e4b50cf48d03092cbcb8091c77bc67cd81409/README.md) | the first 30 ms left out, its level × 4.00 (+12.0 dB) |
| `snare_rimshot` | a snare drum, struck on its rim | 0.55 | Versilian Studios LLC | [snare1_rimshot_f.wav](https://github.com/sgossner/VCSL/blob/7f9e4b50cf48d03092cbcb8091c77bc67cd81409/Membranophones/Struck%20Membranophones/Legacy%20Snares/drum1/snare1_rimshot_f.wav) | CC0-1.0 | [“This collection is under a Creative Commons 0 license”](https://github.com/sgossner/VCSL/blob/7f9e4b50cf48d03092cbcb8091c77bc67cd81409/README.md) | the first 24 ms left out, its level × 1.72 (+4.7 dB) |
| `spanish_guitar_c3` | a string of a Spanish guitar, C3 | 13.74 | Roberto, for FreePats | [C2.flac](https://github.com/freepats/spanish-classical-guitar/blob/6f4eb1b092acc88f5448cea1a0001bd07b971af8/samples/C2.flac) | CC0-1.0 | [“Published under the terms of Creative Commons CC0 public domain dedication”](https://github.com/freepats/spanish-classical-guitar/blob/6f4eb1b092acc88f5448cea1a0001bd07b971af8/README.md) | its level × 0.90 (-0.9 dB) |
| `suspended_cymbal` | a hanging cymbal, struck with a stick | 6.88 | Versilian Studios LLC | [susCymb1_hit_stick_f1.wav](https://github.com/sgossner/VCSL/blob/7f9e4b50cf48d03092cbcb8091c77bc67cd81409/Idiophones/Struck%20Idiophones/Suspended%20Cymbal%201/susCymb1_hit_stick_f1.wav) | CC0-1.0 | [“This collection is under a Creative Commons 0 license”](https://github.com/sgossner/VCSL/blob/7f9e4b50cf48d03092cbcb8091c77bc67cd81409/README.md) | its level × 5.51 (+14.8 dB) |
| `synth_bass_c3` | a synthesizer's bass note, C3 | 5.73 | Roberto, for FreePats | [C2.flac](https://github.com/freepats/synth-bass-1/blob/17095d4d23e960b0566489dc506cc858e3b50e0b/samples/C2.flac) | CC0-1.0 | [“Published under the terms of Creative Commons CC0 public domain dedication”](https://github.com/freepats/synth-bass-1/blob/17095d4d23e960b0566489dc506cc858e3b50e0b/README.txt) | its level × 0.89 (-1.0 dB) |
| `synth_clap` | a synthesized hand clap | 0.85 | Roberto, for FreePats | [Clap01.flac](https://github.com/freepats/synthesizer-percussion/blob/39bbabce8e0e10aa259d5d94fca329f668733185/samples/Clap01.flac) | CC0-1.0 | [“Published under the terms of Creative Commons CC0 public domain dedication”](https://github.com/freepats/synthesizer-percussion/blob/39bbabce8e0e10aa259d5d94fca329f668733185/README.md) | its level × 0.89 (-1.0 dB) |
| `synth_closed_hihat` | a synthesized closed hi-hat | 0.18 | Roberto, for FreePats | [ClosedHiHat01-01.flac](https://github.com/freepats/synthesizer-percussion/blob/39bbabce8e0e10aa259d5d94fca329f668733185/samples/ClosedHiHat01-01.flac) | CC0-1.0 | [“Published under the terms of Creative Commons CC0 public domain dedication”](https://github.com/freepats/synthesizer-percussion/blob/39bbabce8e0e10aa259d5d94fca329f668733185/README.md) | its level × 0.94 (-0.5 dB) |
| `synth_high_tom` | a synthesized high tom | 0.54 | Roberto, for FreePats | [HighTom02-01.flac](https://github.com/freepats/synthesizer-percussion/blob/39bbabce8e0e10aa259d5d94fca329f668733185/samples/HighTom02-01.flac) | CC0-1.0 | [“Published under the terms of Creative Commons CC0 public domain dedication”](https://github.com/freepats/synthesizer-percussion/blob/39bbabce8e0e10aa259d5d94fca329f668733185/README.md) | its level × 0.89 (-1.0 dB) |
| `synth_low_tom` | a synthesized low tom | 0.53 | Roberto, for FreePats | [LowTom02-01.flac](https://github.com/freepats/synthesizer-percussion/blob/39bbabce8e0e10aa259d5d94fca329f668733185/samples/LowTom02-01.flac) | CC0-1.0 | [“Published under the terms of Creative Commons CC0 public domain dedication”](https://github.com/freepats/synthesizer-percussion/blob/39bbabce8e0e10aa259d5d94fca329f668733185/README.md) | its level × 0.89 (-1.0 dB) |
| `synth_open_hihat` | a synthesized open hi-hat | 0.41 | Roberto, for FreePats | [OpenHiHat02-01.flac](https://github.com/freepats/synthesizer-percussion/blob/39bbabce8e0e10aa259d5d94fca329f668733185/samples/OpenHiHat02-01.flac) | CC0-1.0 | [“Published under the terms of Creative Commons CC0 public domain dedication”](https://github.com/freepats/synthesizer-percussion/blob/39bbabce8e0e10aa259d5d94fca329f668733185/README.md) | its level × 0.89 (-1.0 dB) |
| `synth_snare` | a synthesized snare drum | 0.22 | Roberto, for FreePats | [Snare09.flac](https://github.com/freepats/synthesizer-percussion/blob/39bbabce8e0e10aa259d5d94fca329f668733185/samples/Snare09.flac) | CC0-1.0 | [“Published under the terms of Creative Commons CC0 public domain dedication”](https://github.com/freepats/synthesizer-percussion/blob/39bbabce8e0e10aa259d5d94fca329f668733185/README.md) | its level × 0.89 (-1.0 dB) |
| `tenor_sax_c4` | one note on a tenor saxophone, C4 | 5.81 | Versilian Studios LLC | [BrettTenor_Vib_Main_C4_var2.wav](https://github.com/sgossner/VCSL/blob/7f9e4b50cf48d03092cbcb8091c77bc67cd81409/Aerophones/Reed%20Aerophones/Tenor%20Saxophone/Vibrato/BrettTenor_Vib_Main_C4_var2.wav) | CC0-1.0 | [“This collection is under a Creative Commons 0 license”](https://github.com/sgossner/VCSL/blob/7f9e4b50cf48d03092cbcb8091c77bc67cd81409/README.md) | the first 10 ms left out, its level × 6.38 (+16.1 dB) |
| `tubular_glockenspiel_loud` | one bar of a tubular glockenspiel, struck hard | 3.81 | Versilian Studios LLC | [B0_loud1.wav](https://github.com/sgossner/VCSL/blob/7f9e4b50cf48d03092cbcb8091c77bc67cd81409/Idiophones/Struck%20Idiophones/Tubular%20Glockenspiel/B0_loud1.wav) | CC0-1.0 | [“This collection is under a Creative Commons 0 license”](https://github.com/sgossner/VCSL/blob/7f9e4b50cf48d03092cbcb8091c77bc67cd81409/README.md) | its level × 1.82 (+5.2 dB) |
| `tubular_glockenspiel_soft` | one bar of a tubular glockenspiel, struck softly | 1.01 | Versilian Studios LLC | [A1_quiet1.wav](https://github.com/sgossner/VCSL/blob/7f9e4b50cf48d03092cbcb8091c77bc67cd81409/Idiophones/Struck%20Idiophones/Tubular%20Glockenspiel/A1_quiet1.wav) | CC0-1.0 | [“This collection is under a Creative Commons 0 license”](https://github.com/sgossner/VCSL/blob/7f9e4b50cf48d03092cbcb8091c77bc67cd81409/README.md) | its level × 7.63 (+17.6 dB) |
| `wave_stab` | a synthesizer stab, quickly shaking | 0.26 | Zach Lannes | [1.wav](https://github.com/lannzach/sounds-wavestab/blob/d3cfdf1d11afd5984be13a5f027cd970a6b21373/wavestab/1.wav) | CC0-1.0 | [“"license": "CC0"”](https://github.com/lannzach/sounds-wavestab/blob/d3cfdf1d11afd5984be13a5f027cd970a6b21373/wavestab.cleanmeta) | its level × 0.91 (-0.9 dB) |

Every sound is the maker's from where it begins to its end, at the maker's pitch, with its loudest moment put
at 1 dB below the most a file can hold, and written as FLAC at 16 bits.

## The sources

- **The Versilian Community Sample Library** (https://github.com/sgossner/VCSL), by Versilian Studios LLC.
- **FreePats** (https://github.com/freepats): its synthesizer percussion, its Synth Bass 1 and its Spanish
  classical guitar, made by Roberto.
- **samples-flbass** by Bernard Gray and **sounds-wavestab** by Zach Lannes, of the Clean-Samples list
  (https://github.com/tidalcycles/Clean-Samples).
- **The Meadowlark factory library**'s bass drums, which its maker, Billy Messenger, made with Kickmess.
- **The Motion Monkey**'s Free Retro Arcade Sounds Pack 1.0.5. Its maker's own page
  (https://www.themotionmonkey.co.uk/free-resources/retro-arcade-sounds/), read on 27 December 2026, says
  that the pack is made by them and is “now under CC0”, and offers the same version. The files here are from a
  copy of the pack at https://github.com/lavenderdotpet/CC0-Public-Domain-Sounds, with the maker's README.
  The owner of this repository downloaded the maker's own pack that day (`MMRetroArcadeSoundsPack1_0_5.zip`, SHA-256
  `260da5677294af545815ee998f311ad25c37b6d6ad0105c55e26cc34e9aaac8e`), and the six files here are the
  same as in it, byte for byte.

`from/` has the files as their sources give them, and the table has the SHA-256 of each.

## Looked at and not taken

- **sounds-tr808-fischer**, of the Clean-Samples list. It is marked CC0 by those who packed it. Its maker's
  own text, of 1994, says the samples are “absolutely free” and names no licence, and nothing found says that
  he put them under one.
- **sounds-Dirty**: its own notes call its licence an interpretation.
- **samples-cello-plucked**: marked CC0 by the one who packed it, who is not the one who played it.
- **Ben Burnes's Small Can pack**. A copy of the pack has a README that says CC0, but the maker's own page
  for it (https://ben-burnes.gumroad.com/l/MicroPacks), read on 27 December 2026, states no licence.
- **uzu-drumkit**: under the Unlicense as a whole, with parts by several makers.
- **sampled** (https://github.com/oramics/sampled): “Public Domain” is its own word for drum machines
  recorded by others.

## Not checked

- Nobody has listened to these. They were chosen by what their makers call them, by their pictures
  (spectrograms) and by measurement. What the voices say is from their files' names.
- The makers were not asked. What is here is what their pages and files say.

## Change them

Put a file in `from/`, write its row in `samples.tsv`, and run `go run .`. A row without a maker, a licence, its
words or a link is refused, and so is a licence other than CC0 1.0.
