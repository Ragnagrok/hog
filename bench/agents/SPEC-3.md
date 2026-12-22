# What has to change

The game of SPEC.md is written, and works. It needs to go on getting harder, and a pause. All that SPEC.md says goes on
holding, but for what is said here.

1. **Levels.** The game starts at level 1. Each time the score gets to a multiple of 5, the game goes to the next level:
   the keeper and the moths go back to where they started, the lantern goes out, and the next lantern is lit in the maze
   of that level, with `s` going on from where it was; nothing else happens in that update. Odd levels are in the maze
   of SPEC.md, and even ones in this:

    ####################
    #........#.........#
    #.######.#.#######.#
    #.#..............#.#
    #.#.####.##.####.#.#
    #...#..........#...#
    ###.#.###..###.#.###
    #.....#......#.....#
    ###.#.###..###.#.###
    #...#..........#...#
    #.#.####.##.####.#.#
    #.#..............#.#
    #.######.#.#######.#
    #........#.........#
    ####################

   At level 1 the moths move every 20 ticks, at level 2 every 16, at level 3 every 12, and from level 4 on every 8: when
   the number of ticks since the game started is a multiple of that. The window shows the level.
2. **Pause.** `p` pauses the game, and `p` again goes on. While it is paused nothing moves and there are no ticks, the
   window says it is paused, and a key held is still held, so that its next move is at the update it would be. `p` does
   nothing while the game is over. A new game is not paused. `p` is a key in FILE too.
3. **The state** has the level after the update, and `paused` at the end if the game is paused:

        update 30
        level 1
        score 2
        lives 3
        keeper 5 7
        lantern 12 10
        moth 17 13
        moth 17 1
