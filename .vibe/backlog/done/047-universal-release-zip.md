---
status: done
depends_on: [037, 038, 039, 040]
---
# Universal release: one portable folder for every desktop OS

## Description
Roadmap decision `033`: the release is one zip holding the Windows, macOS and Linux programs side by side at the root, plus `common/`, `lifebars/default`, `screenpacks/default`, the built-in modes and an empty `config/`, `chars/` and `stages/` (or the sample content the release already ships).

## Acceptance Criteria
- [x] Unzipping and running the program of the current OS starts the game: run on Linux; the Windows program is in the zip but was not run (item 015), the Mac one was only started with `-h` on GitHub (item 016)
- [x] The tree matches roadmap decisions `031` and `033`

## Result (2026-12-23)
`.github/workflows/release.yml` and `native/scripts/{package,package-check,mac-app,mac-sdl}.sh`, described in `docs/deployment.md`. SDL2 is built from its sources for the Mac: Homebrew's SDL2_mixer brings some twenty libraries, one under the GPL.
