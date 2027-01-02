(function (root) {
  "use strict";

  function createAudio() {
    var ctx = null;
    var master = null;
    var musicTimer = null;
    var musicStep = 0;
    var muted = false;
    var unlocked = false;

    function ensure() {
      if (ctx) return ctx;
      var AC = root.AudioContext || root.webkitAudioContext;
      if (!AC) return null;
      ctx = new AC();
      master = ctx.createGain();
      master.gain.value = 0.18;
      master.connect(ctx.destination);
      return ctx;
    }

    function unlock() {
      var audio = ensure();
      if (!audio) return;
      if (audio.state === "suspended") audio.resume();
      unlocked = true;
    }

    function tone(freq, dur, type, gain, slide) {
      if (muted || !unlocked) return;
      var audio = ensure();
      if (!audio) return;
      var now = audio.currentTime;
      var osc = audio.createOscillator();
      var g = audio.createGain();
      osc.type = type || "square";
      osc.frequency.setValueAtTime(freq, now);
      if (slide) osc.frequency.exponentialRampToValueAtTime(Math.max(40, slide), now + dur);
      g.gain.setValueAtTime(gain || 0.2, now);
      g.gain.exponentialRampToValueAtTime(0.001, now + dur);
      osc.connect(g);
      g.connect(master);
      osc.start(now);
      osc.stop(now + dur + 0.02);
    }

    function noise(dur, gain) {
      if (muted || !unlocked) return;
      var audio = ensure();
      if (!audio) return;
      var now = audio.currentTime;
      var buffer = audio.createBuffer(1, Math.floor(audio.sampleRate * dur), audio.sampleRate);
      var data = buffer.getChannelData(0);
      for (var i = 0; i < data.length; i++) data[i] = Math.random() * 2 - 1;
      var src = audio.createBufferSource();
      var g = audio.createGain();
      var filter = audio.createBiquadFilter();
      filter.type = "lowpass";
      filter.frequency.value = 900;
      src.buffer = buffer;
      g.gain.setValueAtTime(gain || 0.12, now);
      g.gain.exponentialRampToValueAtTime(0.001, now + dur);
      src.connect(filter);
      filter.connect(g);
      g.connect(master);
      src.start(now);
    }

    var MELODY = [523, 659, 784, 659, 587, 698, 880, 698, 523, 659, 784, 1046, 880, 784, 659, 587];
    var BASS = [131, 131, 165, 165, 147, 147, 196, 196];

    function startMusic() {
      if (musicTimer || muted) return;
      unlock();
      musicStep = 0;
      musicTimer = root.setInterval(function () {
        if (muted || !unlocked) return;
        var note = MELODY[musicStep % MELODY.length];
        var bass = BASS[Math.floor(musicStep / 2) % BASS.length];
        tone(note, 0.16, "triangle", 0.07);
        if (musicStep % 2 === 0) tone(bass, 0.22, "sine", 0.08);
        musicStep += 1;
      }, 180);
    }

    function stopMusic() {
      if (musicTimer) {
        root.clearInterval(musicTimer);
        musicTimer = null;
      }
    }

    return {
      unlock: unlock,
      startMusic: startMusic,
      stopMusic: stopMusic,
      toggleMute: function () {
        muted = !muted;
        if (muted) stopMusic();
        return muted;
      },
      isMuted: function () {
        return muted;
      },
      jump: function () {
        tone(420, 0.12, "square", 0.16, 720);
      },
      hover: function () {
        tone(300, 0.08, "sine", 0.08, 240);
      },
      inhale: function () {
        noise(0.08, 0.08);
      },
      swallow: function () {
        tone(220, 0.16, "triangle", 0.16, 140);
      },
      spit: function () {
        tone(180, 0.14, "sawtooth", 0.14, 90);
        noise(0.08, 0.1);
      },
      ability: function () {
        tone(640, 0.1, "square", 0.12, 880);
      },
      hurt: function () {
        tone(180, 0.22, "sawtooth", 0.16, 70);
      },
      collect: function () {
        tone(880, 0.08, "triangle", 0.12);
        tone(1174, 0.12, "triangle", 0.1);
      },
      door: function () {
        tone(392, 0.12, "triangle", 0.12);
        tone(523, 0.16, "triangle", 0.12);
        tone(659, 0.22, "triangle", 0.12);
      },
      land: function () {
        noise(0.05, 0.06);
      },
      pause: function () {
        tone(330, 0.08, "square", 0.1);
      },
    };
  }

  root.PuffboundAudio = { createAudio: createAudio };
})(typeof window !== "undefined" ? window : globalThis);
