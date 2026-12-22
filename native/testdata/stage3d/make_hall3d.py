#!/usr/bin/env python3
"""Writes hall3d.glb, the small 3D stage the native captures draw (a flat floor,
a wall, a textured quad, a masked quad, a blended quad, an additive quad, a
mirrored and a back-facing single-sided quad, a skinned quad). No art: every
colour is a flat factor or a 2x2 texture made here. Run: python3 make_hall3d.py"""
import json, struct, zlib

def png(w, h, pixels):
    raw = b"".join(b"\x00" + bytes(c for px in pixels[y * w:(y + 1) * w] for c in px) for y in range(h))
    def chunk(kind, data):
        body = kind + data
        return struct.pack(">I", len(data)) + body + struct.pack(">I", zlib.crc32(body))
    return b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", struct.pack(">IIBBBBB", w, h, 8, 6, 0, 0, 0)) + chunk(b"IDAT", zlib.compress(raw)) + chunk(b"IEND", b"")

class Buf:
    def __init__(self):
        self.data = bytearray()
        self.views = []
        self.accessors = []
    def view(self, payload):
        while len(self.data) % 4:
            self.data.append(0)
        self.views.append({"buffer": 0, "byteOffset": len(self.data), "byteLength": len(payload)})
        self.data += payload
        return len(self.views) - 1
    def acc(self, payload, ctype, typ, count):
        self.accessors.append({"bufferView": self.view(payload), "componentType": ctype, "count": count, "type": typ})
        return len(self.accessors) - 1

def quad(x0, y0, x1, y1, z, flip=False):
    """Positions and indices of a quad facing +z (counter-clockwise from +z), or facing -z when flip."""
    pos = [(x0, y0, z), (x1, y0, z), (x1, y1, z), (x0, y1, z)]
    idx = [0, 1, 2, 0, 2, 3]
    if flip:
        idx = [0, 2, 1, 0, 3, 2]
    return pos, idx

b = Buf()
nodes, meshes, materials, textures, images, samplers = [], [], [], [], [], []

def f32(values):
    return struct.pack("<%df" % len(values), *values)

def add_mesh(pos, idx, material, colors=None, uvs=None, skin=None):
    attrs = {"POSITION": b.acc(f32([c for p in pos for c in p]), 5126, "VEC3", len(pos))}
    if colors:
        attrs["COLOR_0"] = b.acc(f32([c for p in colors for c in p]), 5126, "VEC4", len(pos))
    if uvs:
        attrs["TEXCOORD_0"] = b.acc(f32([c for p in uvs for c in p]), 5126, "VEC2", len(pos))
    if skin:
        attrs["JOINTS_0"] = b.acc(bytes([0, 0, 0, 0] * len(pos)), 5121, "VEC4", len(pos))
        attrs["WEIGHTS_0"] = b.acc(f32([1, 0, 0, 0] * len(pos)), 5126, "VEC4", len(pos))
    i = b.acc(struct.pack("<%dH" % len(idx), *idx), 5123, "SCALAR", len(idx))
    meshes.append({"primitives": [{"attributes": attrs, "indices": i, "material": material}]})
    return len(meshes) - 1

def material(color, mode=None, double=False, texture=None, cutoff=None):
    m = {"pbrMetallicRoughness": {"baseColorFactor": color}}
    if texture is not None:
        m["pbrMetallicRoughness"]["baseColorTexture"] = {"index": texture}
    if mode:
        m["alphaMode"] = mode
    if cutoff is not None:
        m["alphaCutoff"] = cutoff
    if double:
        m["doubleSided"] = True
    materials.append(m)
    return len(materials) - 1

# Textures: 0 = four opaque colours, 1 = two opaque and two transparent texels.
images.append({"bufferView": b.view(png(2, 2, [(230, 40, 40, 255), (40, 200, 60, 255), (40, 80, 230, 255), (240, 240, 240, 255)])), "mimeType": "image/png"})
images.append({"bufferView": b.view(png(2, 2, [(230, 40, 40, 255), (0, 255, 0, 0), (0, 0, 255, 0), (240, 240, 240, 255)])), "mimeType": "image/png"})
samplers.append({"magFilter": 9728, "minFilter": 9987, "wrapS": 33071, "wrapT": 33071})
textures.append({"source": 0, "sampler": 0})
textures.append({"source": 1, "sampler": 0})

