# 🎬🧲🚀 imdb100 🚀🧲🎬

> *"I have seen the future of movie acquisition, and it is 67 lines of Cyrillic."*
> — nobody, ever

## 🤔 WHAT IS THIS

A Go program that:

1. 📥 downloads **gigabytes** of IMDb's official datasets
2. 🧮 re-derives the Top 100 from first principles, because IMDb's website saw us coming and sent a bouncer
3. 🔎 asks two torrent sites very politely about every film
4. 🧲 selects the swarm with the most seeders, like a Darwinian sommelier
5. 🚀 hands the magnet to Transmission, who has never once asked for any of this

It does the work of a human with a browser and fifteen free minutes, but in **67 lines**, **zero dependencies**, and **names you cannot type**.

## 🔤 THE IDENTIFIERS

Go identifiers may be any Unicode letter. Emoji are *not* letters. This was discovered the hard way, which is why there are no emoji variables and a small amount of grief.

| Symbol | Means | Why |
|---|---|---|
| `Ж` | HTTP request | Looks like a bug on its back |
| `𝓙` | JSON decoder | Fancy |
| `ν` | title normalizer | Greek, for the philosophical depth |
| `ᛏ` | gzipped TSV streamer | Runic. Tyr, god of war and TSV files |
| `ʂ` | magnet finder | A retroflex sibilant, as one does |
| `ʐ` | Transmission poster | Its voiced cousin |
| `ς` | the Transmission result | Final sigma. Final. Get it. |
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
| `-t` | Transmission RPC URL | `http://localhost:9091/transmission/rpc` |
| `-u` | `user:pass` | *(none)* |

Env vars `YTS` and `BAY` swap the mirrors, for when the internet has changed its mind again.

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

Do whatever you want. The compiler already has.

---

*Made with 🧠, 🍺, and a deeply unnecessary amount of Unicode.*
