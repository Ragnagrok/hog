# Hög, for who writes a game with it

Hög makes 2D games in Hago, with LÖVE's names, on Ebitengine. What an agent needs to write or change one is here,
with every name; Hago itself, for what is not of games, is in
[its AGENTS.md](https://github.com/Ragnagrok/hago/blob/main/AGENTS.md). A whole game, with its rules apart from what
draws it and its tests, is `examples/catch`: read its three files, some 130 lines, and write yours so.

## The commands

```sh
hago verify -i LIB GAME             # after each change: lays out, checks (every error at once) and tests; LIB is Hög's lib/
hago api -i LIB Hog.Graphics        # what a module exports, a line for each name
hog shot GAME -at 1,60,120 -hold 10-90:right -press 30:space,60:click@400x300 -o shot.png
hog build GAME -o FILE              # an executable; hog web GAME -o DIR makes a page
```

**Look at the game.** `hog shot` plays it with no window, as fast as it goes, and leaves what it draws at those updates
(sixty are a second) side by side in one picture, which you can open. Choose the moments that say something: the start,
a key held, what happens when it is over. A callback that fails is said on standard error, and the picture is of the
error. `-press` gives a key at an update, or clicks, and the mouse stays there; `-hold` holds a key from one update to
another. It is the same picture each time but for what comes from `newStdGen`: a game that takes its seed from its
arguments, or starts with `mkStdGen 1`, is the same too.

## How a game is written

- **The rules are pure,** in a module of their own: a type for the game, `newGame`, and `step :: Double -> Controls ->
  Game -> Game`. The tests play it: `step (1 / 60) noControls {held = ["right"]} game`. A `foldl` of `step` is ten
  seconds of play.
- `Main.hgo` loads images, fonts and sounds before `play`, and has what draws.
- `update` runs sixty times a second, always with `1 / 60`. What moves is moved by `speed * dt`.
- The window is 800 by 600 if `config` does not say another; `0, 0` is its upper left corner, and `y` goes down.
- Draw all of it on each frame, from back to front. A colour stays until the next `setColor`, also over images: white
  before them.
- Random numbers come from a generator kept in the game: `let (x, gen) = randomR (1, 6) game.gen in game {gen, dice = x}`.

## Every name

```
Hog.Play      play :: Config -> Play game -> IO ()      Play {start :: game, update :: Double -> Controls -> game -> game, view :: game -> IO ()}
              escape ends it.  With sounds, files or an end of its own:
              playWith :: Config -> PlayWith game effect -> IO game
              PlayWith {start, update :: Double -> Controls -> game -> (game, [effect]), perform :: effect -> IO (), view}
              Controls {held, pressed :: [String] (keys), mouse :: Mouse, pads :: [Pad]}      noControls      noPad
              Mouse {x, y :: Double, held, pressed :: [Int] (1 left, 2 right, 3 middle), wheel :: Double}
              config {title = "...", width = 800, height = 600, identity = "..."}
  keys        "a" "1" "space" "return" "escape" "up" "down" "left" "right" "lshift" "lctrl" "tab" "backspace" "f1"
Hog.Graphics  all give IO () but for what is said; numbers are Double.  import qualified, with (DrawMode (..), Align (..))
              setColor r g b a, setBackgroundColor r g b a (0 to 1)      clear r g b a
              rectangle Fill x y w h (or Line)      circle Fill x y radius      line x1 y1 x2 y2      polygon Fill [x1, y1, x2, y2, ...]
              print text x y      printf text x y width AlignCenter (AlignLeft, AlignRight)
              newFont "a.ttf" size, defaultFont size :: IO Font      setFont font      textWidth font text, textHeight font :: Double
              newImage "a.png" :: IO Image      newQuad image x y w h :: Image (Ints)      imageWidth, imageHeight :: Image -> Int
              drawAt image x y      draw image (at x y) {r = angle, sx = 2, sy = 2, ox = 16, oy = 16} (ox, oy: the point of it that is at x, y)
              push, pop, origin, translate x y, scale x y, rotate angle
              newCanvas w h :: IO Image      renderTo canvas action
              newShader "a.kage", newShaderFrom source :: IO Shader      setShader shader, noShader, send shader "Name" [x], sendImage shader n image
Hog.Audio     newSource "a.wav" :: IO Source (wav, ogg, mp3)      play, stop source      isPlaying      setVolume source 0.5      setLooping source True
Hog.Filesystem  write file text      read file :: IO (Maybe String)      exists      remove      setIdentity name, before playWith reads
Hog           run config callbacks {load, update, draw, keypressed = \key -> ...}      quit      LÖVE's own style, with IORefs
Hog.Keyboard  isDown "left" :: IO Bool      Hog.Mouse  getX, getY, getPosition, isDown 1      Hog.Timer  getTime, getFPS      Hog.Joystick
```
