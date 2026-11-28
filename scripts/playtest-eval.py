#!/usr/bin/env python3
"""Evaluate an archived play test (see CLAUDE.md, "Evaluating a play test"). Read only.

  playtest-eval.py ARCHIVE                          # summary of the whole run
  playtest-eval.py ARCHIVE --agent NAME             # one agent's timeline
  playtest-eval.py ARCHIVE --agent NAME --ticks A:B # what it did between two world ticks

ARCHIVE is a folder under ~/.local/share/civquest-playtests.
"""
import argparse, collections, glob, json, math, os, re, subprocess, sys

HERE = os.path.dirname(os.path.abspath(__file__))
STILL_TICKS = 900  # 45 s without moving 1.5 blocks


def find(archive, pattern):
    return sorted(glob.glob(os.path.join(archive, "**", pattern), recursive=True))


def load(archive):
    paths = find(archive, "playtest-events.jsonl")
    if not paths:
        sys.exit(f"no playtest-events.jsonl under {archive}")
    agents = collections.defaultdict(list)
    for line in open(paths[0], errors="replace"):
        try:
            e = json.loads(line)
        except ValueError:
            continue
        if "world_tick" in e and e.get("agent_id"):
            agents[e["agent_id"]].append(e)
    for events in agents.values():
        events.sort(key=lambda e: (e["world_tick"], e.get("timestamp", "")))
    return paths[0], agents


def server_log(archive):
    # The server's own latest.log covers one run. state/server.log is appended to across runs
    # and counts old deaths and chat, so it is only the last resort.
    for pattern in ("server/**/logs/latest.log", "server.log", "state/**/server.log"):
        hits = sorted(glob.glob(os.path.join(archive, pattern), recursive=True))
        if hits:
            return hits[0]
    return None


def details(e):
    return e.get("details") or {}


def stills(events):
    """Stretches of at least STILL_TICKS without movement: (ticks, start tick, position)."""
    out, anchor, since, last = [], None, 0, 0
    for e in events:
        p = details(e).get("position")
        if e["category"] not in ("VITALS", "MOTION") or not p:
            continue
        if anchor is None or math.dist(p, anchor) > 1.5:
            if anchor is not None and e["world_tick"] - since >= STILL_TICKS:
                out.append((e["world_tick"] - since, since, anchor))
            anchor, since = p, e["world_tick"]
        last = e["world_tick"]
    if anchor is not None and last - since >= STILL_TICKS:
        out.append((last - since, since, anchor))
    return out


def rounded(p):
    return [round(x) for x in p] if p else None


