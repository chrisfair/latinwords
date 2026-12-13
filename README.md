# latinwords

A Go implementation of William Whitaker's WORDS that reads his original public-domain source files (`DICTLINE.GEN`, `INFLECTS.LAT`, `ADDONS.LAT`, `UNIQUES.LAT`) and outputs plain-English grammatical descriptions, full noun/adjective/pronoun declensions, full verb conjugations, and word-for-word Latin paragraph translations.

Includes both a CLI (`latinwords`) and a Wails v2 desktop GUI (`latinwords-gui`) backed by the same Go engine.

## Features

- **Full Whitaker dataset embedded:** 39,335 dictionary entries, 1,797 inflection rules, 79 unique irregular forms, enclitics (`-que`, `-ne`, `-ve`, `-cum`), prefixes, and suffixes. Can also load external data via `whitaker.LoadDir`.
- **Plain-English grammar:** Decodes Latin forms into readable descriptions (declension/conjugation, case with grammatical role, tense, voice, mood, person/pronoun) while keeping optional `--raw` Whitaker codes.
- **Full paradigms on demand:** Declines 1st–5th declension nouns, 1st/2nd and 3rd declension adjectives (Masculine, Feminine, Neuter), and pronouns; conjugates 1st–4th conjugation verbs, deponents, compound perfect passives, and `sum/esse` across all tenses, moods, and voices with short usage notes.
- **Paragraph translation:** Tokenizes whole Latin paragraphs preserving punctuation and produces an approximate word-for-word English rendering plus an interactive interlinear breakdown.

## Build & Test

Managed with [mise](https://mise.jdx.dev/) and `make`:

```bash
# Run vet, race tests with >=95% coverage gate, CLI build, and Wails GUI build
make check
# or
mise run check
```

## CLI Usage

```bash
latinwords lookup sanctificetur
latinwords lookup --raw --json panem
latinwords paradigm dominus
latinwords paradigm --gender ALL magnus
latinwords paradigm --tense PRES --mood SUB --voice PASSIVE sanctificetur
latinwords translate --interlinear "In principio creavit Deus caelum et terram."
latinwords stats
latinwords repl
```

## Desktop GUI

```bash
latinwords-gui
```

## Arch Linux (AUR)

```bash
yay -S latinwords
```

## Snap

Snap packaging lives in `snap/snapcraft.yaml` (core24) with automated builds in `.github/workflows/snap.yml`:

```bash
snap install latinwords
latinwords lookup sanctificetur
latinwords.gui
```

## Flatpak

Flatpak packaging (`io.github.chrisfair.LatinWords`) lives in `packaging/flatpak/` with automated `.flatpak` bundle builds in `.github/workflows/flatpak.yml`:

```bash
flatpak install --user latinwords.flatpak
flatpak run io.github.chrisfair.LatinWords
```

## License

Go and frontend source code are released under the MIT License (see `LICENSE`).
William Whitaker's WORDS source data in `data/` (`DICTLINE.GEN`, `INFLECTS.LAT`, `ADDONS.LAT`, `UNIQUES.LAT`) is in the Public Domain.
