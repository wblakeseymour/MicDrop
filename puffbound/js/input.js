(function (root) {
  "use strict";

  var DEADZONE = 0.28;
  var STICK_ON = 0.45;

  var ACTIONS = [
    "left",
    "right",
    "up",
    "down",
    "jump",
    "inhale",
    "drop",
    "pause",
    "confirm",
    "back",
  ];

  function emptyState() {
    var state = { source: "none", padName: "", connected: false };
    for (var i = 0; i < ACTIONS.length; i++) {
      state[ACTIONS[i]] = false;
    }
    state.axisX = 0;
    state.axisY = 0;
    return state;
  }

  function buttonDown(pad, index) {
    if (!pad || !pad.buttons || !pad.buttons[index]) return false;
    var button = pad.buttons[index];
    if (typeof button === "object") {
      return !!button.pressed || button.value > 0.5;
    }
    return button > 0.5;
  }

  function axisValue(pad, index) {
    if (!pad || !pad.axes || typeof pad.axes[index] !== "number") return 0;
    var value = pad.axes[index];
    if (Math.abs(value) < DEADZONE) return 0;
    var sign = value < 0 ? -1 : 1;
    var mag = (Math.abs(value) - DEADZONE) / (1 - DEADZONE);
    return sign * Math.min(1, mag);
  }

  function isXboxPad(pad) {
    if (!pad) return false;
    var id = String(pad.id || "").toLowerCase();
    return (
      pad.mapping === "standard" ||
      id.indexOf("xbox") !== -1 ||
      id.indexOf("xinput") !== -1 ||
      id.indexOf("microsoft") !== -1 ||
      id.indexOf("045e") !== -1
    );
  }

  function readStandardPad(pad) {
    var state = emptyState();
    if (!pad) return state;

    var ax = axisValue(pad, 0);
    var ay = axisValue(pad, 1);
    state.axisX = ax;
    state.axisY = ay;
    state.left = ax <= -STICK_ON || buttonDown(pad, 14);
    state.right = ax >= STICK_ON || buttonDown(pad, 15);
    state.up = ay <= -STICK_ON || buttonDown(pad, 12);
    state.down = ay >= STICK_ON || buttonDown(pad, 13);

    var a = buttonDown(pad, 0);
    var b = buttonDown(pad, 1);
    var x = buttonDown(pad, 2);
    var y = buttonDown(pad, 3);
    var start = buttonDown(pad, 9);
    var back = buttonDown(pad, 8);

    state.jump = a;
    state.confirm = a || start;
    state.inhale = x || b;
    state.drop = y;
    state.pause = start;
    state.back = b || back;
    state.source = "gamepad";
    state.padName = pad.id || "Xbox Controller";
    state.connected = true;
    return state;
  }

  function mergeStates(base, extra) {
    var out = emptyState();
    for (var i = 0; i < ACTIONS.length; i++) {
      var key = ACTIONS[i];
      out[key] = !!(base[key] || extra[key]);
    }
    out.axisX = extra.connected ? extra.axisX : base.axisX;
    out.axisY = extra.connected ? extra.axisY : base.axisY;
    out.connected = !!(base.connected || extra.connected);
    out.padName = extra.padName || base.padName;
    if (extra.connected && base.source === "keyboard") out.source = "both";
    else if (extra.connected) out.source = "gamepad";
    else out.source = base.source;
    return out;
  }

  function firstPad(list) {
    if (!list) return null;
    var fallback = null;
    for (var i = 0; i < list.length; i++) {
      var pad = list[i];
      if (!pad) continue;
      if (isXboxPad(pad)) return pad;
      if (!fallback) fallback = pad;
    }
    return fallback;
  }

  function createTracker() {
    var keys = Object.create(null);
    var latched = Object.create(null);
    var prev = emptyState();
    var injected = null;
    var lastPadName = "";

    function setKey(code, down) {
      keys[code] = down;
      if (down) latched[code] = true;
    }

    function keyOn(code) {
      return !!(keys[code] || latched[code]);
    }

    function readKeyboard() {
      var state = emptyState();
      state.left = !!(keyOn("ArrowLeft") || keyOn("KeyA"));
      state.right = !!(keyOn("ArrowRight") || keyOn("KeyD"));
      state.up = !!(keyOn("ArrowUp") || keyOn("KeyW"));
      state.down = !!(keyOn("ArrowDown") || keyOn("KeyS"));
      state.jump = !!(keyOn("Space") || keyOn("KeyZ") || keyOn("KeyK"));
      state.inhale = !!(keyOn("KeyX") || keyOn("KeyJ") || keyOn("ShiftLeft") || keyOn("ShiftRight"));
      state.drop = !!(keyOn("KeyC") || keyOn("KeyL"));
      state.pause = !!(keyOn("Escape") || keyOn("KeyP") || keyOn("Enter"));
      state.confirm = !!(keyOn("Enter") || keyOn("Space") || keyOn("KeyZ"));
      state.back = !!(keyOn("Escape") || keyOn("Backspace"));
      state.axisX = (state.right ? 1 : 0) - (state.left ? 1 : 0);
      state.axisY = (state.down ? 1 : 0) - (state.up ? 1 : 0);
      var any = false;
      for (var i = 0; i < ACTIONS.length; i++) {
        if (state[ACTIONS[i]]) any = true;
      }
      state.source = any ? "keyboard" : "none";
      return state;
    }

    function pollPads() {
      if (injected) return injected;
      var nav = root.navigator;
      if (!nav || typeof nav.getGamepads !== "function") return null;
      try {
        return firstPad(nav.getGamepads());
      } catch (err) {
        return null;
      }
    }

    function snapshot() {
      var keyboard = readKeyboard();
      var pad = pollPads();
      var padState = pad ? readStandardPad(pad) : emptyState();
      if (pad) lastPadName = padState.padName;
      var merged = mergeStates(keyboard, padState);
      if (!pad && lastPadName) merged.padName = lastPadName;
      merged.padConnected = !!pad;
      return merged;
    }

    function frame() {
      var now = snapshot();
      var result = {
        held: now,
        pressed: emptyState(),
        released: emptyState(),
        padConnected: now.padConnected,
        padName: now.padName,
        source: now.source,
      };
      for (var i = 0; i < ACTIONS.length; i++) {
        var key = ACTIONS[i];
        result.pressed[key] = !!now[key] && !prev[key];
        result.released[key] = !now[key] && !!prev[key];
      }
      prev = now;
      latched = Object.create(null);
      return result;
    }

    return {
      setKey: setKey,
      frame: frame,
      injectPad: function (pad) {
        injected = pad;
      },
      clearInjectedPad: function () {
        injected = null;
      },
      usingPad: function () {
        return !!pollPads();
      },
    };
  }

  var api = {
    DEADZONE: DEADZONE,
    ACTIONS: ACTIONS,
    emptyState: emptyState,
    readStandardPad: readStandardPad,
    isXboxPad: isXboxPad,
    firstPad: firstPad,
    createTracker: createTracker,
    buttonDown: buttonDown,
    axisValue: axisValue,
  };

  root.PuffboundInput = api;
  if (typeof module !== "undefined" && module.exports) {
    module.exports = api;
  }
})(typeof window !== "undefined" ? window : globalThis);
