---
status: done
depends_on: []
---
# The score on the lifebar

## Description
The engine counts the points of a match as Ikemen GO v1.0.0 does (its item 137): `MatchState.Score` and `TeamState.Score`. The lifebar draws the `[Score]` of a `fight.def` from `Scores` (`lifebar/view/state.go`), which the game never fills. The points of the hits, the combos and the wins come from Ikemen GO's `data/score.zss`, which `common/` does not have: without it the engine names it among the files not found.

The lifebar shows `[Score]`, `[Match]`, `[Timer]`, `[AILevel]` and `[WinCount]` only in the game modes their `enabled.` keys list, and the game never says its mode (`State.Mode`), so none of the five is ever drawn. In v1.0.0 the points of the matches already won in a run are added (`setFightScreenScore`, `external/script/start.lua`, `f_prefightHUD`): a match that is lost puts them back to the number of losses in the modes that set `main.resetScore`.

**A run goes on with its points (Product Owner, 2026-12-29, roadmap decision `061`):** after a fight lost then continued in arcade, v1.0.0 (read in `start.lua`, not run) looks for the last match at the wrong place in its list (`Matches[matchNo - 1]`, where a continued fight has two entries): the retry starts with the points of the run, and the fight after it with the number of losses. The game keeps the points of the run in both. The run time of `[Timer]` differs there for the same reason: v1.0.0 does not add the fight that was lost.

**The win streak bonus** (30000 points and more) is written in `score.zss` but never given by v1.0.0. The game gives it (same decision).

## Acceptance Criteria
- [x] `common/` holds `score.zss` of v1.0.0, with its licence, in both builds
- [x] A lifebar with a `[Score]` shows the points of each side, one on one, compared with Ikemen GO v1.0.0 in a film (`kakou-score`, 2026-12-29). In teams it is not filmed: the bonuses of Tag and Turns wait for engine item 138
- [x] The points of the rounds before, and of the matches before in arcade and survival, are shown as v1.0.0 shows them
- [x] The other four sections show the right numbers in the modes that list them
