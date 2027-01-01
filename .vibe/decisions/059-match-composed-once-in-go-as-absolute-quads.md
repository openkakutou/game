---
date: 2026-12-23
status: accepted
---
# The match is composed once in Go into a list of absolute quads, which native paints and the web will paint

**Context:** Backlog item 098, step 1. Native composed the match in `native/internal/gfx/screens.go` (about 900 lines of placement, order, blend and effect rules welded to GL calls) while the web composes a part of it again in TypeScript, and roadmap decision 053 asks for one drawing of the match. The screens (ADR 034), the lifebar (ADR 040) and the storyboards (ADR 042) already work the other way: a cgo-free package builds a flat list of ops, native paints it, the core sends it to the web. The match becomes the fourth list. This step builds the list and makes native paint it, its pictures unchanged; the web is not changed yet, but step 2 will send the list to the browser, so every op is plain data.

**Decision:** the cgo-free package `native/internal/matchview` (`View.Match(list, flow)`, after `lifebarview`) composes the match into a `List` of `Op`s in paint order, later on top, in pixels of the 320x240 view. `gfx` only paints it (`matchpaint.go`), then draws the lifebar, which keeps its own list.

```mermaid
flowchart LR
    subgraph libs["Go libraries"]
        engine["engine, character, stage, sff"]
    end
    subgraph core["Core (cgo-free, one code)"]
        game["game: Match, DrawOrder, Casts,\nTint, StageLayers, camera"]
        matchview["matchview: composes the match\nops, sprite names, sizes"]
        lifebarview["lifebarview: HUD list"]
    end
    libs --> game
    game --> matchview
    game --> lifebarview
    subgraph native["Native build"]
        gfx["gfx: uploads textures, paints the match list\n+ the HUD list + the screens"]
    end
    subgraph web["Web build (step 2)"]
        canvas["rendering: paints the same list on a canvas"]
    end
    matchview -- "List: quads, clips,\n3D model ops" --> gfx
    lifebarview -- "List" --> gfx
    matchview -. "frame reply (step 2)" .-> canvas
    lifebarview -. "frame reply (already)" .-> canvas
```

Who does what: `game` decides what exists and in which order (unchanged); `matchview` turns it into quads, with the camera, the zoom, the shake, a sprite's size, axis, mirror and turn applied; each painter uploads the sprites the list names and draws the quads. Nothing in a painter places or orders anything.

**The two shapes of the list that were weighed.**

- *A. Absolute quads (kept).* Each op carries the four corners it lands on, in view pixels, with everything already applied: the sprite's size and the character's ratio, its scale, its AngleDraw turn (about the axis), the camera, the zoom about the ground line, the shake. A sprite is `Sprite` (sheet, group, image), `Remap`, `Mirror` (which way to read the texture), `Shade` (texture, flat colour through the shape, grey, PalFX), `Blend`, `Colour`, `Tint`. A stage layer's tile is its trapezoid. A clip is its rectangle, shaken. Only the 3D models are not quads: an op saying which model, its matrix and its joints.
- *B. Local geometry and a stack of states.* Each sprite op carries its place (x, y, width, height, angle about a pivot), and the list holds ops that open and close a zoom (scale and pivot), a shift (the shake) and a clip, which every painter keeps and applies to what follows, as `Window.BeginZoom`, `BeginShift` and `Clip` did.

**Why A is better for both painters.**

