# The rules of Lanterns, as SPEC-1..3 say them, for the judge: run(stage, script) gives what
# "./game -replay FILE" writes for that script at that stage.
MAPS = [[
    "####################",
    "#..................#",
    "#.###.#######.###..#",
    "#.#.............#..#",
    "#.#.##.#####.##.#..#",
    "#......#...#.......#",
    "#.####.#...#.####..#",
    "#..................#",
    "#.####.##.##.####..#",
    "#......#...#.......#",
    "#.##.#.#.#.#.#.##..#",
    "#....#...#...#.....#",
    "#.##.#####.#####.#.#",
    "#..................#",
    "####################"],
   ["####################",
    "#........#.........#",
    "#.######.#.#######.#",
    "#.#..............#.#",
    "#.#.####.##.####.#.#",
    "#...#..........#...#",
    "###.#.###..###.#.###",
    "#.....#......#.....#",
    "###.#.###..###.#.###",
    "#...#..........#...#",
    "#.#.####.##.####.#.#",
    "#.#..............#.#",
    "#.######.#.#######.#",
    "#........#.........#",
    "####################"]]
START = (1, 1)
MOTHS = [(18, 13), (18, 1)]
MOVES = {"up": (0, -1), "down": (0, 1), "left": (-1, 0), "right": (1, 0)}

def floor(m, c, r): return 0 <= c < 20 and 0 <= r < 15 and MAPS[m][r][c] == "."

class Game:
    def __init__(self, stage):
        self.stage = stage; self.new()
    def new(self):
        self.score, self.lives, self.level, self.over, self.paused = 0, 3, 1, False, False
        self.ticks = 0; self.s = 7; self.start_level()
    def start_level(self):
        self.keeper = START; self.moths = list(MOTHS) if self.stage >= 2 else []; self.lantern = self.draw()
    def mapn(self): return (self.level - 1) % 2
    def draw(self):
        while True:
            self.s = (self.s * 75 + 74) % 65537
            c, r = self.s % 20, (self.s // 20) % 15
            if floor(self.mapn(), c, r) and (c, r) != self.keeper: return (c, r)
    def period(self): return max(8, 20 - 4 * (self.level - 1)) if self.stage >= 3 else 20
    def step(self, pressed, again):
        if self.stage >= 2 and self.over:
            if "space" in pressed: self.new()
            return
        if self.stage >= 3 and "p" in pressed:
            self.paused = not self.paused
        if self.paused: return
        self.ticks += 1
        move = next((k for k in MOVES if k in pressed), None) or next((k for k in MOVES if k in again), None)
        if move:
            dc, dr = MOVES[move]; c, r = self.keeper[0] + dc, self.keeper[1] + dr
            if floor(self.mapn(), c, r): self.keeper = (c, r)
        if self.keeper == self.lantern:
            self.score += 1
            if self.stage >= 3 and self.score % 5 == 0:
                self.level += 1; self.start_level(); return
            self.lantern = self.draw()
        if self.stage >= 2:
            if self.ticks % self.period() == 0:
                self.moths = [self.toward(m) for m in self.moths]
            if self.keeper in self.moths:
                self.lives -= 1; self.keeper = START; self.moths = list(MOTHS)
                if self.lives == 0: self.over = True
    def toward(self, m):
        (c, r), (kc, kr) = m, self.keeper
        if kc != c and floor(self.mapn(), c + (1 if kc > c else -1), r): return (c + (1 if kc > c else -1), r)
        if kr != r and floor(self.mapn(), c, r + (1 if kr > r else -1)): return (c, r + (1 if kr > r else -1))
        return m
    def show(self, n):
        out = [f"update {n}"]
        if self.stage >= 3: out.append(f"level {self.level}")
        out.append(f"score {self.score}")
        if self.stage >= 2: out.append(f"lives {self.lives}")
        out += [f"keeper {self.keeper[0]} {self.keeper[1]}", f"lantern {self.lantern[0]} {self.lantern[1]}"]
        out += [f"moth {c} {r}" for c, r in self.moths]
        if self.over: out.append("over")
        if self.paused: out.append("paused")
        return out

def run(stage, script):
    presses, holds, shows = {}, [], set()
    for line in script.splitlines():
        a = line.split()
        if a[0] == "show": shows.add(int(a[1]))
        elif "-" in a[0]:
            n, m = map(int, a[0].split("-")); holds.append((n, m, a[1])); presses.setdefault(n, []).append(a[1])
        else: presses.setdefault(int(a[0]), []).append(a[1])
    last = max([*shows, *presses, *(m for _, m, _ in holds)], default=0)
    g, out = Game(stage), []
    for u in range(1, last + 1):
        again = [k for n, m, k in holds if n < u <= m and (u - n) % 8 == 0] if stage >= 2 else []
        g.step(presses.get(u, []), again)
        if u in shows: out += g.show(u)
    return "\n".join(out) + ("\n" if out else "")

if __name__ == "__main__":
    import sys
    for m in range(2):
        assert all(len(row) == 20 for row in MAPS[m]) and len(MAPS[m]) == 15
        seen, todo = {START}, [START]
        while todo:
            c, r = todo.pop()
            for dc, dr in MOVES.values():
                if floor(m, c + dc, r + dr) and (c + dc, r + dr) not in seen: seen.add((c + dc, r + dr)); todo.append((c + dc, r + dr))
        total = sum(row.count(".") for row in MAPS[m])
        print("map", m + 1, "floor", total, "reachable", len(seen), "moth starts", [floor(m, *x) for x in MOTHS])