def summary(archive, path, agents):
    stamps = [e["timestamp"][:19] for ev in agents.values() for e in ev if e.get("timestamp")]
    log = server_log(archive)
    print(f"== run: {min(stamps)} to {max(stamps)} UTC; server log {log}")
    commit = os.path.join(archive, "deployed-commit.txt")
    if os.path.exists(commit):
        print("commit:", open(commit).read().strip())
    if log:
        sys.stdout.flush()
        subprocess.run([sys.executable, "-I", os.path.join(HERE, "live-report.py"), "playtest", path, log,
                        max(stamps), "", "from-config", min(stamps), "", "", *sorted(agents)])
    everything = [(a, e) for a, ev in sorted(agents.items()) for e in ev]

    print("\n== deaths")
    for a, e in everything:
        if e["category"] == "DEATH":
            before = [x for x in agents[a] if x["category"] == "VITALS" and x["world_tick"] <= e["world_tick"]]
            p = details(before[-1]).get("position") if before else None
            hits = [x for x in agents[a] if x["category"] == "DAMAGE" and e["world_tick"] - 1500 <= x["world_tick"] <= e["world_tick"]]
            print(f"{a} tick {e['world_tick']} at {rounded(p)}: {e['summary']}; {len(hits)} hits in the last 75 s")

    print("\n== settlement")
    shown = set()
    for a, e in sorted(everything, key=lambda x: x[1]["world_tick"]):
        if e["category"] in ("SETTLEMENT_VOTE", "COLLECTIVE_SETTLEMENT_SITE") and e["summary"] not in shown:
            shown.add(e["summary"])
            print(f"{e['world_tick']} {a}: {e['summary']}")

    print("\n== standing still (45 s or more; check against rests: a declared rest is meant)")
    for a, ev in sorted(agents.items()):
        found = sorted(stills(ev), reverse=True)
        rests = sum(1 for e in ev if e["category"] == "REST" and "resting:" in e["summary"])
        total = sum(s for s, _, _ in found) / 1200
        longest = ", ".join(f"{s // 20}s from {t} at {rounded(p)}" for s, t, p in found[:3])
        print(f"{a}: {total:.1f} min, {rests} rests declared; longest: {longest}")

    print("\n== watchdog (count, agent, condition, activity; first time)")
    seen = collections.defaultdict(list)
    for a, e in everything:
        if e["category"] == "WATCHDOG":
            seen[(a, details(e).get("condition"), details(e).get("activity"))].append(e)
    for key, ev in sorted(seen.items(), key=lambda kv: -len(kv[1])):
        d = details(ev[0])
        print(len(ev), *key, f"| tick {ev[0]['world_tick']} at {rounded(d.get('position'))}: {str(d.get('attempting'))[:70]}")

    print("\n== work, walking and combat")
    failures = collections.Counter()
    for a, ev in sorted(agents.items()):
        kinds, sent, pushes, counts, combat = {}, {}, collections.Counter(), collections.Counter(), collections.Counter()
        for e in ev:
            c, d = e["category"], details(e)
            counts[c] += 1
            if c == "FSM_FRAME":
                kinds[d.get("frame")] = d.get("kind")
                if d.get("op") == "push":
                    pushes[d.get("kind")] += 1
            elif c == "BATCH_SENT":
                sent[d.get("batch")] = kinds.get(d.get("frame"))
            elif c == "RECEIPT_FAILED":
                reason = re.sub(r"minecraft:\w+", "X", d.get("reason", ""))[:70]
                failures[(sent.get(d.get("batch")), reason)] += 1
            elif c == "INTENT_OUT":
                action = str(d.get("action"))
                if "eating=true" in action:
                    combat["eat from slot " + re.search(r"slot=(\d+)", action).group(1)] += 1
                elif action.startswith("AttackIntent"):
                    combat["attack " + action.split(",", 1)[1].rstrip(")")] += 1
        vitals = [details(e) for e in ev if e["category"] == "VITALS"]
        print(f"{a}: pushes {dict(pushes.most_common(8))}")
        print("   ", {k.lower(): counts[k] for k in ("MOTOR_STUCK", "WALK_GIVEN_UP", "TARGET_UNREACHABLE",
              "LADDER_FAILED", "BLOCK_GIVEN_UP", "TREE_FAILED")})
        if vitals:
            print(f"    lowest health {min(v.get('health', 20) for v in vitals):.1f}, lowest food {min(v.get('food', 20) for v in vitals)};",
                  dict(combat))
    print("\n== failed asks (count, activity, reason)")
    for (kind, reason), n in failures.most_common(15):
        print(n, kind, reason)


def timeline(events, ticks):
    skip = {"VITALS", "MOTION", "BATCH_SENT", "RECEIPT", "PEER_DIALOGUE_COOLDOWN"}
    position, health = None, None
    for e in events:
        c, d, t = e["category"], details(e), e["world_tick"]
        if c in ("VITALS", "MOTION") and d.get("position"):
            position = d["position"]
        if c == "VITALS":
            health = d.get("health")
        if ticks and not ticks[0] <= t <= ticks[1]:
            continue
        if not ticks and c not in ("DEATH", "WATCHDOG", "REST", "STRATEGY", "SETTLEMENT_VOTE", "TARGET_UNREACHABLE", "DAMAGE"):
            continue
        if c in skip - {"BATCH_SENT"}:
            continue
        text = e.get("summary", "")
        if c == "BATCH_SENT":
            text = "; ".join(f"{i.get('action')} {i.get('target') or i.get('block') or ''}" for i in d.get("intents") or [])
        elif c == "INTENT_OUT":
            continue
        elif c == "RECEIPT_FAILED":
            text += " " + d.get("reason", "")
        hp = f" hp {health:.0f}" if health is not None else ""
        print(f"{t} {c} {text[:150]} @{rounded(position)}{hp}")


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("archive")
    ap.add_argument("--agent")
    ap.add_argument("--ticks", help="A:B, world ticks")
    args = ap.parse_args()
    path, agents = load(args.archive)
    if not args.agent:
        return summary(args.archive, path, agents)
    if args.agent not in agents:
        sys.exit(f"no agent {args.agent}; have {', '.join(sorted(agents))}")
    timeline(agents[args.agent], tuple(int(x) for x in args.ticks.split(":")) if args.ticks else None)


if __name__ == "__main__":
    main()
