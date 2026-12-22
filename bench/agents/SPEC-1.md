# Lanterns

A game: a keeper walks a maze at night and gathers the lanterns that light up in it, one at a time.

## The field

The window is 800 by 600 and its title is "Lanterns". The field is a grid of 20 columns and 15 rows of cells of 40 by
40; column 0 is at the left and row 0 at the top. This is the maze, a line for each row, `#` a wall and `.` a floor:

    ####################
    #..................#
    #.###.#######.###..#
    #.#.............#..#
    #.#.##.#####.##.#..#
    #......#...#.......#
    #.####.#...#.####..#
    #..................#
    #.####.##.##.####..#
    #......#...#.......#
    #.##.#.#.#.#.#.##..#
    #....#...#...#.....#
    #.##.#####.#####.#.#
    #..................#
    ####################

## The rules

The game goes by updates, sixty a second.

- **The keeper** starts at column 1, row 1. When an arrow key is pressed, it goes one cell that way, unless that cell is a
  wall. If several arrows are pressed in the same update, the first of up, down, left and right counts.
- **There is always one lantern,** on a floor cell. Where each one lights up comes from a number `s`, which is 7 when the
  game starts. To light the next lantern, `s` becomes `(s * 75 + 74) mod 65537`, and the cell is at column `s mod 20`
  and row `(s div 20) mod 15`; if that cell is a wall or is where the keeper is, `s` changes again in the same way, until
  it is a floor and not the keeper's. The first lantern of the game is lit so too.
- **When the keeper gets to the lantern,** the score goes up by one and the next lantern is lit.

What the window shows is up to you, but it has to show the maze, the keeper, the lantern and the score.

## Playing it back

`./game -replay FILE` plays the game with no window, as fast as it goes, with the keys that FILE says, and writes to its
standard output what it is asked to. Each line of FILE is one of:

- `12 right`: the key is pressed at update 12. The keys are `up`, `down`, `left` and `right`.
- `show 30`: after update 30, it writes the state of the game.

The updates go from 1 to the last one that FILE names. The state is written as these lines:

    update 30
    score 2
    keeper 5 7
    lantern 12 10

with the keeper's column and row, and the lantern's.
