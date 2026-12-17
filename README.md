# 🎬🧲🚀 imdb100 🚀🧲🎬

[![CI](https://github.com/spbkaizo/imdb100/actions/workflows/ci.yml/badge.svg)](https://github.com/spbkaizo/imdb100/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/spbkaizo/imdb100?include_prereleases&sort=semver)](https://github.com/spbkaizo/imdb100/releases)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Go](https://img.shields.io/github/go-mod/go-version/spbkaizo/imdb100)](go.mod)
[![Code size](https://img.shields.io/github/languages/code-size/spbkaizo/imdb100?label=code%20size&color=success)](main.go)
![SLOC](https://img.shields.io/badge/SLOC-27-brightgreen)
![Under 3KB](https://img.shields.io/badge/size-%3C3%20KB-brightgreen)
![Dependencies](https://img.shields.io/badge/dependencies-0-brightgreen)
![Readability](https://img.shields.io/badge/readability-0%25-red)
![Emoji identifiers](https://img.shields.io/badge/emoji%20identifiers-illegal-orange)

```
╔══════════════════════════════════════════════╗
║   27 LINES   ·   2,853 BYTES   ·   0 DEPS    ║
║   LESS THAN 3 KILOBYTES. THE WHOLE THING.    ║
╚══════════════════════════════════════════════╝
```

# 🚨 UNDER 3 KB. 🚨 27 SLOC. 🚨

**That is not a typo.** The entire program, scraper, ranker, two torrent sites, and Transmission client, fits in **fewer bytes than this README's header**. It is smaller than a favicon. It is smaller than most `.gitignore` files. It is *much* smaller than the JPEG of a single film poster, which is the thing it downloads.

| | |
|---|---|
| 📏 **Source lines** | **27** |
| ⚖️ **Source size** | **2,853 bytes** (`wc -c main.go`) |
| 📦 **Dependencies** | **0** (stdlib only) |
| 🧑‍💻 **Files that matter** | **1** |
| 🔤 **Readable variable names** | **0** |

Verify it yourself, we'll wait: `wc -lc main.go`

🛡️ **CI enforces it.** A `size-gate` job fails the build if `main.go` reaches 3,000 bytes or 33 lines. Bloat does not pass.

📦 **Releases:** tag `vX.Y.Z` and GitHub Actions + GoReleaser build binaries for darwin, linux, windows and freebsd (amd64, arm64), with checksums.

> *"I have seen the future of movie acquisition, and it is 27 lines of Cyrillic."*
> — nobody, ever

## 🤔 WHAT IS THIS

A Go program that:

1. 📥 downloads **gigabytes** of IMDb's official datasets
2. 🧮 re-derives the Top 100 from first principles, because IMDb's website saw us coming and sent a bouncer
3. 🔎 asks two torrent sites very politely about every film
4. 🧲 selects the swarm with the most seeders, like a Darwinian sommelier
5. 🚀 hands the magnet to Transmission, who has never once asked for any of this

It does the work of a human with a browser and fifteen free minutes, but in **27 lines**, **under 3 KB**, **zero dependencies**, and **names you cannot type**.

## 🔤 THE IDENTIFIERS

Go identifiers may be any Unicode letter. Emoji are *not* letters. This was discovered the hard way, which is why there are no emoji variables and a small amount of grief.

| Symbol | Means | Why |
|---|---|---|
| `𝓙` | HTTP GET + JSON decoder | Fancy |
| `ν` | title normalizer | Greek, for the philosophical depth |
| `ᛏ` | gzipped TSV streamer | Runic. Tyr, god of war and TSV files |
| `𝓜` | the magnet prefix | Because magnets |
| `ς` | the verdict for each film | Final sigma. Final. Get it. |
| `🧲 🚀 💀 🔥` | **string literals only** | Allowed to exist, not to be named |

## 🛠️ INSTALL

```sh
go install github.com/spbkaizo/imdb100@latest   # or just: go run .
```

You need Go. You do not need a reason.

## 🎮 USAGE

```sh
go run . -r 1080p -s "bluray x265"
```

| Flag | Does | Default |
|---|---|---|
| `-r` | resolution (`720p`, `1080p`, `2160p`) | `1080p` |
| `-s` | extra spec words, all must match | *(none)* |
| `-n` | how many films | `100` |
| `-d` | dry run: print magnets, touch nothing | off |
| `-t` | Transmission RPC URL (`http://user:pass@host:9091/transmission/rpc` for auth) | `http://localhost:9091/transmission/rpc` |

## 📺 OUTPUT KEY

| | |
|---|---|
| 🧲 | magnet found (dry run) |
| 🚀 | Transmission said yes |
| 💀 | no magnet. The film is dead to us |
| 🔥 | Transmission said no. It is on fire |

## 🧠 HOW THE TOP 100 IS MADE

`weighted = v/(v+25000)·R + 25000/(v+25000)·C`

`v` is votes, `R` is rating, `C` is the mean rating of everything. This pulls films with few votes toward average, which is mathematics's way of saying "nice try, your cousin's student film." We then sort. This is the whole algorithm. It took a day of my life to learn it was one line.

## 🧱 KNOWN LIMITATIONS

- 🎭 Not literally IMDb's chart. IMDb won't tell us its exact method and we are not going to make them.
- 🏴‍☠️ `-s bluray` on a film with only WEB releases gets a 💀. The film has been judged.
- 🕸️ `yts.mx` may or may not exist today. The code shrugs and moves on.
- 🧼 `gofmt` would weep. Do not run `gofmt -w`. It is art.
- 🧑‍⚖️ Only download what you have the right to. Magnet links are just numbers. What you do with the numbers is on you.

## 📜 LICENSE

MIT. Do whatever you want, within reason. The compiler already has, without.

---

*Made with 🧠, 🍺, and a deeply unnecessary amount of Unicode.*
