# The stack

Go 1.27 with its standard library, and Ebitengine v2.10.6 for the window, which go.mod has. It is installed.

    go vet ./...          # types and more
    go test ./...         # the tests
    go build -o game .    # the executable

Do not start the game in a window here: the tests and `./game -replay` need none.
