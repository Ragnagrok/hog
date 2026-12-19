# Hög

Hög makes games in Hago the way [LÖVE](https://love2d.org) makes them in Lua, on
[Ebitengine](https://ebitengine.org), a game engine for Go. A game gives Hög its window and its
callbacks, and Hög calls them: `load` once, `update` sixty times a second, `draw` on every frame,
`keypressed` and `keyreleased` when a key goes down or up, `mousepressed`, `mousereleased` and
`wheelmoved` for the mouse, `gamepadpressed` and `gamepadreleased` for a gamepad, and `quit` when
the game ends. In the callbacks, the game draws and asks, with LÖVE's names: `Graphics.rectangle`,
`Graphics.print`, `Keyboard.isDown "left"`, `Audio.play`. Someone who has written a LÖVE game
knows where everything is.

The same game runs in a window and in a browser, compiled to WebAssembly. Two of the examples
play below, in this page.

## A game

This is most of `examples/lights`, which plays below: the callbacks, and what `draw` does on each
frame. The rest of the file draws the town on a canvas once and loads the two shaders.

```haskell
main :: IO ()
main = do
  art <- newIORef Nothing
  world <- newIORef World {time = 0, click = (0, 0, -10), on = True}
  Hog.run Hog.config {title = "Lights"} Hog.callbacks
    { load = loadArt >>= writeIORef art . Just
    , update = \dt -> modifyIORef world (\w -> w {time = w.time + dt})
    , draw = do
        a <- readIORef art
        w <- readIORef world
        mapM_ (paint w) a
    , mousepressed = \x y _ -> modifyIORef world (\w -> w {click = (x, y, w.time)})
    , keypressed = \key -> case key of
        "space" -> modifyIORef world (\w -> w {on = not w.on})
        "escape" -> Hog.quit
        _ -> pure ()
    }

paint :: World -> Art -> IO ()
paint w a = do
  mx <- Mouse.getX
  my <- Mouse.getY
  Graphics.renderTo a.lights (do
    Graphics.setColor 0 0 0 0.12
    Graphics.rectangle Fill 0 0 800 600
    lamp mx my (1, 0.95, 0.8)
    forM_ [0, 1, 2] (\i -> do
      let t = w.time * 0.7 + i * 2.1
      lamp (400 + 330 * cos t) (330 + 150 * sin (t * 1.7)) (0.3 + 0.35 * i, 0.5, 1 - 0.4 * i)))
  Graphics.setColor 1 1 1 1
  Graphics.renderTo a.scene (do
    Graphics.setShader a.byLight
    Graphics.drawAt a.town 0 0)
  let (cx, cy, ct) = w.click
  Graphics.send a.television "Time" [w.time]
  Graphics.send a.television "Click" [cx, cy, ct]
  if w.on then Graphics.setShader a.television else Graphics.noShader
  Graphics.drawAt a.scene 0 0
  Graphics.noShader
  Graphics.print "click: a ripple   space: the television" 12 574
```

The state is the game's own: here it is kept in `IORef`s, as a Lua game keeps it in globals.

`update` is always given 1/60 of a second, so a game runs the same on every machine; `draw` runs
once for each frame the screen shows.

## A game as a value

For those who are starting with functional programming there is another way, Elm's: the game is a
value, a pure function gives the next one, and another draws it. This is a whole program, a square
that the right arrow moves:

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

`controls` is a value too, with the keys held and pressed, the mouse and the gamepads, so a test
can play the game without a window. Asteroids, below, is written this way: a step is a function of
the time, the controls and the game, giving the next game and its effects (a shot's sound, the best
score saved), which the program then performs.

## What it can do

- **Drawing:** colours, rectangles, circles, lines and polygons; images from PNG or JPEG files,
  turned, scaled and tinted, and frames of a sheet; text in Go's own font or a TrueType one,
  broken into lines and aligned in a width.
- **A camera:** `push`, `pop`, `translate`, `scale` and `rotate`, as in LÖVE.
- **Canvases:** draw on an image, and draw the image as any other.
- **Shaders** in Kage, Ebitengine's language, which looks like Go: given numbers and images from
  the game, applied to images and rectangles.
- **Sound:** WAV, Ogg Vorbis and MP3 files, played once or looping, louder or softer.
- **Input:** the keyboard with LÖVE's key names (`"space"`, `"return"`, `"up"`), the mouse and its
  wheel, and gamepads with LÖVE's button names (`"a"`, `"dpup"`, `"leftx"`).
- **Files** kept between runs, in a directory of the game's own (in the browser, in the page's
  storage), for a best score or a saved game.
- **An error screen:** when a callback fails, the window says why instead of vanishing.
- **WebAssembly:** `hog web` makes a page of the game, for any server of files.

Not yet: blend modes, integer variables in shaders, and the clipboard.

## Install and run

Hög needs Hago's compiler, `hago`, and Go. On Linux, Ebitengine also needs the X11 and OpenGL
development libraries. A game is a directory with `Main.hgo` and the modules it imports, and its
images and sounds next to them. The `hog` script, in Hög's repository, runs it or builds it:

```console
$ git clone https://github.com/Ragnagrok/hog
$ cd hog
$ ./hog run examples/pong      # build the game and run it in a window
$ ./hog build examples/pong    # one file, with its images and sounds inside
$ ./hog shot examples/pong -at 1,60,120   # what it draws at those updates, in a picture
$ ./hog web examples/pong      # a web page of the game, in examples/pong/web
$ ./hog serve examples/pong    # that page, served on localhost:8080
```

`hog` uses the `hago` on the `PATH`, or the one `HAGO` names. The first build downloads
Ebitengine through Go's module proxy.

A page made by `hog web` is `index.html`, the game in `game.wasm` (some 21 MB, 5 MB as a server
sends it compressed) and Go's `wasm_exec.js`. In a browser, saved files are kept in the page's
storage, sounds play only after a first key or click, and closing the tab does not run `quit`.

## Play

Click on a game to give it the keyboard. Escape ends it; reload the page to play again.

- [Asteroids](/hog/asteroids/index.html): a ship that turns, thrusts and fires, rocks that split,
  sounds, waves, and the best score kept. Enter starts, the left and right arrows turn, the up
  arrow thrusts, space fires, P pauses.
- [Lights](/hog/lights/index.html): canvases and shaders. A town by night, lit by lamps whose
  trails fade, seen through an old television. The mouse carries a lamp, a click makes a ripple,
  space turns the television off and on.

Hög's repository has four more examples: Catch, a first game written as a value, with the tests of
its rules; Pong for two players at one keyboard (W and S, the arrows, space to serve); Targets
(click on the targets before they shrink away); and a camera over a world bigger than the window.
