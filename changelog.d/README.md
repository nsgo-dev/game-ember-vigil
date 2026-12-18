# Changelog fragments

Each pull request with a change a player can notice adds its own kebab-case Markdown file here, such as `faster-level-up-cards.md`, instead of editing `CHANGELOG.md`:

```markdown
### Fixed

- Keep the gamepad focus on the level-up cards after a redraw. (#12 by @alice)
```

- Use only the `###` headings `Added`, `Changed`, `Deprecated`, `Removed`, `Fixed` and `Security`, each followed by single-line `- ` bullets.
- Write one short sentence per bullet (at most 120 characters before the references) on what changed for the player, not how.
- End each bullet with its issue and pull request numbers and credit every pull request's author.
- Leave out refactors, tests, CI, tooling and documentation.

A release rewrites `CHANGELOG.md` as one `## [<version>] - <date>` section from these fragments and deletes them; the Release workflow publishes that section as the release notes.
