import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import vm from "node:vm";

const root = join(dirname(fileURLToPath(import.meta.url)), "..");
const context = { console, module: { exports: {} }, globalThis: {} };
context.globalThis = context;
context.window = context;
vm.runInNewContext(readFileSync(join(root, "js/input.js"), "utf8"), context);
const Input = context.PuffboundInput;

function pad(partial) {
  const buttons = Array.from({ length: 16 }, () => ({ pressed: false, value: 0 }));
  const axes = [0, 0, 0, 0];
  if (partial.buttons) {
    for (const [i, v] of Object.entries(partial.buttons)) {
      buttons[i] = { pressed: !!v, value: v ? 1 : 0 };
    }
  }
  if (partial.axes) {
    partial.axes.forEach((v, i) => {
      axes[i] = v;
    });
  }
  return {
    id: partial.id || "Xbox Wireless Controller (STANDARD GAMEPAD)",
    mapping: partial.mapping || "standard",
    buttons,
    axes,
  };
}

assert.equal(Input.isXboxPad(pad({})), true);
assert.equal(Input.isXboxPad({ id: "Generic USB Joystick", mapping: "" }), false);

const idle = Input.readStandardPad(pad({}));
assert.equal(idle.jump, false);
assert.equal(idle.left, false);

const jump = Input.readStandardPad(pad({ buttons: { 0: true } }));
assert.equal(jump.jump, true);
assert.equal(jump.confirm, true);

const inhaleX = Input.readStandardPad(pad({ buttons: { 2: true } }));
assert.equal(inhaleX.inhale, true);

const inhaleB = Input.readStandardPad(pad({ buttons: { 1: true } }));
assert.equal(inhaleB.inhale, true);

const drop = Input.readStandardPad(pad({ buttons: { 3: true } }));
assert.equal(drop.drop, true);

const pause = Input.readStandardPad(pad({ buttons: { 9: true } }));
assert.equal(pause.pause, true);

const leftStick = Input.readStandardPad(pad({ axes: [-0.9, 0] }));
assert.equal(leftStick.left, true);
assert.equal(leftStick.right, false);

const dead = Input.readStandardPad(pad({ axes: [0.1, -0.1] }));
assert.equal(dead.left, false);
assert.equal(dead.right, false);
assert.equal(dead.up, false);

const dpad = Input.readStandardPad(pad({ buttons: { 15: true, 13: true } }));
assert.equal(dpad.right, true);
assert.equal(dpad.down, true);

const tracker = Input.createTracker();
tracker.injectPad(pad({ buttons: { 0: true } }));
const first = tracker.frame();
assert.equal(first.pressed.jump, true);
assert.equal(first.held.jump, true);
const second = tracker.frame();
assert.equal(second.pressed.jump, false);
assert.equal(second.held.jump, true);
tracker.injectPad(pad({}));
const third = tracker.frame();
assert.equal(third.released.jump, true);

const tap = Input.createTracker();
tap.setKey("ArrowDown", true);
tap.setKey("ArrowDown", false);
const tapped = tap.frame();
assert.equal(tapped.pressed.down, true, "a quick Down tap should still register");
const afterTap = tap.frame();
assert.equal(afterTap.held.down, false);

console.log("input.test.mjs: all assertions passed");
