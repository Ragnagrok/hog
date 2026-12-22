# What has to change

The game of SPEC.md is written, and works. It needs some danger now. All that SPEC.md says goes on holding, but for what
is said here.

1. **Holding a key.** An arrow held down moves the keeper again every 8 updates after the one where it was pressed, while
   it is held. In FILE, `20-45 right` is the key pressed at update 20 and held until update 45, so it moves the keeper at
   20, 28, 36 and 44. In what is played back, two arrows are never held at the same time. A press counts before a key
   that is held.
2. **Moths.** There are two moths, which start at column 18, row 13 and column 18, row 1. A tick is an update in which
   the game is not over; every 20 ticks, after the keeper moves and after the lantern, each moth goes one cell toward
   the keeper: to the next column toward it if it is in another column and that cell is a floor; if not, to the next row
   toward it if it is in another row and that cell is a floor; if not, it stays. Two moths may be in the same cell.
3. **Lives.** The keeper has 3 lives. When, at the end of an update, a moth is where the keeper is, the keeper loses a
   life, and it and the moths go back to where they started; the lantern stays. With no lives left the game is over:
   nothing moves, and the window says so. Then `space` starts a new game, as the first one: no score, 3 lives, no ticks,
   and `s` is 7 again. `space` is a key in FILE too.
4. **The state** has the lives after the score, the moths after the lantern, and `over` at the end if the game is over:

        update 30
        score 2
        lives 3
        keeper 5 7
        lantern 12 10
        moth 17 13
        moth 17 1
