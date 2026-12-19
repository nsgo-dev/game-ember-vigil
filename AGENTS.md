# Ember Vigil

A twelve-minute survivors-like 2D game in Go with NSGo and nsgo-dev/nsgo-game. Read [ARCHITECTURE.md](ARCHITECTURE.md) before coding, then the relevant subject.

## Principles

- Keep the run in `run.go` headless, deterministic and free of NSGo views; the shell translates input, draws and saves.
- Keep balance in `data/*.yaml`; a view never holds a rule or a tuning number.
- Keep procedural ground, actors and particles in code as fallback (with lightweight particles drawn procedurally); stylized 2D sprite sheets, arena environment art, card icons, app icon and title key art live under `assets/` and are designed by 彩叶.
- Pin the game layer and NSGo. Ask before changing either dependency, adding one or changing a public API.
- Add no CI beyond the Pages and Release workflows until the user asks for it.

## Working with the user

- Ask before renaming the repository or changing its settings.
- Commit, push or open pull requests only when the user asks; the request that starts an issue task covers its branch and pull request.
- A request to publish a named version covers its release commit, tag and pushes; preparing a release or editing documents does not.
- Confirm with the user before settling one of the open questions in [docs/meta-progression.md](docs/meta-progression.md).
- Test on Linux and Windows machines when a change needs them.

## Verification

- Run `go tool nsgo test ./...` and `go tool nsgo check -target macos,windows,linux,web`, as [README Development](README.md#development) says.
- After changing the run or its data, check that the same seed and controls replay the same run and that every data file is canonical.

## Documentation

- Update a document only when a fact its reader needs changes.
- Write only what code and comments cannot show: purpose, boundaries and reasons, not names, fields, defaults or step-by-step behavior.
- Keep each document within its budget; check its size after editing and trim it before handing off when it is over.
- Keep `README.md` and `docs/readme/README.zh-CN.md` equivalent; everything else, including code comments, is English.
- Record user-visible outcomes in `changelog.d/` fragments, as [its README](changelog.d/README.md) says, never directly in `CHANGELOG.md`.
- A release rewrites `CHANGELOG.md` from the fragments as one section, which the Release workflow publishes as the notes.
- Track planned work and gaps in GitHub Issues, not in a roadmap file.
- Repair documents you touch; link to the owner of a fact instead of repeating it.
