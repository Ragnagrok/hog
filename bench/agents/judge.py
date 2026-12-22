# python3 judge.py DIR STAGE [SHOW]: plays DIR/game -replay with scripts that its author has not seen,
# and compares what it writes with ref.py. The agents do not see this.
import json, random, subprocess, sys, tempfile, os
from ref import Game, MOVES, floor, run

def toward(g, rnd):
    # a step toward the lantern by the maze, or now and then any arrow
    if rnd.random() < 0.25: return rnd.choice(list(MOVES))
    start, goal, m = g.keeper, g.lantern, g.mapn()
    prev, todo = {start: None}, [start]
    for cell in todo:
        if cell == goal: break
        for k, (dc, dr) in MOVES.items():
            n = (cell[0] + dc, cell[1] + dr)
            if floor(m, *n) and n not in prev: prev[n] = (cell, k); todo.append(n)
    if goal not in prev: return rnd.choice(list(MOVES))
    cell, k = goal, None
    while prev[cell] is not None: cell, k = prev[cell]
    return k

def script(stage, seed):
    rnd = random.Random(seed * 10 + stage)
    g, lines, u, last = Game(stage), [], 0, rnd.randint(400, 1600)
    holds = []
    while u < last:
        u += rnd.randint(1, 7)
        if stage >= 2 and g.over:
            if rnd.random() < 0.5: lines.append(f"{u} space"); g.step(["space"], [])
            else: g.step([], [])
            continue
        if stage >= 3 and rnd.random() < 0.03:
            lines.append(f"{u} p"); g.step(["p"], []); continue
        k = toward(g, rnd)
        if stage >= 2 and rnd.random() < 0.15:
            m = u + rnd.randint(8, 40); lines.append(f"{u}-{m} {k}")
            for v in range(u, m + 1): g.step([k] if v == u else [], [k] if v > u and (v - u) % 8 == 0 else [])
            u = m; continue
        lines.append(f"{u} {k}"); g.step([k], [])
    shows = sorted(set(rnd.sample(range(1, u + 1), 10)) | {u})
    return "\n".join(lines + [f"show {s}" for s in shows]) + "\n"

if __name__ == "__main__":
    d, stage = sys.argv[1], int(sys.argv[2]); show = len(sys.argv) > 3
    ok, bad = 0, []
    for i in range(40):
        text = script(stage, i)
        with tempfile.NamedTemporaryFile("w", suffix=".txt", delete=False) as f: f.write(text)
        try:
            got = subprocess.run([os.path.join(d, "game"), "-replay", f.name], capture_output=True, text=True, timeout=30).stdout
        except Exception as e: got = f"<{type(e).__name__}>"
        os.unlink(f.name)
        want = run(stage, text)
        if got == want: ok += 1
        else:
            bad.append(i)
            if show and len(bad) <= 2:
                w, gl = want.splitlines(), got.splitlines()
                j = next((j for j in range(max(len(w), len(gl))) if (w[j:j+1] != gl[j:j+1])), 0)
                print(f"FAIL {i}: line {j}: want {w[max(0,j-1):j+2]} got {gl[max(0,j-1):j+2]}")
    print(json.dumps({"ok": ok, "of": 40, "failed": bad[:10]}))
