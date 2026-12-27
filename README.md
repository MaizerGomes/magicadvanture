# <img src="logo.svg" width="48"> Magic Adventure

A terminal RPG built in Go, created by Dante Gomes. It runs offline and in English or Portuguese.

[![Release](https://img.shields.io/github/v/release/MaizerGomes/magicadvanture)](https://github.com/MaizerGomes/magicadvanture/releases)
[![Platform](https://img.shields.io/badge/platform-macOS%20%7C%20Linux%20%7C%20Windows-blue)](https://github.com/MaizerGomes/magicadvanture/releases)
[![License](https://img.shields.io/badge/license-MIT-green)](LICENSE)

---

## Features

### Core Gameplay
- **5 Character Slots** — Save progress in separate slots, perfect for trying different builds
- **Open World** — Explore 15+ unique locations: village, forest, river, harbor, lighthouse, tide caves, old ruins, moonwell, observatory, desert, arctic, sage hut, glitch zones, and more
- **Turn-Based Combat** — Strategic battles with health bars, damage calculation, and combat status effects
- **Progressive Leveling** — Earn XP, gold, and skill points to strengthen your hero

### Learning and Guidance
- **Quizzes that adapt** — a built-in question bank that gets harder as you improve and brings back what you missed
- **Guide** — a "what should I do next?" hint, a quest journal and a world map

### Online
- **Who is around**, a few ready-made phrases to say (no free typing), and a weekly quiz leaderboard
- **Wise Man** — AI hints with no setup; you can still use your own Gemini or Cloudflare key
- No accounts, and no passwords or keys inside the game. Set `MAGIC_ADVENTURE_SERVER=off` to play fully offline.

---

**Family code.** Under *Chat*, choose *Family code* to make or type an 8-character code. Players with the same code, here or in the mobile game, see only each other and hear each other's ready-made phrases from anywhere. Deploy `server/` before releasing a client that has it.

## Quick Install

```bash
# macOS / Linux
brew tap MaizerGomes/magicadvanture
brew install magicadventure
```

Or [download a binary](https://github.com/MaizerGomes/magicadvanture/releases) directly.

---

## Run It

```bash
# From source
go run .

# Or run the installed binary
magicadventure
```

Characters are saved in your user config folder (or in `./magicadventure.db` if one already exists there).

---

## Configuration

| Variable | Description | Default |
|----------|-------------|---------|
| `MAGIC_ADVENTURE_DB_PATH` | Path to the save file | user config folder |
| `MAGIC_ADVENTURE_SERVER` | Online service address, or `off` | the public service |
| `WISEMAN_AI_PROVIDER` | Your own AI provider: `gemini`, `cloudflare`, `legacy` | - |
| `WISEMAN_AI_KEY` | API key for your own provider | - |

The online service is a small Cloudflare Worker in [`server/`](server/): `npx wrangler dev` to run it, `./test.sh` to check it, `npx wrangler deploy` to publish it.

---

## Build from Source

```bash
# Clone and build
git clone https://github.com/MaizerGomes/magicadvanture.git
cd magicadvanture
go build -o magicadventure .

# Cross-compile
GOOS=darwin GOARCH=arm64 go build -o magicadventure-mac-arm .
GOOS=darwin GOARCH=amd64 go build -o magicadventure-mac-64 .
GOOS=linux GOARCH=amd64 go build -o magicadventure-linux64 .
GOOS=windows GOARCH=amd64 go build -o magicadventure.exe .
```

---

## Game Guide

### Progression
1. **Village** — Start your journey, visit the shop and the garden
2. **Forest** — Gather resources, fight initial enemies
3. **River & Harbor** — Access water-based content and trading
4. **Lighthouse & Tide Caves** —Mid-game challenges
5. **Moonwell & Observatory** — Magic and star lore
6. **Desert & Arctic** — End-game biomes with unique rewards
7. **Dragon's Peak** — Final boss encounter

### Side Quests
- **Triptych Blessing** — Collect the Ruins Token, Moon Charm, and Star Map
- **Sage Hut** — Turn in collected items for bonuses

### Tips
- Save often (the game auto-saves after each room)
- Open the Guide when you are stuck
- Visit the Wise Man to ask him a question

---

## Contributing

Contributions welcome! Open an issue or submit a PR.

---

## License

MIT — See [LICENSE](LICENSE) for details.

---

<p align="center">
  <sub>Created by Dante Gomes with assistance from Gemini and Codex</sub>
</p>