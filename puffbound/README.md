# Puffbound

A 2-D platformer about a pink puff who inhales foes, copies their powers, and floats across four stages. Built for PC with an **Xbox controller** as the main way to play. Keyboard works too.

Puffbound is its own project.

## Play on Windows

1. Plug in an Xbox controller (USB or Xbox Wireless).
2. Open `index.html` in Microsoft Edge or Google Chrome.
3. Press **A** on the controller so the browser can see the pad.
4. Choose **Start Adventure**.

If the browser blocks local scripts, serve this folder:

```bash
python -m http.server 8765
```

Then open `http://127.0.0.1:8765`.

## Xbox controls

| Input | Action |
| --- | --- |
| Left stick / D-pad | Move |
| A | Jump. Press A again in the air to hover. Press A to flap. Down drops the puff. |
| X or B | Hold to inhale. With a foe in your mouth, press again to spit a star. |
| Down | Swallow what you inhaled. Copy Fire, Ice, Spark, Blade, or Beam from glowing foes. |
| X or B with a copied power | Use that power |
| Y | Drop the copied power |
| Down while hovering | Puff out a small air shot |
| Up at a door | Leave the stage |
| Menu / Start | Pause |

The standard Gamepad mapping is used, which is what Windows reports for Xbox controllers in Edge and Chrome.

## Keyboard

- Move: arrows or WASD
- Jump / hover: Z, K, or Space
- Inhale / power: X, J, or Shift
- Drop power: C or L
- Pause: Esc or P
- Start / confirm: Enter

## Stages

1. Sunmeadow
2. Frostcave
3. Star Keep
4. Throne of Bramble

## Tests

```bash
node tests/input.test.mjs
node tests/levels.test.mjs
node tests/gameplay.test.mjs
```
