<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/logo.svg">
  <img src="docs/logo-light.svg" alt="" width="120">
</picture>

# Hög

Hög is a library for making 2D games in [Hago](https://github.com/Ragnagrok/hago), the way
[LÖVE](https://love2d.org) makes them in Lua, on [Ebitengine](https://ebitengine.org). The same
game runs in a window and in the browser: [some play here](https://hago.ragnagrok.com/en/hog).

A game gives Hög its window and its callbacks, and Hög calls them: `load` once, `update`
sixty times a second, `draw` on every frame, `keypressed` and `keyreleased` when a key goes
down or up, `mousepressed` and `mousereleased` when a mouse button does, `wheelmoved` when
the wheel turns, `gamepadpressed` and `gamepadreleased` when a gamepad's button goes down or
up, and `quit` when the game ends, by `Hog.quit` or by its window being closed.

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
HAGO=path/to/hago ./hog build examples/pong   # build examples/pong/pong, one file with its images and sounds
HAGO=path/to/hago ./hog shot examples/pong -at 1,60,120   # what it draws then, in examples/pong/shot.png
HAGO=path/to/hago ./hog web examples/pong     # build a web page in examples/pong/web
HAGO=path/to/hago ./hog serve examples/pong   # build it and serve it on localhost:8080
```

A game is a directory with `Main.hgo` and the modules it imports. `hog` compiles them with
`hago`, which finds Hög's modules in `lib/` through `-i`, into `GAME/.hog/go/main.go`, and builds
that with Hög's glue (`glue/`) and Ebitengine. The first build downloads Ebitengine through Go's
module proxy. On Linux, Ebitengine needs the X11 and OpenGL development libraries.

`./check.sh` builds every example, as a program and as a web page, runs the tests of the rules of
those that have them, and checks the layout of the source.

## A game as a value

`Hog.Play` is another way to write a game, in Elm's style, for those who are starting with
functional programming: the game is a value, a pure function gives the next one, and another
draws it. There are no `IORef`s and no callbacks:

```haskell
import Hog.Play
import qualified Hog.Graphics as Graphics
import Hog.Graphics (DrawMode (..))

main :: IO ()
main = play config {title = "Hello"} Play
  { start = 400
  , update = \dt controls x -> if elem "right" controls.held then x + 200 * dt else x
  , view = \x -> Graphics.rectangle Fill x 300 40 40
  }
```

- **`controls`** is a value too: the keys `held` and those just `pressed`, by LÖVE's names, the
  `mouse` and the gamepads (`pads`). So a test calls `update` with the controls it likes,
  `noControls {held = ["right"]}`, and needs no window: `examples/catch/GameTest.hgo`.
- **`view`** draws with `Hog.Graphics`. Images, fonts and sounds are loaded in `main` before `play`,
  and given to it: `view = draw ship`.
- **Random numbers** come from a `StdGen` (`System.Random`) kept in the game, as `examples/catch`
  does.
- **Escape** or closing the window ends it.
- **Sounds, and anything else a step does,** are for `playWith`: its `update` gives the next game
  and a list of effects, a type of the game's own, and `perform` says what each one does, as in
  `examples/asteroids`. There Escape does nothing by itself: an effect runs `Hog.quit`. When the
  game ends, `playWith` gives it as it was, to save it.

## What there is

| Module | LÖVE's | What |
|---|---|---|
| `Hog` | `love.run`, `love.event.quit`, `love.errorhandler` | `run`, `Config` (title, width, height), `Callbacks`, `quit`, and a screen that says why a callback failed |
| `Hog.Graphics` | `love.graphics` | colours (`setColor`, `setBackgroundColor`); shapes (`rectangle`, `circle`, `line`, `polygon`); images from PNG or JPEG files (`newImage`, `newQuad` for a frame of a sheet, `draw` turned, scaled and tinted, `drawAt`); fonts (`newFont` from a TrueType file, `defaultFont`, Go's own, `setFont`, `textWidth`); text (`print`, `printf` broken into lines and aligned in a width); a camera (`push`, `pop`, `translate`, `scale`, `rotate`, `origin`); canvases (`newCanvas`, `renderTo`, `clear`), drawn as images are; shaders in Kage, Ebitengine's language (`newShader`, `newShaderFrom`, `setShader`, `noShader`, `send`, `sendImage`) |
| `Hog.Play` | | [a game as a value](#a-game-as-a-value): `play`, `playWith`, `Controls` |
| `Hog.Keyboard` | `love.keyboard` | `isDown`, with LÖVE's key names (`"a"`, `"space"`, `"return"`, `"up"`, `"lshift"`) |
| `Hog.Mouse` | `love.mouse` | `getPosition`, `getX`, `getY`, `isDown` (1 left, 2 right, 3 middle) |
| `Hog.Joystick` | `love.joystick` | gamepads: `getJoystickCount`, `getName`, `isGamepadDown`, `getGamepadAxis`, with LÖVE's names (`"a"`, `"dpup"`, `"leftx"`, `"triggerleft"`) |
| `Hog.Filesystem` | `love.filesystem` | files kept between runs, in a directory of the game's own: `write`, `read`, `exists`, `remove`, `getSaveDirectory`, `setIdentity` |
| `Hog.Audio` | `love.audio` | `newSource` from a WAV, Ogg Vorbis or MP3 file, `play`, `stop`, `isPlaying`, `setVolume`, `setLooping` |
| `Hog.Timer` | `love.timer` | `getFPS`, `getTime`, `getDelta` |

- **A fixed step.** `update` runs sixty times a second and is always given 1/60 as `dt`, so a game
  runs the same on every machine; `draw` runs once per frame the screen shows.
- **State is the game's.** Keep it in `IORef`s as a Lua game keeps it in globals, or keep one
  value and a pure function from a step to the next, as `examples/pong` does, or let `Hog.Play`
  keep it.
- **Files** (images, fonts, shaders, sounds) are read from the game's directory: `hog run` runs
  the game there. `hog build` and `hog web` put them in the binary, all but the `.hgo` and the
  hidden ones.
- **Shaders** apply to images and filled rectangles. For other shapes and text, draw them on a
  canvas, and the canvas through the shader.
- **Saved files** go to `~/.local/share/hog/IDENTITY` (the `identity` of the `Config`, its title
  unless it says otherwise), from when `run` starts: read them in `load`. To read one before
  `playWith`, call `Filesystem.setIdentity` first.
- **A failure** in a callback (`error`, a division by zero, an image `newImage` cannot read)
  does not make the window vanish, as in LÖVE: Hög prints `error:` and the reason on standard
  error, stops the sounds, shows the reason in the window, and runs no callback again, not even
  `quit`. Escape or closing the window ends the program with status 1.
- **The end.** `Hog.quit` and closing the window run `quit` while the window is still open (if
  it fails, the window says why), and then `Hog.run` returns, so the cleanups around it
  (`finally` and `bracket`, from `Control.Exception`) run, after a failure too. `exitWith` in a
  callback ends the program with its status after the cleanups inside that callback and those
  around `Hog.run`, but without `quit`: `Hog.quit` is the way to end a game.
- **Not yet:** blend modes, integer variables in shaders, joysticks without a gamepad layout, and
  the clipboard.

## On the web

`hog web GAME` compiles the game to WebAssembly: a directory with `index.html`, `game.wasm` (21
MB, 5 MB as servers send it, with gzip) and Go's `wasm_exec.js`, for any server of files. The
game is the same program, with these differences:

- Saved files are in the page's `localStorage`.
- Closing the tab does not run `quit`: save when something happens, not only at the end.
- Browsers play no sound until a key or a click.

## Examples

Five games and a scene show it:

- `examples/catch`: a first game, on `Hog.Play`: catch the apples with the left and right arrows.
  Its rules are in `Game.hgo`, what draws it in `Main.hgo`, and the tests of the rules, with
  `Test.QuickCheck`, in `GameTest.hgo`.
- `examples/pong`: Pong for two players at one keyboard: W and S, the arrows, space to serve.
  With gamepads, the first moves the left paddle and the second the right one.
- `examples/targets`: click on the targets before they shrink away. An image with two frames,
  scaled and faded; fonts and coloured text; a sound; the mouse; the best score kept between
  runs. Its image and sound are made by `tools/targets-assets.go`, so they are no one else's.
- `examples/camera`: a camera over a world bigger than the window, moved with the arrows, turned
  with Q and E, zoomed with the wheel; a panel of text broken into lines.
- `examples/asteroids`: Asteroids, with a ship that turns, thrusts and fires, rocks that split,
  particles, sounds (the engine looping while it thrusts), waves, a title, a pause and a game
  over, the best score kept, and a gamepad. It is on `Hog.Play`: a step is a pure function of the
  time, the controls and the game, giving the next game and its effects (the sounds, the best
  score saved, the end). Its sounds are made by `tools/asteroids-assets.go`.
- `examples/lights`: canvases and shaders. A town drawn once on a canvas, lights whose trails
  fade on another, a shader that shows the one by the other, and a second one that is an old
  television, with a ripple at each click.

## Testing a game

The rules of a game on `Hog.Play` are pure functions, so their tests need no window and no
Ebitengine: they are properties in a file that ends in `Test.hgo`, which `hago` runs alone.

```sh
$HAGO test -i lib examples/catch
```

For the whole game, some environment variables let it run without anyone at the keyboard:
`HOG_PRESS=10:space,90:escape` gives `keypressed` those keys at those updates (and
`90:click@364x392` clicks the left button there), `HOG_HOLD=1-40:e` holds a key from update 1 to
40 for `Hog.Keyboard.isDown` and for the `held` of `Hog.Play`, and
`HOG_SCREENSHOT=50:shot.png` saves what is drawn at update 50 as a PNG and quits (the error
screen too, if a callback has failed by then; the program then exits with status 1). With
`HAGO_RANDOM_SEED` set, Hago's random numbers are the same on every run, so a test can know where
things are.

```sh
cd examples/targets && HAGO_RANDOM_SEED=7 HOG_PRESS=90:click@364x392 HOG_SCREENSHOT=93:hit.png .hog/game
```

On the web, `HOG_PRESS`, `HOG_HOLD` and `HAGO_RANDOM_SEED` come from the page's address:
`index.html?HOG_PRESS=10:space`.

## What it asks of Hago

- **Callbacks on one goroutine at a time.** A program that gives Go a function gets Hago's
  concurrent runtime, since Go may call it from any goroutine; Ebitengine calls the callbacks one
  at a time, so `Hog.run` is declared `foreign import go sequential`, and a game keeps the runtime
  for one goroutine, whose thunks take no lock (the race detector finds nothing in the examples).
- **`try` around each callback.** `Hog.run` gives Go each callback inside a `try`
  (`Control.Exception`), one call at a time; the error screen is drawn by the glue, and
  `Hog.run` ends a failed game with `exitWith`, from the main thread, so that the cleanups
  around it run.
- **One goroutine.** Ebitengine runs the game on the goroutine that called `RunGame` (its
  single thread mode), Hago's main one, since the callbacks run one at a time anyway. So an
  `exitWith` in a callback goes on, through Ebitengine, to the Hago code around `Hog.run`, as
  Hago lets a failure or an exit in a function Go calls back do when Hago code is below it on
  the same goroutine.
- **A search path for modules:** `hago -i lib` finds Hög's, next to the game's. A Go module the
  program uses (Ebitengine) needs a `go.mod`: `hago run` would use one above the program, but
  Hög's glue is Go of package `main`, which has to sit next to `main.go`, so `hog` builds it
  itself, with `glue/`'s `go.mod`.
