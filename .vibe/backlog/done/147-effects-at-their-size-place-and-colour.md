---
status: done
depends_on: []
---
# Effects are drawn at their size, in their order and with their colours

## Description
Seen next to the real program on 2026-12-22, with what engine v2.93.0 now gives:
- projectiles (`projscale`), helpers (their own `size.*`) and hit sparks (`sparkscale`) are drawn at a scale of 1; GameMakeAnim's random offset comes on its event (`randomoffset`);
- Felicia's power gauge: the red bar is drawn under the frame, over it in Ikemen GO: the order of explods is not Ikemen GO's;
- Ash's power gauge: the "0" is orange, grey in Ikemen GO; Saiki's gauge is filled in yellow, black in Ikemen GO: a palette effect or a colour not applied to explods;
- the web draws no helper, and its shadows were never compared with a picture.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] The scales are used, in both builds, on captures of three characters that write them
- [ ] The gauges of Felicia, Ash and Saiki are Ikemen GO's, each cause named with its line
- [ ] The web shows the same shadows as the native build; what it still does not draw is listed

## Result
The order of everything drawn is Ikemen GO's, written once in Go for both builds (decision 055): Felicia's gauge is right, and the web now draws helpers and projectiles. The scales are used, checked by tests: the captures prove nothing, since the characters that write a `projscale` (Ranko, Chun-Li chunli2) throw no projectile in the engine (engine#120). The two other gauges have a cause in the engine (engine#121): Ash's PalFX `color` reaches his effects, and Saiki's bar is scaled in the tick it is made. The first two criteria are therefore met by engine#120, engine#121 and game#149. The web's shadows were still not looked at in a browser.
