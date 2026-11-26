# Hög

Games in [Hago](https://github.com/Ragnagrok/hago), the way [LÖVE](https://love2d.org) makes
them in Lua, on [Ebitengine](https://ebitengine.org). A game gives Hög its window and its
callbacks, and Hög calls them: `load` once, `update` sixty times a second, `draw` on every
frame, `keypressed` and `keyreleased` when a key goes down or up.

```haskell
import qualified Hog
import Hog (Callbacks (..), Config (..))
import qualified Hog.Graphics as Graphics
import Hog.Graphics (DrawMode (..))
import qualified Hog.Keyboard as Keyboard
import Data.IORef

main :: IO ()
main = do
  x <- newIORef 400
  Hog.run Hog.config {title = "Hello"} Hog.callbacks
    { update = \dt -> do
        right <- Keyboard.isDown "right"
        when right (modifyIORef x (+ 200 * dt))
    , draw = do
        v <- readIORef x
        Graphics.rectangle Fill v 300 40 40
    , keypressed = \key -> when (key == "escape") Hog.quit
    }
```

```sh
HAGO=path/to/hago ./hog run examples/pong     # build and run
HAGO=path/to/hago ./hog build examples/pong   # build examples/pong/pong
```

A game is a directory with `Main.hgo` and the modules it imports. `hog` copies them and Hög's
modules (`lib/`) into `GAME/.hog`, compiles them with `hago` into `main.go`, and builds that
with Hög's glue (`glue/`) and Ebitengine. The first build downloads Ebitengine through Go's
module proxy. On Linux, Ebitengine needs the X11 and OpenGL development libraries.

## What there is

| Module | LÖVE's | What |
|---|---|---|
| `Hog` | `love.run`, `love.event.quit` | `run`, `Config` (title, width, height), `Callbacks`, `quit` |
| `Hog.Graphics` | `love.graphics` | `setColor`, `setBackgroundColor`, `rectangle`, `circle`, `line`, `print` |
| `Hog.Keyboard` | `love.keyboard` | `isDown`, with LÖVE's key names (`"a"`, `"space"`, `"return"`, `"up"`, `"lshift"`) |
| `Hog.Timer` | `love.timer` | `getFPS`, `getTime`, `getDelta` |

- **A fixed step.** `update` runs sixty times a second and is always given 1/60 as `dt`, so a game
  runs the same on every machine; `draw` runs once per frame the screen shows.
- **State is the game's.** Keep it in `IORef`s as a Lua game keeps it in globals, or keep one
  value and a pure function from a step to the next, as `examples/pong` does.
- **Text** is Ebitengine's small debug font, in white, for now.

`examples/pong` is Pong for two players at one keyboard: W and S, the arrows, space to serve.

## Testing a game

Two environment variables let a game run without anyone at the keyboard:
`HOG_PRESS=10:space,90:escape` gives `keypressed` those keys at those updates, and
`HOG_SCREENSHOT=50:shot.png` saves what is drawn at update 50 as a PNG and quits.

```sh
HOG_PRESS=10:space HOG_SCREENSHOT=50:pong.png examples/pong/.hog/game
```

## What Hago lacks for it

- **A program that gives Go a function gets Hago's concurrent runtime** (thunks that take a lock),
  since Go may call it from any goroutine. Ebitengine calls `update` and `draw` one after the
  other, never at once, so the sequential runtime would do; Hago has no way to say so yet.
- **Modules are found next to the main file or in Hago's library,** so `hog` copies Hög's next to
  the game's; and a Go module the program uses (Ebitengine) needs a `go.mod`, which `hog` brings.
