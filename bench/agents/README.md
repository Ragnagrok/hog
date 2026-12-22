# A game that grows, written by agents

[SPEC-1.md](SPEC-1.md) is Lanterns, a small game on a grid: a keeper gathers lanterns in a maze. [SPEC-2.md](SPEC-2.md)
adds held keys, moths and lives, and [SPEC-3.md](SPEC-3.md) levels and a pause. Each session is an agent that gets the code
the one before left, with `TASK.md` from [task-1.md](task-1.md) or [task-n.md](task-n.md), and the directory of
[base-hog](base-hog) or of [base-go](base-go) (Go with Ebitengine, which Hög runs on) to start from. The game plays back a file
of keys with no window, `./game -replay FILE`, and [judge.py](judge.py) plays 40 such files that the agent has not seen and
compares what it writes with [ref.py](ref.py). README.md's `HOG` and `BIN` are where Hög and its commands are.

Opus 5.5 at high effort, two chains of each, on 2026-12-22, in thousands of what Hago's `bench/agents/cost.py` counts:

| | Session 1 | 2 | 3 | All | Turns | Minutes a chain |
| --- | --- | --- | --- | --- | --- | --- |
| Go and Ebitengine | 196, 154 | 216, 238 | 197, 211 | 606 | 29 | 7.4 |
| Hög | 201, 207 | 319, 326 | 260, 229 | 772 | 41.5 | 9.8 |

All twelve sessions played the 40 files right. Hög costs 1.27 times Go, as Hago costs in the shop: the first session the same,
the second, with held keys and the moths, half again. Over the chain the Go runs thought 15k and the Hög runs 21k, and wrote
27k and 29k.
