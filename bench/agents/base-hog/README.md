# The stack

Hög, which makes 2D games in Hago, a language that looks like Haskell and compiles to Go, on Ebitengine. It is
installed.

It is newer than what you know, so read its documentation for agents first:
`HOG/AGENTS.md`. Its modules are in `HOG/lib/`,
and games that work in its `examples/`. Read those, and change nothing there.

Before any command: `export PATH=BIN:$PATH`

    hago verify -i HOG/lib .    # lays out, checks and runs the tests, *Test.hgo
    hog build . -o game                                              # the executable
    hog shot . -at 1,60 -o shot.png                                  # what it draws then, with no window

Do not start the game in a window here: the tests, `hog shot` and `./game -replay` need none.
