---
status: done
depends_on: [140]
---
# A stage's drawing scale, and parallax layers

## Description
Seen next to Ikemen GO on 2026-12-22 (captures of item 129):
- `[StageInfo]` `xscale` and `yscale` are not applied: Dengeki_Subway writes .35 and its art is drawn almost three times too large. It is the only one of the 58 stage files of the `ikemen-quick-versus` collection with a scale other than 1.
- `parallax` layers are drawn flat: the side walls of Training are missing. 5 of the 58 files have such layers (Dengeki_Subway, Dengeki_Subway_TWS, Otherworldly Forest, Training, EXShadowPokemonGym).
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] Both stages look as in Ikemen GO on side-by-side captures, in both builds, still and with the camera moving and zooming

## Result
Done with item 140: Dengeki_Subway at its scale, the walls and floors of Training in perspective, in both builds.