white = [1, 1, 1, 1]
def node(mesh, **extra):
    n = {"mesh": mesh}
    n.update(extra)
    nodes.append(n)
    return len(nodes) - 1

# Floor, wall (vertex colours darker at the top), textured and masked quads.
floor_pos = [(-3, 0, -2), (3, 0, -2), (3, 0, 0.8), (-3, 0, 0.8)]
floor_idx = [0, 3, 2, 0, 2, 1]  # counter-clockwise seen from above
roots = []
roots.append(node(add_mesh(floor_pos, floor_idx, material([0.25, 0.55, 0.3, 1]))))
wall_pos, wall_idx = quad(-3, 0, 3, 2.5, -2)
roots.append(node(add_mesh(wall_pos, wall_idx, material(white), colors=[(0.8, 0.45, 0.3, 1)] * 2 + [(0.2, 0.1, 0.1, 1)] * 2)))
q, i = quad(-1.1, 0.5, -0.3, 1.3, -1.9)
roots.append(node(add_mesh(q, i, material(white, texture=0), uvs=[(0, 1), (1, 1), (1, 0), (0, 0)])))
q, i = quad(0.2, 0.5, 1.0, 1.3, -1.9)
roots.append(node(add_mesh(q, i, material(white, mode="MASK", texture=1, cutoff=0.5), uvs=[(0, 1), (1, 1), (1, 0), (0, 0)])))
# A mirrored node (scale -1 on x) with a single-sided quad: still seen. A single-sided quad facing away: culled.
q, i = quad(1.2, 0.2, 2.0, 0.9, -1.5)
roots.append(node(add_mesh(q, i, material([0.9, 0.1, 0.8, 1])), scale=[-1, 1, 1]))
q, i = quad(-2.2, 0.2, -1.4, 0.9, -1.5, flip=True)
roots.append(node(add_mesh(q, i, material([0.1, 0.9, 0.9, 1]))))
# A skinned quad: its vertices follow the joint node, which sits 1.5 to the right.
q, i = quad(-0.2, 1.4, 0.2, 1.9, -1.8)
joint = len(nodes)
nodes.append({"translation": [1.5, 0, 0]})
roots.append(node(add_mesh(q, i, material([1, 0.55, 0.1, 1]), skin=True), skin=0))
roots.append(joint)
# The blended quad over everything, then the additive one over it (drawn last).
q, i = quad(-0.5, 0.2, 0.5, 1.2, 0.3)
roots.append(node(add_mesh(q, i, material([0.1, 0.3, 1, 0.5], mode="BLEND", double=True))))
q, i = quad(0.3, 0.1, 1.2, 0.7, 0.5)
roots.append(node(add_mesh(q, i, material([0.5, 0.4, 0.0, 1])), extras={"trans": "ADD"}))

skin = {"joints": [joint], "inverseBindMatrices": b.acc(f32([1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1]), 5126, "MAT4", 1)}
doc = {
    "asset": {"version": "2.0", "generator": "make_hall3d.py"},
    "buffers": [{"byteLength": len(b.data)}], "bufferViews": b.views, "accessors": b.accessors,
    "nodes": nodes, "meshes": meshes, "materials": materials, "textures": textures, "images": images, "samplers": samplers,
    "skins": [skin], "scenes": [{"nodes": roots}], "scene": 0,
}
js = json.dumps(doc, separators=(",", ":")).encode()
while len(js) % 4:
    js += b" "
bin_ = bytes(b.data)
while len(bin_) % 4:
    bin_ += b"\x00"
out = struct.pack("<III", 0x46546C67, 2, 12 + 8 + len(js) + 8 + len(bin_))
out += struct.pack("<II", len(js), 0x4E4F534A) + js + struct.pack("<II", len(bin_), 0x004E4942) + bin_
open("hall3d.glb", "wb").write(out)
