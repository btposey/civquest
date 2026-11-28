#!/usr/bin/env python3
"""Check the cabins in an archived play test's saved world (see CLAUDE.md). Read only.

  playtest-world.py ARCHIVE

Cabins are found from the blocks the shelter work asked for. Each is compared with the 5x5
frontier cabin (blueprints/frontier_cabin.go: floor, three wall layers with door and two
windows, 3x3 roof): missing cells, and columns with a gap under the floor.
"""
import collections, glob, gzip, io, json, os, re, struct, sys, zlib

OPEN = re.compile(r"^(cave_)?air$|^(water|lava|short_grass|tall_grass|fern|large_fern|vine|snow)$|flower|torch|sapling|leaves")


def nbt(f, kind):
    if kind in (1, 2, 3, 4):
        size, code = {1: (1, "b"), 2: (2, "h"), 3: (4, "i"), 4: (8, "q")}[kind]
        return struct.unpack(">" + code, f.read(size))[0]
    if kind in (5, 6):
        return f.read(4 if kind == 5 else 8)
    if kind == 8:
        return f.read(struct.unpack(">H", f.read(2))[0]).decode("utf-8", "replace")
    if kind == 9:
        item = f.read(1)[0]
        return [nbt(f, item) for _ in range(struct.unpack(">i", f.read(4))[0])]
    if kind == 10:
        out = {}
        while (item := f.read(1)[0]) != 0:
            name = nbt(f, 8)
            out[name] = nbt(f, item)
        return out
    n = struct.unpack(">i", f.read(4))[0]
    if kind == 7:
        return f.read(n)
    if kind == 11:
        return f.read(4 * n)
    return struct.unpack(">%dQ" % n, f.read(8 * n))


class World:
    def __init__(self, region_dir):
        self.dir, self.chunks = region_dir, {}

    def chunk(self, cx, cz):
        if (cx, cz) not in self.chunks:
            sections = {}
            path = os.path.join(self.dir, f"r.{cx >> 5}.{cz >> 5}.mca")
            if os.path.exists(path):
                with open(path, "rb") as f:
                    f.seek(4 * ((cx & 31) + (cz & 31) * 32))
                    where = struct.unpack(">I", f.read(4))[0]
                    if where:
                        f.seek((where >> 8) * 4096)
                        length, method = struct.unpack(">IB", f.read(5))
                        raw = f.read(length - 1)
                        data = io.BytesIO(zlib.decompress(raw) if method == 2 else gzip.decompress(raw))
                        kind = data.read(1)[0]
                        nbt(data, 8)
                        for s in nbt(data, kind).get("sections", []):
                            states = s.get("block_states")
                            if states:
                                sections[s["Y"]] = ([p["Name"] for p in states["palette"]], states.get("data"))
            self.chunks[(cx, cz)] = sections
        return self.chunks[(cx, cz)]

    def block(self, x, y, z):
        section = self.chunk(x >> 4, z >> 4).get(y >> 4)
        if not section:
            return "air"
        palette, data = section
        index = 0
        if data:
            bits = max(4, (len(palette) - 1).bit_length())
            per, i = 64 // bits, ((y & 15) << 8) | ((z & 15) << 4) | (x & 15)
            index = (data[i // per] >> ((i % per) * bits)) & ((1 << bits) - 1)
        return palette[index].split(":")[-1]


def asked_blocks(events_path):
    """Per agent, the blocks its shelter frames asked to place, torches aside."""
    kinds, out = {}, collections.defaultdict(list)
    for line in open(events_path, errors="replace"):
        try:
            e = json.loads(line)
        except ValueError:
            continue
        d = e.get("details") or {}
        if e.get("category") == "FSM_FRAME":
            kinds[(e["agent_id"], d.get("frame"))] = d.get("kind")
        elif e.get("category") == "BATCH_SENT" and kinds.get((e["agent_id"], d.get("frame"))) == "shelter":
            for i in d.get("intents") or []:
                action = i.get("action", "")
                if "PLACE_BLOCK" in action and "torch" not in action and i.get("block"):
                    out[e["agent_id"]].append(tuple(i["block"]))
    return out


def layer_cells(layer):
    """The cells, relative to the centre, that a finished cabin fills in a layer."""
    if layer == 4:
        return [(x, z) for x in range(-1, 2) for z in range(-1, 2)]
    return [(x, z) for x in range(-2, 3) for z in range(-2, 3) if layer == 0 or max(abs(x), abs(z)) == 2]


def check(world, name, blocks):
    xs, zs = sorted({b[0] for b in blocks}), sorted({b[2] for b in blocks})
    # The footprint is the 5x5 square holding most asks: a block or two lies outside it (the
    # doorstep's fill).
    inside = lambda x0, z0: [b for b in blocks if x0 <= b[0] <= x0 + 4 and z0 <= b[2] <= z0 + 4]
    x0, z0 = max(((x, z) for x in range(xs[0] - 4, xs[-1] + 1) for z in range(zs[0] - 4, zs[-1] + 1)),
                 key=lambda c: (len(inside(*c)), len({(b[0], b[2]) for b in inside(*c)})))
    cabin = inside(x0, z0)
    # The floor is the lowest layer with many cells asked: fill goes in below it.
    cells_at = collections.Counter(y for y, _, _ in {(b[1], b[0], b[2]) for b in cabin})
    floor = min((y for y, n in cells_at.items() if n >= 15), default=min(b[1] for b in cabin))
    cx, cz = x0 + 2, z0 + 2
    if len({(b[0], b[2]) for b in cabin}) < 20:
        print(f"{name}: abandoned or partial site, x {xs[0]}..{xs[-1]} z {zs[0]}..{zs[-1]} y {floor}, {len(blocks)} asks")
        return
    gaps = {}
    for dx, dz in layer_cells(0):
        depth = 0
        while depth < 12 and OPEN.search(world.block(cx + dx, floor - 1 - depth, cz + dz)):
            depth += 1
        if depth:
            gaps[(cx + dx, cz + dz)] = depth
    print(f"{name}: cabin centre ({cx}, {floor}, {cz}); columns with a gap under the floor: {len(gaps)} {gaps or ''}")
    for layer in range(5):
        cells = layer_cells(layer)
        missing = [(cx + dx, floor + layer, cz + dz) for dx, dz in cells
                   if OPEN.search(world.block(cx + dx, floor + layer, cz + dz))]
        print(f"   layer {layer}: {len(cells) - len(missing)}/{len(cells)}" + (f" missing {missing}" if missing else ""))
    door = [world.block(cx, floor + h, cz + 2) for h in (1, 2)]
    windows = [world.block(cx + s, floor + 2, cz) for s in (-2, 2)]
    print(f"   door {door}, windows {windows}")


def main():
    if len(sys.argv) != 2:
        sys.exit(__doc__)
    archive = sys.argv[1]
    events = sorted(glob.glob(os.path.join(archive, "**", "playtest-events.jsonl"), recursive=True))
    regions = [p for p in sorted(glob.glob(os.path.join(archive, "server", "**", "region"), recursive=True))
               if "DIM" not in p]
    if not events or not regions:
        sys.exit(f"need playtest-events.jsonl and a saved world under {archive}")
    world = World(regions[0])
    for agent, blocks in sorted(asked_blocks(events[0]).items()):
        sites = []
        for b in blocks:
            for site in sites:
                if abs(b[0] - site[0][0]) <= 6 and abs(b[2] - site[0][2]) <= 6:
                    site.append(b)
                    break
            else:
                sites.append([b])
        for site in sites:
            if len(site) >= 10:
                check(world, agent, site)


if __name__ == "__main__":
    main()
