---
status: done
depends_on: [134]
---
# 3D stages show their model, natively

## Description
A stage made of a 3D model shows a plain backdrop. 32 of the 58 stage files of the `ikemen-quick-versus` collection are such stages, without any 2D layer (roadmap decision 054). This item draws the model without movement in the native build; the web is item 136, movement 137 and 138, loading and speed 139. The ground line comes from the stage library (stage#044).
What the scoping of 2026-12-22 established (a software renderer written from these formulas gives Ikemen GO's picture on six stages, still, moved and zoomed; its tables, scripts and pictures are in `~/.cache/kakutou-fidelity/stages3d`):

**The models.** 602 MB of `.glb`, 1.07 million triangles, 9554 draws in all. All have base-colour PNG textures only; none has a light, an environment or another kind of texture, and without light nor environment Ikemen GO draws the model unlit (src/model.go:2338). 31 have vertex colours, 29 `BLEND` and 11 `MASK` materials, 17 the node extra `trans: ADD`. `[Model]` has no rotation. All are on layer 0: one pass behind the fighters.

**A vertex to the screen** (src/model.go:2350-2404). `W,H` localcoord, `L = 320/W`, `z` zoom, `cx,cy = Camera.Pos / L`, `o` and `s` the model's offset and scale, `t = tan(fov/2)`, `yofs` the shake, `aspect` the camera's aspect correction, `anchor` 0 unless `zoomanchor = bottom`:
```
posMul  = t * -o.z / (H/2)
SC      = H*L/240
syo     = -(zoffset - H/2) * (1-z)/z
T       = (anchor+yofs)/240*2 - (zoffset-H/2)*(1-SC)/H*2 + (zoffset/H - (zoffset*L - aspect)/240)*2
Q       = ( -cx*posMul + o.x/z , (cy/z + syo)*posMul + o.y , o.z/z ) + s * (nodeWorld * vertex)
ndc.x   = SC * (3/4)/t * Q.x/-Q.z
ndc.y   = T + SC * ( yshift*z + (1/t) * Q.y/-Q.z )
view px = 160 + 160*ndc.x ,  120 - 120*ndc.y
```
**The colour** (src/shaders/model.frag.glsl):
```
tex = premultiplied RGBA8;  c = pow(tex.rgb, 2.2) * factor.rgb * vertex.rgb;  a = tex.a * factor.a * vertex.a;  c *= a
BLEND: discard if a <= 0.   OPAQUE, MASK: discard if a < cutoff (0 for OPAQUE), then a = 1
out = clamp(pow(c, 1/2.2) / a, 0, 1) * a, alpha a
```
Normal blending is ONE, ONE_MINUS_SRC_ALPHA, `ADD` is ONE, ONE. PalFX and super darkness come after.
**The order** must be copied exactly: nothing is sorted; the opaque and masked materials first, then the blended ones, each in node order, children before their parent (src/model.go:1832-1925, 2342-2347); depth test LESS, depth written even by blended materials; back faces culled unless `doubleSided`, the side flipping with a negative determinant.

**Here:** `internal/model3d` refuses these files (it wants an OpenKakutou character, skinned, under 20,000 triangles and 1024 px); its glb reading can be shared. `internal/gfx/body.go` has the flush and depth pattern; the program, the culling and the mipmaps are new. The camera's matrix, the ordered draw list and the GLSL ES 3 text belong to Go, shared by both builds.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] The 32 stages show their model, with the camera and the zoom, on captures next to Ikemen GO's reference pictures, for the still ones to the eye's precision
- [x] A match on a 2D stage is unchanged
- [x] The frame time is measured with `-bench` on the reference GPU for Permafrost, ggxrd-neonewyork and cvs2aomori
- [x] Textures are capped where the device cannot take them, Android included

## Result
The native build draws the 32 stages of the collection made of a 3D model (decision 051): 81 to 94 % of the pixels within 8/255 of Ikemen GO on six of them, still, moved and zoomed. A review found seven defects, corrected: an empty model, two hostile files that filled the memory or froze the game, PalFX, sampler precision on ES, layers in front of the fighters, strips and fans. A frame takes 5 to 7 ms on an AMD Vega 10 at 1280x720, and the first one 0.5 to 3 s (item 139). The models stand still (137, 138), the web build does not draw them (136), and Android was run on its GL dialect only, not on a device.