- *Native.* The painter becomes one call per op (`spriteIn`, `trapezoid`, `Clip`), with no zoom or shift state left in `Window` (both are removed) and no rotation code. The corners are computed in `float32` in the order the renderer computed them (box, turn, zoom, shift), so the vertices are the same ones: the captures stay byte for byte the same (see the checks below). B would keep the state in the painter and the arithmetic where it was.
- *Web.* A canvas draws a quad with one affine transform from three corners (`src/rendering/cast-draw.ts` already does it for shadows), so a sprite with a turn, a mirror, a zoom and a shake is one `setTransform` and one `drawImage`, and the web computes nothing: the 🔒 MUST of roadmap decision 045 and the acceptance criterion "no placement or effect rule is left in TypeScript". With B the web must apply the zoom about a pivot to every corner and a rotation about the axis in `float64` where Go does it in `float32`: the same rule written twice again, with two roundings, which is the cause of items 075, 095 and 115. A state stack also couples the ops: an explod of the screen space is drawn out of the zoom in the middle of the zoomed ones, so a painter that drops or reorders one op draws every later op wrong, where a quad stands alone.
- *Both.* The list can be cut, sorted into layers or batched by texture without replaying a state, and a test reads a position off an op instead of replaying the painter.
- *Cost of A:* a sprite op holds 8 floats where B holds 5, and the scale and the angle are not fields of their own (they are the shape of the corners; a painter that needs the angle has no use for it, the web's canvas takes the corners). The list is built into a reused slice, so it costs no allocation once warm (`TestMatch_AllocatesNothingOnceWarm`), and the web's encoder writes only the fields the op's kind uses.

**The ops** (`Kind`, the op codes of the web frame, not to be reordered): `OpRect` (a flat colour over `Quad`: the flat backdrop of a stage with no art, the EnvColor fill, the super pause's darkness, a placeholder body, a Clsn box's edges), `OpSprite` (one pass of a sprite over `Quad`), `OpLayerTiles` (a run of copies of a stage layer's sprite, `TileRun`: start, step and counts per axis, only the copies the view shows; each copy is the trapezoid of Ikemen GO's sprite shader, `TileRun.Shape`, expanded by each painter), `OpClip` and `OpNoClip` (a layer's window), `OpStageModel` (the 3D stage's groups behind or in front of the fighters, drawn as `List.Stage` says) and `OpBody` (a 3D fighter, drawn as `List.Bodies[Body]` says with its joints in `List.Skin`). What was a sequence of GL calls is spelled out as ops: a tinted afterimage is two `OpSprite` (the texture times its colour, then its add colour through the shape), a shadow two (darken towards the colour, subtract the colour), an `addalpha` whose weights are not complementary two (darken the backdrop, then add), a stage layer's pass one `OpLayerTiles` per pass (the PalFX's add a pass of its own).

**What names a sprite** (`Key{Sheet, Group, Image}`, plus `Remap`), the shape the web already decodes through `resolveSprites`, `resolveFighterSprites` and `resolveUnmaskedSprites` (`core/drawing.go`):

