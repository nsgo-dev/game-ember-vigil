<h1 align="center">Ember Vigil</h1>

<p align="center">
  <strong>English</strong> |
  <a href="docs/readme/README.zh-CN.md">简体中文</a>
</p>

<p align="center">
  <a href="https://github.com/nsgo-dev/game-ember-vigil/releases/latest"><img alt="Release" src="https://img.shields.io/github/v/release/nsgo-dev/game-ember-vigil"></a>
  <a href="LICENSE"><img alt="License" src="https://img.shields.io/badge/license-MIT-blue"></a>
</p>

<p align="center">
  <a href="https://nsgo.dev"><img alt="Website" src="https://img.shields.io/badge/Website-nsgo.dev-0969da"></a>
  <a href="https://nsgo.dev/sponsors/"><img alt="Sponsors" src="https://img.shields.io/badge/Sponsors-nsgo.dev-ea4aaa?logo=githubsponsors&logoColor=white"></a>
</p>

<p align="center">
  A twelve-minute survivors-like 2D game: keep the last ember alive in an ash-choked forest, burn the shadows that come for it, and survive until dawn. Built in Go with <a href="https://github.com/nsgo-dev/nsgo">NSGo</a> and <a href="https://github.com/nsgo-dev/nsgo-game">nsgo-dev/nsgo-game</a>.
</p>

<p align="center">
  <img alt="Ember Vigil title screen showing the hooded watcher raising a lantern in the Cinderwood Grove, best records and the Start, Settings and Quit buttons" src="docs/screenshot.jpg" width="760">
</p>

## Features

- One twelve-minute run against a rising tide of shadow creatures, ending with the Hollow King at dawn.
- Six auto-firing weapons, two of them unlocked by feats in a run, and eight passives, each with five levels, chosen from three cards on every level-up.
- Six enemy kinds, the Gloomwarden elite and a three-phase boss.
- Chests from every Gloomwarden that, after a first win, evolve a maxed weapon held with its paired passive, and a collection of the recipes found.
- Stylized 2D animated sprites and hand-painted forest environment in a lantern-lit ash grove.
- Keyboard, gamepad and touch controls, with English and Simplified Chinese interface.
- Embers paid by every run and spent in a shop of small permanent bonuses, including redraws of the level-up cards; embers, records and settings kept between sessions.
- Builds for macOS, Windows, Linux and the web.

Planned work and known gaps are tracked in [GitHub Issues](https://github.com/nsgo-dev/game-ember-vigil/issues).

## Install

Download the game for macOS, Windows or Linux from the [latest release](https://github.com/nsgo-dev/game-ember-vigil/releases/latest), or play the [web version](https://nsgo-dev.github.io/game-ember-vigil/). Installed copies update themselves when a new release comes out. To install with one line:

```sh
curl -fsSL https://github.com/nsgo-dev/game-ember-vigil/releases/latest/download/install.sh | sh    # macOS and Linux
```

```powershell
irm https://github.com/nsgo-dev/game-ember-vigil/releases/latest/download/install.ps1 | iex         # Windows
```

To run it from source, you need Go 1.27 and the toolchain versions pinned in `go.mod`:

```sh
git clone https://github.com/nsgo-dev/game-ember-vigil.git
cd game-ember-vigil
go tool nsgo dev
```

The window opens at 960×540. Run it in a browser or package release artifacts into `dist/` with:

```sh
go tool nsgo dev -target web
go tool nsgo build
```

## Getting started

1. Choose Start on the title screen.
2. Move with WASD, the arrow keys, a gamepad's left stick or the on-screen stick; weapons fire on their own.
3. Gather the embers enemies leave behind, then pick one of three upgrades at each level.
4. Keep the ember burning until 12:00 and defeat the Hollow King.

## Development

Run the tests and the cross-target checks from the repository root:

```sh
go tool nsgo test ./...
go tool nsgo check -target macos,windows,linux,web
```

Read [ARCHITECTURE.md](ARCHITECTURE.md) before changing code, [docs/requirements.md](docs/requirements.md) for the first version's scope, and [docs/meta-progression.md](docs/meta-progression.md) for the progression design. Agents also read [AGENTS.md](AGENTS.md).

Every push to `main` publishes the web version to GitHub Pages through [`pages.yml`](.github/workflows/pages.yml), once the repository's Pages source is GitHub Actions. To release a version, set it as `version` in `nsgo.yaml` and `appVersion` in `game.yaml`, rewrite [CHANGELOG.md](CHANGELOG.md) as a `## [<version>] - <date>` section from the fragments in [`changelog.d/`](changelog.d/README.md) and delete them, and push the tag `v<version>`, such as `v0.1.0`. [`release.yml`](.github/workflows/release.yml) then tests the tagged commit, builds signed packages for macOS, Windows and Linux, and publishes them as a GitHub release with that section as its notes.

## License

Ember Vigil is released under the [MIT License](LICENSE). Placeholder audio uses the `nsgo-dev/nsgo-game` placeholder pack (Placeholder art and sound: NSGo Game contributors, CC0).
