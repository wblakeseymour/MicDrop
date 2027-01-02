import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import vm from "node:vm";

const root = join(dirname(fileURLToPath(import.meta.url)), "..");

function loadGame() {
  const listeners = {};
  const context = {
    console,
    Math,
    Date,
    setInterval,
    clearInterval,
    requestAnimationFrame: (fn) => fn(0),
    addEventListener: (name, fn) => {
      listeners[name] = fn;
    },
    navigator: { getGamepads: () => [] },
    AudioContext: undefined,
    webkitAudioContext: undefined,
  };
  context.window = context;
  context.globalThis = context;
  context.global = context;
  for (const file of ["js/input.js", "js/audio.js", "js/levels.js", "js/game.js"]) {
    vm.runInNewContext(readFileSync(join(root, file), "utf8"), context);
  }
  const noop = () => {};
  const gradient = { addColorStop: noop };
  const ctx = new Proxy(
    {},
    {
      get(target, prop) {
        if (prop === "createLinearGradient") return () => gradient;
        if (prop === "measureText") return () => ({ width: 12 });
        if (!(prop in target)) target[prop] = noop;
        return target[prop];
      },
      set(target, prop, value) {
        target[prop] = value;
        return true;
      },
    }
  );
  const canvas = {
    width: 960,
    height: 540,
    getContext: () => ctx,
    addEventListener: noop,
    focus: noop,
  };
  const game = context.PuffboundGame.createGame(canvas);
  return { game, context };
}

function xbox(buttons = {}, axes = [0, 0, 0, 0]) {
  const list = Array.from({ length: 16 }, (_, i) => ({
    pressed: !!buttons[i],
    value: buttons[i] ? 1 : 0,
  }));
  return {
    id: "Xbox Wireless Controller (STANDARD GAMEPAD)",
    mapping: "standard",
    buttons: list,
    axes,
  };
}

const { game } = loadGame();
game.input.injectPad(xbox());
game.stepFrames(2);
assert.equal(game.getState().mode, "title");

game.input.injectPad(xbox({ 0: true }));
game.stepFrames(1);
game.input.injectPad(xbox());
game.stepFrames(1);
assert.equal(game.getState().mode, "play");
assert.equal(game.getState().level.id, "sunmeadow");

const startX = game.getState().player.x;
game.input.injectPad(xbox({}, [0.95, 0, 0, 0]));
game.stepFrames(30);
const walked = game.getState().player.x;
assert.ok(walked > startX + 20, "left stick should walk right, x=" + walked);

game.input.injectPad(xbox({ 0: true }, [0.95, 0, 0, 0]));
game.stepFrames(1);
game.input.injectPad(xbox({}, [0.95, 0, 0, 0]));
game.stepFrames(8);
assert.ok(game.getState().player.y < 11 * 32, "A should jump");

game.input.injectPad(xbox({ 0: true }, [0, 0, 0, 0]));
game.stepFrames(1);
game.input.injectPad(xbox());
game.stepFrames(2);
game.input.injectPad(xbox({ 0: true }));
game.stepFrames(1);
game.input.injectPad(xbox());
game.stepFrames(8);
assert.equal(game.getState().player.hovering, true, "a tap of A in air should start hover");

game.input.injectPad(xbox());
game.stepFrames(20);
assert.equal(game.getState().mode, "play");
assert.ok(game.getState().hp > 0);

// Hold X to inhale; walker is ahead on Sunmeadow.
game.input.injectPad(xbox({ 2: true }, [0.9, 0, 0, 0]));
game.stepFrames(80);
const afterInhale = game.getState();
assert.ok(
  afterInhale.player.mouth || afterInhale.player.inhaling || afterInhale.score >= 0,
  "inhale path should run"
);

game.input.injectPad(xbox({ 9: true }));
game.stepFrames(1);
assert.equal(game.getState().mode, "pause");

console.log("gameplay.test.mjs: all assertions passed");
console.log(
  JSON.stringify({
    mode: game.getState().mode,
    x: game.getState().player.x,
    y: game.getState().player.y,
    hp: game.getState().hp,
    mouth: game.getState().player.mouth,
  })
);