| `Sheet` | Sprite | Decoded by |
|---|---|---|
| 0 or more (`Match.SheetOf`: 2*member+side) | a fighter's, in the palette it wears; `Remap` on: the same sprite in the palette (group, item) of its sheet | `resolveFighterSprites(sheet, <the character's sprite file>)`; a remap by `Fighter.ResolveSpriteRemapped`, which has no reply yet |
| `SheetStage` (-1) | the stage's sprite sheet, palette index 0 transparent | `resolveSprites` of the stage's sheet |
| `SheetStageOpaque` (-4) | the stage's sprite sheet, every pixel opaque (layers drawn with mask -1) | `resolveUnmaskedSprites` |
| `SheetCommon` (-3) | the common `fightfx.sff`, in its own palette | `resolveSprites` of `common/fightfx.sff` |

The sizes and the axes a quad was cut from stay in the view (`View.sizes`), loaded once: `View.Load(flow, upload)` hands each sprite of the match to `upload` as decoded pixels and records its size and axis, so the painter never decodes and the composer never reads a texture. It also reads the 3D stage's model (`View.StageModel`).

**What did not move:** the HUD (`lifebarview`, with the built-in bars and the round banner, still painted by `gfx`), the screens, the 3D models' GL code (`body.go`, `stage3d.go`), the loading of a lifebar's faces. A palette remap is decoded by the painter on first use (a texture it keeps), because only a painter that owns the files can; the list only says which one. A sprite whose remap cannot be decoded is drawn in its own palette, as before.

**Allocation:** `View.Match` allocates nothing once warm. Finding it needed one change in `game.StageLayers.Step`, which called `BGCtrlSimulation.StateAt` (a new slice a tick) where the stage library offers `StateInto` for a reused one.

**Known limits** (`shortcut:` in the code or listed here):
- A layer tile's top edge takes the shake as `y + shift` where the old painter added it to each row after cutting the quad into rows, so a shaken tile of a trapezoid can differ by one part in 10^5 of a pixel; no capture showed it (see the checks).
- A fighter's offset uses the header width of its sprite in x and the decoded height in y, as the old code did (`Size.HeaderW`); they were equal for every sprite of the three characters measured (Ash XIII, Doctor Strange, Morrigan: 7,036 sprites), kept apart because another sheet may differ.
- The 3D body is drawn from a model uploaded for the sheet of the frame's owner; a model that cannot be uploaded no longer falls back to the placeholder (an upload cannot fail in the renderer today: `uploadBody` has no error path).
- What the list leaves to step 2: the web's `Remap` reply, a binary or compact encoding if the JSON of a frame measures too big (an estimate of its size is in the report of this step), and the web's own painting of the shades (`ShadeAddPass`, `ShadeGrey` and `ShadePalFX` need WebGL2 or a software pass, step 3 of the item).

**Rejected alternatives:** shape B above; keeping the composition in `gfx` and sending the web the match's raw state (a second composition, which is the item); a list of draw calls with the textures in them (not plain data: a GL texture is native's alone); one op per row of a trapezoid (up to 128 ops a tile for a thing a painter cuts in two lines).

**Amendment (2026-12-23, after the films of Kira and Dark Phoenix, item 154).** Three rules the list took from Ikemen GO's source, each with a test in `game` or `matchview`:
- *Whose sprites.* A thrown fighter (ChangeAnim2) plays its thrower's animation with its own sprites, axis, palette and size (`changeAnimEx`, char.go:5005-5044, `cueDraw`, 13508-13520): `Drawn.AnimOwner` says whose frames, the sprite key is the drawn fighter's sheet, `game.DrawScale` is the fighter's own ratio and size, and the frames' AIR offsets are multiplied by the thrower's size over its own (`game.AnimOffsetFix`, Ikemen GO's airOffsetFix, char.go:13556-13567). A helper in ChangeAnim2 and a ghost, a shadow and a reflection of either follow the same rule. A sprite the fighter's own animations do not name (the thrower's frame numbers in its own sheet) is decoded when first drawn, in the native build too (`View.Load` keeps a lazy loader for what it did not preload). The Clsn boxes keep the engine's (the shown animation's character's scale, `Context.ClsnScale`).
- *Which element.* Ikemen GO sets the draw index, then steps the element (`Animation.Action`, anim.go:923-932), so a fighter, a helper and a projectile are drawn at the element of the tick before the step: `game.ShownTime(counter) = max(counter - 1, 0)`, since the engine's counters are those of the tick's end (engine decision 054). An explod is stepped by its own update before `cueDraw` sets its index (char.go:2260-2329), so it is drawn at its counter as it is; the hit sparks are explods. The 3D body and the Clsn boxes keep the engine's time (no reference for the first, the engine's boxes for the second).
- *One rule for a player and a helper.* `Drawn` carries a fighter's or a helper's `Trans`, `TransAlpha` and `Hidden` (AssertSpecial invisible, which neither was drawn with before this): `Char.cueDraw` draws both.

What the engine does not give, so what is not drawn: a common `F` animation for a fighter or a helper (its `ChangeAnim` ffx) and `spriteplayerno` of an Ikemen GO ChangeAnim; a helper's own afterimages (its events are merged into its player's); a projectile's `projshadow` and `projreflection`, its own afterimages and PalFX (Ikemen GO draws it with its own `palfx` and no Trans, `trans` stays the frame's blend); an explod's shadow and reflection; `ModifyShadow` and `ModifyReflection`.

**Amendment (2026-12-28, the darkening of a SuperPause).** It is no longer an `OpRect` over the stage: as in Ikemen GO v1.0.0 (`sys.brightness`, system.go:3636-3641, anim.go:859-860), each thing drawn is multiplied by the light left, but the one that asked for the SuperPause and what shares its palette. The list carries it: in the colours of each op (`View.darken`), in the multiplication of a palette effect, in `Body.Light` for a 3D body, and in the palette effects of the lifebar's own list (`lifebarhud.Darkener`). Shadows, the flat backdrop, the EnvColor, the calls of the round and TrueType texts keep their colours. The painters know nothing of a SuperPause.

```mermaid
flowchart LR
  engine["engine: SuperBrightness, UndarkenedTime"] --> match["game.Match: Brightness, Undarkened"]
  match --> view["matchview: colours of each op"]
  match --> bars["lifebarhud.Darkener: palette effects"]
  view --> native["native painter"]
  bars --> native
  view --> web["web painter"]
  bars --> web
```

**Amendment (2027-01-01, the size of what is borrowed).** `game.DrawScale` is gone: a fighter or a helper is drawn at `Context.DrawScale()` of the engine (v2.154.0), which follows the sprites still drawn, those of another character (`spriteplayerno`) included. `AnimOffsetFix` and `AnimShadowOffsetFix` divide the engine's `OffsetScale` and `ShadowOffsetScale` by it. A 3D body, which Ikemen GO v1.0.0 does not have in this form, takes the ratio of the character whose model is shown.
