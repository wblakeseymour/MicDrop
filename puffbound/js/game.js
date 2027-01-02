(function (root) {
  "use strict";

  var TILE = 32;
  var VIEW_W = 960;
  var VIEW_H = 540;
  var GRAVITY = 0.46;
  var MAX_FALL = 12;
  var WALK = 2.55;
  var AIR = 2.35;
  var JUMP_V = -8.8;
  var HOVER_LIFT = -0.4;
  var HOVER_GRAV = 0.12;
  var COYOTE = 8;
  var JUMP_BUF = 8;

  var ABILITIES = {
    none: { name: "Puff", color: "#ff8fb8", hat: null },
    fire: { name: "Fire", color: "#ff7a59", hat: "fire" },
    ice: { name: "Ice", color: "#8fe3ff", hat: "ice" },
    spark: { name: "Spark", color: "#ffe066", hat: "spark" },
    blade: { name: "Blade", color: "#8ee08a", hat: "blade" },
    beam: { name: "Beam", color: "#ffb347", hat: "beam" },
  };

  var ENEMY_ABILITY = {
    f: "fire",
    i: "ice",
    s: "spark",
    b: "blade",
    m: "beam",
  };

  function clamp(v, a, b) {
    return Math.max(a, Math.min(b, v));
  }

  function aabb(a, b) {
    return a.x < b.x + b.w && a.x + a.w > b.x && a.y < b.y + b.h && a.y + a.h > b.y;
  }

  function createGame(canvas) {
    var ctx = canvas.getContext("2d");
    var input = root.PuffboundInput.createTracker();
    var audio = root.PuffboundAudio.createAudio();
    var levels = root.PuffboundLevels.LEVELS;

    var keysBound = false;
    var running = false;
    var lastTs = 0;
    var acc = 0;
    var frameId = 0;

    var state = null;

    function bindKeys() {
      if (keysBound) return;
      keysBound = true;
      root.addEventListener("keydown", function (e) {
        input.setKey(e.code, true);
        if (
          ["ArrowUp", "ArrowDown", "ArrowLeft", "ArrowRight", "Space", "Tab"].indexOf(e.code) !== -1
        ) {
          e.preventDefault();
        }
        audio.unlock();
      });
      root.addEventListener("keyup", function (e) {
        input.setKey(e.code, false);
      });
      root.addEventListener("gamepadconnected", function () {
        audio.unlock();
      });
      canvas.addEventListener("pointerdown", function () {
        audio.unlock();
      });
    }

    function newGame() {
      state.mode = "play";
      state.levelIndex = 0;
      state.lives = 3;
      state.score = 0;
      state.hp = 6;
      state.maxHp = 6;
      state.ability = "none";
      loadLevel(0, true);
      audio.startMusic();
    }

    function loadLevel(index, resetCheckpoint) {
      var level = levels[index];
      state.levelIndex = index;
      state.level = level;
      state.tiles = [];
      state.enemies = [];
      state.items = [];
      state.projectiles = [];
      state.particles = [];
      state.floats = [];
      state.door = null;
      state.checkpoint = null;
      state.boss = null;
      state.camera = { x: 0, y: 0 };
      state.shake = 0;
      state.clearTimer = 0;
      state.banner = level.name;
      state.bannerTime = 120;
      state.time = 0;

      var spawn = { x: 64, y: 64 };
      var y, x, ch;
      for (y = 0; y < level.height; y++) {
        state.tiles[y] = [];
        for (x = 0; x < level.width; x++) {
          ch = level.rows[y].charAt(x);
          state.tiles[y][x] = ch === "#" || ch === "*" || ch === "=" || ch === "^" ? ch : ".";
          var px = x * TILE;
          var py = y * TILE;
          if (ch === "P") spawn = { x: px + 3, y: py + 4 };
          else if (ch === "D") state.door = { x: px + 4, y: py - 16, w: 24, h: 48 };
          else if (ch === "C") state.checkpoint = { x: px, y: py, active: false };
          else if (ch === "o") state.items.push(item("star", px + 8, py + 8));
          else if (ch === "h") state.items.push(item("food", px + 6, py + 6));
          else if (ch === "1") state.items.push(item("life", px + 6, py + 6));
          else if ("wfisbmyk".indexOf(ch) !== -1) state.enemies.push(makeEnemy(ch, px, py));
          else if (ch === "B") state.boss = makeBoss(px, py);
        }
      }

      if (resetCheckpoint || !state.respawn) {
        state.respawn = { x: spawn.x, y: spawn.y };
      }
      state.player = makePlayer(state.respawn.x, state.respawn.y);
      state.player.invuln = 100;
      if (state.ability !== "none") state.player.ability = state.ability;
    }

    function item(kind, x, y) {
      return { kind: kind, x: x, y: y, w: 16, h: 16, taken: false, bob: Math.random() * 6 };
    }

    function makePlayer(x, y) {
      return {
        x: x,
        y: y,
        w: 26,
        h: 26,
        vx: 0,
        vy: 0,
        facing: 1,
        onGround: false,
        coyote: 0,
        jumpBuf: 0,
        hovering: false,
        inhaling: false,
        mouth: null,
        ability: "none",
        crouch: false,
        invuln: 0,
        hurt: 0,
        dead: false,
        sx: 1,
        sy: 1,
        blink: 0,
        puff: 0,
        slash: 0,
        sparking: false,
        anim: 0,
      };
    }

    function makeEnemy(kind, x, y) {
      var flying = kind === "y";
      return {
        kind: kind,
        x: x + 4,
        y: flying ? y : y + 6,
        w: kind === "k" ? 24 : 22,
        h: kind === "k" ? 22 : 22,
        vx: kind === "y" ? 1.1 : 0.7,
        vy: 0,
        facing: -1,
        hp: kind === "k" ? 2 : 1,
        alive: true,
        inhaled: false,
        frozen: 0,
        homeY: y,
        t: Math.random() * 40,
        shoot: 60 + Math.floor(Math.random() * 50),
        ability: ENEMY_ABILITY[kind] || null,
        spiky: kind === "k",
      };
    }

    function makeBoss(x, y) {
      return {
        x: x,
        y: y - 20,
        w: 56,
        h: 52,
        vx: 0,
        vy: 0,
        facing: -1,
        hp: 14,
        maxHp: 14,
        alive: true,
        phase: 1,
        timer: 80,
        hurt: 0,
        onGround: false,
        state: "idle",
      };
    }

    function tileAt(tx, ty) {
      var level = state.level;
      if (ty < 0) return ".";
      if (ty >= level.height) return "#";
      if (tx < 0 || tx >= level.width) return "#";
      return state.tiles[ty][tx];
    }

    function solidAt(tx, ty) {
      var t = tileAt(tx, ty);
      return t === "#" || t === "*";
    }

    function rectTiles(ent, fn) {
      var x0 = Math.floor(ent.x / TILE);
      var y0 = Math.floor(ent.y / TILE);
      var x1 = Math.floor((ent.x + ent.w - 0.01) / TILE);
      var y1 = Math.floor((ent.y + ent.h - 0.01) / TILE);
      var ty, tx;
      for (ty = y0; ty <= y1; ty++) {
        for (tx = x0; tx <= x1; tx++) {
          if (fn(tx, ty, tileAt(tx, ty))) return true;
        }
      }
      return false;
    }

    function collideWorld(ent, oneWay) {
      ent.onGround = false;
      ent.x += ent.vx;
      rectTiles(ent, function (tx, ty, t) {
        if (t !== "#" && t !== "*") return false;
        if (ent.vx > 0) ent.x = tx * TILE - ent.w;
        else if (ent.vx < 0) ent.x = tx * TILE + TILE;
        ent.vx = 0;
        return false;
      });

      var prevBottom = ent.y + ent.h;
      ent.y += ent.vy;
      rectTiles(ent, function (tx, ty, t) {
        if (t === "#" || t === "*") {
          if (ent.vy > 0) {
            ent.y = ty * TILE - ent.h;
            ent.onGround = true;
          } else if (ent.vy < 0) {
            ent.y = ty * TILE + TILE;
          }
          ent.vy = 0;
          return false;
        }
        if (oneWay && t === "=" && ent.vy >= 0) {
          var top = ty * TILE;
          if (prevBottom <= top + 6) {
            ent.y = top - ent.h;
            ent.vy = 0;
            ent.onGround = true;
          }
        }
        return false;
      });

      var maxX = state.level.width * TILE - ent.w;
      var maxY = state.level.height * TILE - ent.h;
      ent.x = clamp(ent.x, 0, maxX);
      if (ent.y > maxY + 40) ent.fell = true;
    }

    function spawnParticle(x, y, color, n, speed) {
      var i;
      for (i = 0; i < n; i++) {
        state.particles.push({
          x: x,
          y: y,
          vx: (Math.random() - 0.5) * speed,
          vy: (Math.random() - 0.8) * speed,
          life: 18 + Math.random() * 16,
          color: color,
          size: 2 + Math.random() * 3,
        });
      }
    }

    function floatText(x, y, text, color) {
      state.floats.push({ x: x, y: y, text: text, color: color || "#fff", life: 50 });
    }

    function hurtPlayer(fromX) {
      var p = state.player;
      if (p.invuln > 0 || p.dead || state.mode !== "play") return;
      p.invuln = 80;
      p.hurt = 18;
      state.hp -= 1;
      p.vx = (p.x < fromX ? -1 : 1) * 4.2;
      p.vy = -4.5;
      p.hovering = false;
      p.inhaling = false;
      state.shake = 10;
      audio.hurt();
      spawnParticle(p.x + 12, p.y + 12, "#fff", 10, 4);
      if (p.ability !== "none") {
        state.projectiles.push({
          kind: "abilityStar",
          ability: p.ability,
          x: p.x,
          y: p.y - 8,
          w: 16,
          h: 16,
          vx: p.facing * 1.4,
          vy: -3.2,
          life: 420,
        });
        p.ability = "none";
        state.ability = "none";
      }
      if (state.hp <= 0) killPlayer();
    }

    function killPlayer() {
      var p = state.player;
      p.dead = true;
      p.vy = -6;
      state.lives -= 1;
      audio.hurt();
      state.mode = "dying";
      state.clearTimer = 90;
    }

    function gainAbility(name) {
      state.player.ability = name;
      state.ability = name;
      floatText(state.player.x, state.player.y - 10, ABILITIES[name].name + "!", ABILITIES[name].color);
      audio.swallow();
    }

    function inhaleCone() {
      var p = state.player;
      return {
        x: p.facing > 0 ? p.x + p.w - 8 : p.x - 84,
        y: p.y - 10,
        w: 92,
        h: 44,
      };
    }

    function tryCapture(ent) {
      var p = state.player;
      var mouth = {
        x: p.facing > 0 ? p.x + p.w - 8 : p.x - 10,
        y: p.y + 4,
        w: 18,
        h: 18,
      };
      return aabb(mouth, ent);
    }

    function updateInhale(inp) {
      var p = state.player;
      if (p.dead) return;
      if (p.mouth) {
        p.inhaling = false;
        if (inp.pressed.down) {
          var swallowed = p.mouth;
          p.mouth = null;
          p.sy = 0.82;
          p.sx = 1.18;
          if (swallowed.ability) gainAbility(swallowed.ability);
          else {
            state.score += 200;
            if (state.hp < state.maxHp) state.hp += 1;
            audio.swallow();
            floatText(p.x, p.y - 8, "+1", "#9dffb0");
          }
        } else if (inp.pressed.jump || inp.pressed.inhale) {
          spitStar();
        }
        return;
      }

      var want = inp.held.inhale && p.ability === "none" && !p.crouch;
      if (p.ability !== "none" && inp.pressed.inhale) {
        useAbility();
        return;
      }
      p.inhaling = want;
      if (!want) return;
      audio.inhale();
      var cone = inhaleCone();
      var i, e, it, pr;
      for (i = 0; i < state.enemies.length; i++) {
        e = state.enemies[i];
        if (!e.alive || e.inhaled) continue;
        if (e.spiky) continue;
        if (!aabb(cone, e)) continue;
        e.vx += (p.x - e.x) * 0.08;
        e.x += p.facing * -2.4;
        if (tryCapture(e)) {
          e.alive = false;
          e.inhaled = true;
          p.mouth = { kind: e.kind, ability: e.ability };
          p.inhaling = false;
          audio.swallow();
          spawnParticle(e.x, e.y, "#fff", 8, 3);
        }
      }
      for (i = 0; i < state.items.length; i++) {
        it = state.items[i];
        if (it.taken) continue;
        if (!aabb(cone, it) && dist(p, it) > 70) continue;
        if (aabb(cone, it)) {
          it.x += (p.x - it.x) * 0.12;
          it.y += (p.y - it.y) * 0.12;
        }
      }
      for (i = 0; i < state.projectiles.length; i++) {
        pr = state.projectiles[i];
        if (pr.kind === "abilityStar" && aabb(cone, pr)) {
          pr.x += (p.x - pr.x) * 0.14;
          pr.y += (p.y + 8 - pr.y) * 0.14;
          if (tryCapture(pr)) {
            pr.life = 0;
            gainAbility(pr.ability);
          }
        }
        if ((pr.kind === "estar" || pr.kind === "fireball" || pr.kind === "beam") && pr.hostile && aabb(cone, pr)) {
          pr.life = 0;
          p.mouth = { kind: "star", ability: null };
          p.inhaling = false;
        }
      }
    }

    function dist(a, b) {
      var dx = a.x - b.x;
      var dy = a.y - b.y;
      return Math.sqrt(dx * dx + dy * dy);
    }

    function spitStar() {
      var p = state.player;
      if (!p.mouth) return;
      state.projectiles.push({
        kind: "star",
        x: p.facing > 0 ? p.x + p.w : p.x - 16,
        y: p.y + 6,
        w: 16,
        h: 16,
        vx: p.facing * 7.2,
        vy: 0,
        life: 70,
      });
      p.mouth = null;
      p.sx = 1.2;
      p.sy = 0.85;
      audio.spit();
      state.shake = 4;
    }

    function useAbility() {
      var p = state.player;
      audio.ability();
      if (p.ability === "fire") {
        state.projectiles.push({
          kind: "fireball",
          x: p.facing > 0 ? p.x + p.w : p.x - 14,
          y: p.y + 8,
          w: 14,
          h: 12,
          vx: p.facing * 5.4,
          vy: -0.4,
          life: 70,
          hostile: false,
        });
      } else if (p.ability === "ice") {
        state.projectiles.push({
          kind: "ice",
          x: p.facing > 0 ? p.x + p.w : p.x - 46,
          y: p.y - 4,
          w: 46,
          h: 30,
          vx: p.facing * 1.2,
          vy: 0,
          life: 16,
          hostile: false,
        });
      } else if (p.ability === "spark") {
        p.sparking = true;
      } else if (p.ability === "blade") {
        p.slash = 14;
        var box = {
          x: p.facing > 0 ? p.x + p.w - 4 : p.x - 28,
          y: p.y - 4,
          w: 32,
          h: 30,
        };
        hitEnemies(box, 1, true);
      } else if (p.ability === "beam") {
        state.projectiles.push({
          kind: "beam",
          x: p.facing > 0 ? p.x + p.w : p.x - 18,
          y: p.y + 8,
          w: 18,
          h: 8,
          vx: p.facing * 6.2,
          vy: 0,
          life: 50,
          hostile: false,
          bounce: 2,
        });
      }
    }

    function hitEnemies(box, dmg, freeze) {
      var i, e;
      for (i = 0; i < state.enemies.length; i++) {
        e = state.enemies[i];
        if (!e.alive) continue;
        if (!aabb(box, e)) continue;
        if (freeze === "freeze") {
          e.frozen = 150;
          spawnParticle(e.x + 10, e.y + 10, "#b8f0ff", 8, 3);
          continue;
        }
        damageEnemy(e, dmg);
      }
      if (state.boss && state.boss.alive && aabb(box, state.boss)) {
        damageBoss(dmg);
      }
    }

    function damageEnemy(e, dmg) {
      if (e.spiky && dmg < 2 && state.player.ability === "none") {
        // still allow ability hits; spit stars pass dmg 2
      }
      e.hp -= dmg;
      e.frozen = 0;
      spawnParticle(e.x + 10, e.y + 10, "#ffe08a", 8, 3.5);
      if (e.hp <= 0) {
        e.alive = false;
        state.score += 150;
        if (Math.random() < 0.35) state.items.push(item("star", e.x, e.y));
        floatText(e.x, e.y, "150", "#fff4b0");
      }
    }

    function damageBoss(dmg) {
      var b = state.boss;
      if (!b || !b.alive || b.hurt > 0) return;
      b.hp -= dmg;
      b.hurt = 18;
      state.shake = 8;
      spawnParticle(b.x + 28, b.y + 20, "#ffd36a", 12, 4);
      if (b.hp <= 7) b.phase = 2;
      if (b.hp <= 0) {
        b.alive = false;
        state.score += 3000;
        state.door = { x: 26 * TILE, y: 10 * TILE, w: 24, h: 48 };
        floatText(b.x, b.y - 10, "Bramble falls!", "#ffe08a");
        audio.door();
      }
    }

    function updatePlayer(inp) {
      var p = state.player;
      p.anim += 1;
      p.blink = (p.blink + 1) % 180;
      if (p.invuln > 0) p.invuln -= 1;
      if (p.hurt > 0) p.hurt -= 1;
      if (p.slash > 0) p.slash -= 1;
      p.sparking = p.ability === "spark" && inp.held.inhale && !p.dead;
      p.sx += (1 - p.sx) * 0.2;
      p.sy += (1 - p.sy) * 0.2;

      if (p.dead) {
        p.vy += GRAVITY;
        p.y += p.vy;
        return;
      }

      if (inp.pressed.drop && p.ability !== "none") {
        state.projectiles.push({
          kind: "abilityStar",
          ability: p.ability,
          x: p.x,
          y: p.y - 6,
          w: 16,
          h: 16,
          vx: p.facing * 1.2,
          vy: -2.4,
          life: 400,
        });
        p.ability = "none";
        state.ability = "none";
      }

      p.crouch = p.onGround && inp.held.down && !p.inhaling && !p.mouth;
      var speed = p.onGround ? WALK : AIR;
      if (p.crouch || p.inhaling || p.mouth) speed *= 0.45;

      if (!p.crouch) {
        if (inp.held.left) {
          p.vx = -speed;
          p.facing = -1;
        } else if (inp.held.right) {
          p.vx = speed;
          p.facing = 1;
        } else {
          p.vx *= p.onGround ? 0.55 : 0.86;
          if (Math.abs(p.vx) < 0.08) p.vx = 0;
        }
      } else {
        p.vx *= 0.6;
      }

      if (p.onGround) p.coyote = COYOTE;
      else if (p.coyote > 0) p.coyote -= 1;
      if (inp.pressed.jump) p.jumpBuf = JUMP_BUF;
      else if (p.jumpBuf > 0) p.jumpBuf -= 1;

      var jumped = false;
      if (p.jumpBuf > 0 && p.coyote > 0 && !p.crouch) {
        p.vy = JUMP_V;
        p.onGround = false;
        p.coyote = 0;
        p.jumpBuf = 0;
        p.hovering = false;
        p.sy = 1.22;
        p.sx = 0.82;
        jumped = true;
        audio.jump();
      }

      if (!jumped && !p.onGround && inp.pressed.jump && !p.hovering) {
        p.hovering = true;
        p.vy = Math.min(p.vy, -2.2);
        p.puff = 12;
        audio.hover();
      } else if (p.hovering && inp.pressed.jump) {
        p.vy = -2.6;
        p.puff = 10;
        audio.hover();
      }
      if (p.hovering) {
        p.vy += HOVER_GRAV;
        if (inp.held.jump) p.vy += HOVER_LIFT * 0.35;
        if (p.vy < -2.4) p.vy = -2.4;
        if (p.vy > 1.6) p.vy = 1.6;
        p.puff = 8;
        if (inp.pressed.down) {
          p.hovering = false;
          state.projectiles.push({
            kind: "air",
            x: p.x + 6,
            y: p.y + p.h - 4,
            w: 14,
            h: 12,
            vx: 0,
            vy: 4.5,
            life: 24,
          });
        }
      }

      if (!p.hovering) p.vy += GRAVITY;
      if (p.vy > MAX_FALL) p.vy = MAX_FALL;
      if (p.puff > 0) p.puff -= 1;
      if (p.y < 6) {
        p.y = 6;
        if (p.vy < 0) p.vy = 0;
      }

      var wasGround = p.onGround;
      collideWorld(p, true);
      if (!wasGround && p.onGround) {
        p.sy = 0.78;
        p.sx = 1.2;
        p.hovering = false;
        audio.land();
        spawnParticle(p.x + 12, p.y + p.h, "#efe2c0", 5, 2.2);
      }

      rectTiles(p, function (tx, ty, t) {
        if (t === "^") hurtPlayer(tx * TILE + 16);
        return false;
      });

      if (p.fell) killPlayer();

      if (state.checkpoint && !state.checkpoint.active) {
        if (Math.abs(p.x - state.checkpoint.x) < 28 && Math.abs(p.y - state.checkpoint.y) < 40) {
          state.checkpoint.active = true;
          state.respawn = { x: p.x, y: p.y };
          floatText(p.x, p.y - 12, "Checkpoint", "#b8ffd0");
          audio.collect();
        }
      }

      if (state.door && aabb(p, state.door) && (inp.pressed.up || inp.held.up)) {
        finishLevel();
      }
    }

    function finishLevel() {
      audio.door();
      state.mode = "clear";
      state.clearTimer = 140;
      state.score += 1000;
    }

    function updateEnemies() {
      var i, e, p = state.player;
      for (i = 0; i < state.enemies.length; i++) {
        e = state.enemies[i];
        if (!e.alive) continue;
        e.t += 1;
        if (e.frozen > 0) {
          e.frozen -= 1;
          if (aabb(p, e) && p.invuln <= 0) {
            damageEnemy(e, 2);
          }
          continue;
        }
        if (e.kind === "y") {
          e.x += e.vx * e.facing;
          e.y = e.homeY + Math.sin(e.t * 0.06) * 18;
          if (e.x < 8 || e.x > state.level.width * TILE - 30) e.facing *= -1;
          if (solidAt(Math.floor((e.x + (e.facing > 0 ? e.w : 0)) / TILE), Math.floor((e.y + 10) / TILE))) {
            e.facing *= -1;
          }
        } else {
          e.vy += GRAVITY;
          if (e.vy > MAX_FALL) e.vy = MAX_FALL;
          e.vx = e.facing * (e.kind === "b" && Math.abs(p.x - e.x) < 140 ? 1.7 : 0.75);
          collideWorld(e, true);
          var frontX = e.facing > 0 ? e.x + e.w + 2 : e.x - 2;
          var footY = e.y + e.h + 2;
          if (
            solidAt(Math.floor(frontX / TILE), Math.floor((e.y + 8) / TILE)) ||
            !solidAt(Math.floor(frontX / TILE), Math.floor(footY / TILE)) &&
              tileAt(Math.floor(frontX / TILE), Math.floor(footY / TILE)) !== "="
          ) {
            e.facing *= -1;
          }
          if (e.fell) e.alive = false;
        }

        if ((e.kind === "f" || e.kind === "m") && e.shoot-- <= 0) {
          e.shoot = e.kind === "m" ? 90 : 110;
          state.projectiles.push({
            kind: e.kind === "m" ? "beam" : "fireball",
            x: e.x,
            y: e.y + 6,
            w: 12,
            h: 10,
            vx: (p.x < e.x ? -1 : 1) * 3.2,
            vy: 0,
            life: 90,
            hostile: true,
          });
        }

        if (aabb(p, e)) {
          if (p.sparking) damageEnemy(e, 1);
          else if (p.slash > 0) damageEnemy(e, 1);
          else if (!p.inhaling) hurtPlayer(e.x);
        }
      }
    }

    function updateBoss() {
      var b = state.boss;
      var p = state.player;
      if (!b || !b.alive) return;
      if (b.hurt > 0) b.hurt -= 1;
      b.timer -= 1;
      b.vy += GRAVITY;
      if (b.vy > MAX_FALL) b.vy = MAX_FALL;

      if (b.state === "idle" && b.timer <= 0) {
        b.facing = p.x < b.x ? -1 : 1;
        if (b.phase === 1) {
          b.state = "charge";
          b.vx = b.facing * 3.4;
          b.timer = 50;
        } else {
          b.state = Math.random() < 0.5 ? "jump" : "throw";
          if (b.state === "jump") {
            b.vy = -9.2;
            b.vx = b.facing * 2.4;
            b.timer = 70;
          } else {
            b.timer = 40;
            state.projectiles.push({
              kind: "estar",
              x: b.x + 20,
              y: b.y + 16,
              w: 16,
              h: 16,
              vx: b.facing * 4.2,
              vy: -1.2,
              life: 100,
              hostile: true,
            });
          }
        }
      } else if (b.state === "charge") {
        b.vx = b.facing * 3.6;
        if (b.timer <= 0) {
          b.state = "idle";
          b.vx = 0;
          b.timer = 50;
        }
      } else if (b.state === "jump" || b.state === "throw") {
        if (b.timer <= 0 && b.onGround) {
          b.state = "idle";
          b.vx *= 0.2;
          b.timer = 40;
        }
      }

      collideWorld(b, false);
      if (b.onGround && b.state === "jump") {
        state.shake = 8;
        spawnParticle(b.x + 28, b.y + b.h, "#f0c090", 10, 3);
      }
      if (aabb(p, b) && !p.sparking) hurtPlayer(b.x);
      if (p.sparking && aabb(p, b)) damageBoss(1);
    }

    function updateProjectiles() {
      var i, pr, p = state.player;
      for (i = 0; i < state.projectiles.length; i++) {
        pr = state.projectiles[i];
        if (pr.life <= 0) continue;
        pr.life -= 1;
        if (pr.kind === "abilityStar") {
          pr.vy += 0.18;
          pr.x += pr.vx;
          pr.y += pr.vy;
          if (pr.y > state.level.height * TILE - 40) {
            pr.y = state.level.height * TILE - 48;
            pr.vy *= -0.45;
            pr.vx *= 0.98;
          }
          if (aabb(p, pr) && p.ability === "none" && !p.mouth) {
            pr.life = 0;
            gainAbility(pr.ability);
          }
          continue;
        }
        if (pr.kind === "fireball") pr.vy += 0.08;
        if (pr.kind === "beam" && pr.bounce) {
          var nx = pr.x + pr.vx;
          if (solidAt(Math.floor((nx + 8) / TILE), Math.floor((pr.y + 4) / TILE))) {
            pr.vx *= -1;
            pr.bounce -= 1;
          }
        }
        pr.x += pr.vx;
        pr.y += pr.vy;

        if (pr.kind === "star" || pr.kind === "air" || (!pr.hostile && pr.kind !== "ice")) {
          hitEnemies(pr, pr.kind === "star" ? 2 : 1, false);
          rectTiles(pr, function (tx, ty, t) {
            if (t === "*") {
              state.tiles[ty][tx] = ".";
              state.items.push(item("star", tx * TILE + 8, ty * TILE + 8));
              spawnParticle(tx * TILE + 16, ty * TILE + 16, "#ffe08a", 8, 3);
              pr.life = 0;
            } else if (t === "#") {
              pr.life = 0;
            }
            return false;
          });
        }
        if (pr.kind === "ice") hitEnemies(pr, 0, "freeze");
        if (pr.hostile && aabb(p, pr) && !p.inhaling) {
          pr.life = 0;
          hurtPlayer(pr.x);
        }
      }
      state.projectiles = state.projectiles.filter(function (q) {
        return q.life > 0;
      });
    }

    function updateItems() {
      var i, it, p = state.player;
      for (i = 0; i < state.items.length; i++) {
        it = state.items[i];
        if (it.taken) continue;
        it.bob += 0.1;
        if (aabb(p, it)) {
          it.taken = true;
          audio.collect();
          if (it.kind === "star") {
            state.score += 100;
            floatText(it.x, it.y, "100", "#fff4b0");
          } else if (it.kind === "food") {
            state.hp = Math.min(state.maxHp, state.hp + 2);
          } else if (it.kind === "life") {
            state.lives += 1;
          }
        }
      }
    }

    function updateFx() {
      var i, pt;
      for (i = 0; i < state.particles.length; i++) {
        pt = state.particles[i];
        pt.x += pt.vx;
        pt.y += pt.vy;
        pt.vy += 0.12;
        pt.life -= 1;
      }
      state.particles = state.particles.filter(function (q) {
        return q.life > 0;
      });
      for (i = 0; i < state.floats.length; i++) {
        state.floats[i].y -= 0.4;
        state.floats[i].life -= 1;
      }
      state.floats = state.floats.filter(function (q) {
        return q.life > 0;
      });
      if (state.shake > 0) state.shake -= 1;
      if (state.bannerTime > 0) state.bannerTime -= 1;
    }

    function updateCamera() {
      var p = state.player;
      var tx = p.x + p.w / 2 - VIEW_W / 2;
      var ty = p.y + p.h / 2 - VIEW_H / 2;
      state.camera.x += (tx - state.camera.x) * 0.12;
      state.camera.y += (ty - state.camera.y) * 0.12;
      state.camera.x = clamp(state.camera.x, 0, Math.max(0, state.level.width * TILE - VIEW_W));
      state.camera.y = clamp(state.camera.y, 0, Math.max(0, state.level.height * TILE - VIEW_H));
    }

    function menuMove(inp) {
      if (inp.pressed.down || inp.pressed.right) {
        state.menu = (state.menu + 1) % state.menuCount;
        audio.pause();
      }
      if (inp.pressed.up || inp.pressed.left) {
        state.menu = (state.menu + state.menuCount - 1) % state.menuCount;
        audio.pause();
      }
    }

    function update(inp) {
      state.time += 1;
      state.padConnected = inp.padConnected;
      state.padName = inp.padName;
      state.inputSource = inp.source;

      if (state.mode === "title") {
        state.menuCount = 2;
        menuMove(inp);
        if (inp.pressed.confirm || inp.pressed.jump) {
          audio.unlock();
          if (state.menu === 0) newGame();
          else {
            state.mode = "help";
            state.menu = 0;
          }
        }
        return;
      }

      if (state.mode === "help") {
        if (inp.pressed.confirm || inp.pressed.jump || inp.pressed.back || inp.pressed.pause) {
          state.mode = "title";
        }
        return;
      }

      if (state.mode === "pause") {
        state.menuCount = 3;
        menuMove(inp);
        if (inp.pressed.pause || inp.pressed.back) {
          state.mode = "play";
          audio.startMusic();
        } else if (inp.pressed.confirm || inp.pressed.jump) {
          if (state.menu === 0) {
            state.mode = "play";
            audio.startMusic();
          } else if (state.menu === 1) {
            state.mode = "help";
          } else {
            state.mode = "title";
            audio.stopMusic();
          }
        }
        return;
      }

      if (state.mode === "dying") {
        updatePlayer(inp);
        updateFx();
        state.clearTimer -= 1;
        if (state.clearTimer <= 0) {
          if (state.lives < 0) {
            state.mode = "gameover";
            state.menu = 0;
            audio.stopMusic();
          } else {
            state.hp = state.maxHp;
            loadLevel(state.levelIndex, false);
            state.mode = "play";
          }
        }
        return;
      }

      if (state.mode === "clear") {
        state.clearTimer -= 1;
        updateFx();
        if (state.clearTimer <= 0 || inp.pressed.confirm || inp.pressed.jump) {
          if (state.levelIndex >= levels.length - 1) {
            state.mode = "victory";
            audio.door();
          } else {
            state.hp = Math.min(state.maxHp, state.hp + 2);
            state.respawn = null;
            loadLevel(state.levelIndex + 1, true);
            state.mode = "play";
          }
        }
        return;
      }

      if (state.mode === "gameover" || state.mode === "victory") {
        if (inp.pressed.confirm || inp.pressed.jump) {
          state.mode = "title";
          state.menu = 0;
        }
        return;
      }

      if (inp.pressed.pause) {
        state.mode = "pause";
        state.menu = 0;
        audio.pause();
        audio.stopMusic();
        return;
      }

      updateInhale(inp);
      updatePlayer(inp);
      updateEnemies();
      updateBoss();
      updateProjectiles();
      updateItems();
      updateFx();
      updateCamera();
    }

    function drawBackground() {
      var level = state.level || {
        sky: ["#7ec8ff", "#c9f0ff", "#ffe7b0"],
        hill: "#7dce6a",
      };
      var g = ctx.createLinearGradient(0, 0, 0, VIEW_H);
      g.addColorStop(0, level.sky[0]);
      g.addColorStop(0.55, level.sky[1]);
      g.addColorStop(1, level.sky[2]);
      ctx.fillStyle = g;
      ctx.fillRect(0, 0, VIEW_W, VIEW_H);

      var cam = (state.camera && state.camera.x) || 0;
      var i, x, y;
      ctx.fillStyle = "rgba(255,255,255,0.55)";
      for (i = 0; i < 8; i++) {
        x = ((i * 180 - cam * 0.2) % (VIEW_W + 160)) - 40;
        y = 40 + (i % 3) * 28;
        cloud(x, y, 28 + (i % 3) * 8);
      }

      ctx.fillStyle = level.hill;
      ctx.beginPath();
      ctx.moveTo(0, VIEW_H);
      for (x = 0; x <= VIEW_W; x += 20) {
        y = 340 + Math.sin((x + cam * 0.35) * 0.01) * 28 + Math.sin((x + cam * 0.2) * 0.02) * 16;
        ctx.lineTo(x, y);
      }
      ctx.lineTo(VIEW_W, VIEW_H);
      ctx.fill();
    }

    function cloud(x, y, s) {
      ctx.beginPath();
      ctx.arc(x, y, s * 0.55, 0, Math.PI * 2);
      ctx.arc(x + s * 0.5, y - 6, s * 0.45, 0, Math.PI * 2);
      ctx.arc(x + s, y, s * 0.5, 0, Math.PI * 2);
      ctx.fill();
    }

    function drawTiles() {
      var cam = state.camera;
      var x0 = Math.floor(cam.x / TILE) - 1;
      var y0 = Math.floor(cam.y / TILE) - 1;
      var x1 = x0 + Math.ceil(VIEW_W / TILE) + 2;
      var y1 = y0 + Math.ceil(VIEW_H / TILE) + 2;
      var tx, ty, t, px, py, level = state.level;
      for (ty = y0; ty <= y1; ty++) {
        for (tx = x0; tx <= x1; tx++) {
          t = tileAt(tx, ty);
          if (t === ".") {
            if (ty >= 12 && ty <= 15) {
              px = tx * TILE - cam.x;
              py = ty * TILE - cam.y;
              ctx.fillStyle = "rgba(40, 28, 22, 0.28)";
              ctx.fillRect(px, py, TILE, TILE);
            }
            continue;
          }
          px = tx * TILE - cam.x;
          py = ty * TILE - cam.y;
          if (t === "#") {
            var exposed = tileAt(tx, ty - 1) === "." || tileAt(tx, ty - 1) === "=";
            ctx.fillStyle = exposed ? level.ground : shade(level.ground, ty >= 15 ? -28 : -12);
            ctx.fillRect(px, py, TILE, TILE);
            if (exposed) {
              ctx.fillStyle = level.grass;
              ctx.fillRect(px, py, TILE, 8);
            }
            ctx.fillStyle = "rgba(0,0,0,0.08)";
            ctx.fillRect(px, py + TILE - 4, TILE, 4);
          } else if (t === "=") {
            ctx.fillStyle = level.grass;
            ctx.fillRect(px, py, TILE, 10);
            ctx.fillStyle = level.ground;
            ctx.fillRect(px + 2, py + 8, TILE - 4, 6);
          } else if (t === "^") {
            ctx.fillStyle = "#d9dde8";
            ctx.beginPath();
            ctx.moveTo(px + 2, py + TILE);
            ctx.lineTo(px + 10, py + 8);
            ctx.lineTo(px + 16, py + TILE);
            ctx.lineTo(px + 22, py + 6);
            ctx.lineTo(px + 30, py + TILE);
            ctx.fill();
          } else if (t === "*") {
            ctx.fillStyle = "#f0c14a";
            roundRect(px + 2, py + 2, TILE - 4, TILE - 4, 6);
            ctx.fill();
            ctx.fillStyle = "#fff4b0";
            star(px + 16, py + 16, 8, 4);
          }
        }
      }
    }

    function roundRect(x, y, w, h, r) {
      ctx.beginPath();
      ctx.moveTo(x + r, y);
      ctx.arcTo(x + w, y, x + w, y + h, r);
      ctx.arcTo(x + w, y + h, x, y + h, r);
      ctx.arcTo(x, y + h, x, y, r);
      ctx.arcTo(x, y, x + w, y, r);
      ctx.closePath();
    }

    function star(x, y, r, r2) {
      ctx.beginPath();
      var i, a, rad;
      for (i = 0; i < 10; i++) {
        a = -Math.PI / 2 + (i * Math.PI) / 5;
        rad = i % 2 === 0 ? r : r2;
        if (i === 0) ctx.moveTo(x + Math.cos(a) * rad, y + Math.sin(a) * rad);
        else ctx.lineTo(x + Math.cos(a) * rad, y + Math.sin(a) * rad);
      }
      ctx.closePath();
      ctx.fill();
    }

    function drawPlayer() {
      var p = state.player;
      var cam = state.camera;
      if (p.invuln > 0 && Math.floor(p.invuln / 3) % 2 === 0) return;
      var x = p.x - cam.x + p.w / 2;
      var y = p.y - cam.y + p.h;
      var ab = ABILITIES[p.ability] || ABILITIES.none;
      ctx.save();
      ctx.translate(x, y);
      ctx.scale(p.facing * p.sx, p.sy);
      if (p.hovering || p.puff > 0) ctx.scale(1.12, 1.12);

      ctx.fillStyle = "#e23b4a";
      ctx.beginPath();
      ctx.ellipse(-8, -3, 8, 5, -0.3, 0, Math.PI * 2);
      ctx.ellipse(8, -3, 8, 5, 0.3, 0, Math.PI * 2);
      ctx.fill();

      ctx.fillStyle = ab.color;
      ctx.beginPath();
      ctx.ellipse(0, -16, 15, 14, 0, 0, Math.PI * 2);
      ctx.fill();
      ctx.fillStyle = "rgba(255,255,255,0.28)";
      ctx.beginPath();
      ctx.ellipse(-4, -22, 6, 4, -0.4, 0, Math.PI * 2);
      ctx.fill();

      if (p.inhaling) {
        ctx.fillStyle = "#5a2040";
        ctx.beginPath();
        ctx.ellipse(12, -14, 7, 8, 0, 0, Math.PI * 2);
        ctx.fill();
        ctx.strokeStyle = "rgba(255,255,255,0.45)";
        ctx.lineWidth = 2;
        ctx.beginPath();
        ctx.arc(22, -14, 10 + (state.time % 8), -0.8, 0.8);
        ctx.stroke();
      } else if (p.mouth) {
        ctx.fillStyle = ab.color;
        ctx.beginPath();
        ctx.ellipse(0, -16, 18, 17, 0, 0, Math.PI * 2);
        ctx.fill();
        ctx.fillStyle = "#f2c14e";
        ctx.beginPath();
        ctx.ellipse(11, -14, 6, 5, 0, 0, Math.PI * 2);
        ctx.fill();
        ctx.fillStyle = "#243056";
        ctx.beginPath();
        ctx.arc(10, -15, 1.1, 0, Math.PI * 2);
        ctx.arc(13.2, -15, 1.1, 0, Math.PI * 2);
        ctx.fill();
      }

      ctx.fillStyle = "#243056";
      var blink = p.blink > 170;
      ctx.beginPath();
      ctx.ellipse(-5, -18, 2.4, blink ? 0.6 : 4.2, 0, 0, Math.PI * 2);
      ctx.ellipse(5, -18, 2.4, blink ? 0.6 : 4.2, 0, 0, Math.PI * 2);
      ctx.fill();
      if (!blink) {
        ctx.fillStyle = "#fff";
        ctx.beginPath();
        ctx.arc(-4.2, -19.4, 1.1, 0, Math.PI * 2);
        ctx.arc(5.8, -19.4, 1.1, 0, Math.PI * 2);
        ctx.fill();
      }
      ctx.fillStyle = "rgba(255,90,130,0.55)";
      ctx.beginPath();
      ctx.ellipse(-9, -13, 3, 1.8, 0, 0, Math.PI * 2);
      ctx.ellipse(9, -13, 3, 1.8, 0, 0, Math.PI * 2);
      ctx.fill();

      drawHat(ab.hat);
      if (p.slash > 0) {
        ctx.strokeStyle = "#eaffd8";
        ctx.lineWidth = 3;
        ctx.beginPath();
        ctx.arc(10, -16, 18, -0.8, 0.8);
        ctx.stroke();
      }
      if (p.sparking) {
        ctx.strokeStyle = "#fff3a0";
        ctx.lineWidth = 2;
        ctx.beginPath();
        ctx.arc(0, -16, 22 + (state.time % 4), 0, Math.PI * 2);
        ctx.stroke();
      }
      ctx.restore();
    }

    function drawHat(hat) {
      if (!hat) return;
      if (hat === "fire") {
        ctx.fillStyle = "#ffef8a";
        ctx.beginPath();
        ctx.moveTo(-6, -28);
        ctx.quadraticCurveTo(0, -44, 7, -28);
        ctx.fill();
        ctx.fillStyle = "#ff7a30";
        ctx.beginPath();
        ctx.moveTo(-3, -28);
        ctx.quadraticCurveTo(1, -38, 4, -28);
        ctx.fill();
      } else if (hat === "ice") {
        ctx.fillStyle = "#d9f7ff";
        ctx.beginPath();
        ctx.moveTo(0, -42);
        ctx.lineTo(7, -28);
        ctx.lineTo(-7, -28);
        ctx.fill();
      } else if (hat === "spark") {
        ctx.strokeStyle = "#ffe066";
        ctx.lineWidth = 2;
        ctx.beginPath();
        ctx.moveTo(0, -28);
        ctx.lineTo(0, -40);
        ctx.stroke();
        ctx.fillStyle = "#fff4a8";
        ctx.beginPath();
        ctx.arc(0, -42, 3, 0, Math.PI * 2);
        ctx.fill();
      } else if (hat === "blade") {
        ctx.fillStyle = "#3f9b4a";
        ctx.fillRect(-10, -32, 20, 6);
        ctx.fillStyle = "#dfe7ef";
        ctx.fillRect(10, -30, 12, 3);
      } else if (hat === "beam") {
        ctx.fillStyle = "#ffb347";
        ctx.beginPath();
        ctx.ellipse(0, -28, 12, 4, 0, 0, Math.PI * 2);
        ctx.fill();
      }
    }

    function drawEnemies() {
      var i, e, cam = state.camera;
      for (i = 0; i < state.enemies.length; i++) {
        e = state.enemies[i];
        if (!e.alive) continue;
        var x = e.x - cam.x + e.w / 2;
        var y = e.y - cam.y + e.h;
        ctx.save();
        ctx.translate(x, y);
        ctx.scale(e.facing, 1);
        if (e.frozen > 0) ctx.globalAlpha = 0.85;
        var body = "#f2c14e";
        if (e.kind === "f") body = "#ff7a59";
        if (e.kind === "i") body = "#8fe3ff";
        if (e.kind === "s") body = "#ffe066";
        if (e.kind === "b") body = "#8ee08a";
        if (e.kind === "m") body = "#ffb347";
        if (e.kind === "y") body = "#d7b0ff";
        if (e.kind === "k") body = "#8a90a8";
        ctx.fillStyle = body;
        ctx.beginPath();
        ctx.ellipse(0, -12, 12, 11, 0, 0, Math.PI * 2);
        ctx.fill();
        if (e.kind === "y") {
          ctx.fillStyle = "rgba(255,255,255,0.7)";
          ctx.beginPath();
          ctx.ellipse(-12, -16, 8, 4, -0.5, 0, Math.PI * 2);
          ctx.ellipse(12, -16, 8, 4, 0.5, 0, Math.PI * 2);
          ctx.fill();
        }
        if (e.kind === "k") {
          ctx.fillStyle = "#d9dde8";
          ctx.beginPath();
          ctx.moveTo(-8, -20);
          ctx.lineTo(-4, -30);
          ctx.lineTo(0, -20);
          ctx.lineTo(4, -30);
          ctx.lineTo(8, -20);
          ctx.fill();
        }
        ctx.fillStyle = "#243056";
        ctx.beginPath();
        ctx.ellipse(-4, -13, 2, 3, 0, 0, Math.PI * 2);
        ctx.ellipse(4, -13, 2, 3, 0, 0, Math.PI * 2);
        ctx.fill();
        if (e.frozen > 0) {
          ctx.strokeStyle = "#d9f7ff";
          ctx.strokeRect(-13, -24, 26, 24);
        }
        ctx.restore();
      }
    }

    function drawBoss() {
      var b = state.boss;
      if (!b || !b.alive) return;
      var cam = state.camera;
      var x = b.x - cam.x + b.w / 2;
      var y = b.y - cam.y + b.h;
      ctx.save();
      ctx.translate(x, y);
      ctx.scale(b.facing, 1);
      if (b.hurt > 0 && Math.floor(b.hurt / 2) % 2 === 0) ctx.globalAlpha = 0.6;
      ctx.fillStyle = "#6b3a78";
      ctx.beginPath();
      ctx.ellipse(-16, -6, 14, 8, -0.2, 0, Math.PI * 2);
      ctx.ellipse(16, -6, 14, 8, 0.2, 0, Math.PI * 2);
      ctx.fill();
      ctx.fillStyle = "#8d4d9a";
      ctx.beginPath();
      ctx.ellipse(0, -28, 30, 26, 0, 0, Math.PI * 2);
      ctx.fill();
      ctx.fillStyle = "#f0c14a";
      ctx.beginPath();
      ctx.moveTo(-16, -48);
      ctx.lineTo(-8, -62);
      ctx.lineTo(0, -50);
      ctx.lineTo(8, -64);
      ctx.lineTo(16, -48);
      ctx.fill();
      ctx.fillStyle = "#243056";
      ctx.beginPath();
      ctx.ellipse(-8, -30, 3.2, 5, 0, 0, Math.PI * 2);
      ctx.ellipse(8, -30, 3.2, 5, 0, 0, Math.PI * 2);
      ctx.fill();
      ctx.fillStyle = "#fff";
      ctx.font = "bold 12px Trebuchet MS, sans-serif";
      ctx.restore();

      ctx.fillStyle = "rgba(0,0,0,0.35)";
      ctx.fillRect(VIEW_W / 2 - 120, 48, 240, 12);
      ctx.fillStyle = "#ff7aa2";
      ctx.fillRect(VIEW_W / 2 - 120, 48, 240 * (b.hp / b.maxHp), 12);
      ctx.fillStyle = "#fff";
      ctx.font = "12px Trebuchet MS, sans-serif";
      ctx.fillText("Lord Bramble", VIEW_W / 2 - 36, 44);
    }

    function drawItems() {
      var i, it, cam = state.camera;
      for (i = 0; i < state.items.length; i++) {
        it = state.items[i];
        if (it.taken) continue;
        var x = it.x - cam.x + 8;
        var y = it.y - cam.y + 8 + Math.sin(it.bob) * 3;
        ctx.fillStyle = it.kind === "food" ? "#ff8a6a" : it.kind === "life" ? "#ff8fb8" : "#ffe08a";
        if (it.kind === "star") star(x, y, 8, 4);
        else {
          ctx.beginPath();
          ctx.arc(x, y, 7, 0, Math.PI * 2);
          ctx.fill();
        }
      }
    }

    function drawProjectiles() {
      var i, pr, cam = state.camera;
      for (i = 0; i < state.projectiles.length; i++) {
        pr = state.projectiles[i];
        var x = pr.x - cam.x + pr.w / 2;
        var y = pr.y - cam.y + pr.h / 2;
        if (pr.kind === "star" || pr.kind === "estar" || pr.kind === "abilityStar") {
          ctx.fillStyle = pr.kind === "abilityStar" ? ABILITIES[pr.ability].color : "#fff4b0";
          star(x, y, 9, 4);
        } else if (pr.kind === "fireball") {
          ctx.fillStyle = "#ff7a30";
          ctx.beginPath();
          ctx.arc(x, y, 7, 0, Math.PI * 2);
          ctx.fill();
        } else if (pr.kind === "beam") {
          ctx.fillStyle = "#ffd27a";
          ctx.fillRect(pr.x - cam.x, pr.y - cam.y, pr.w, pr.h);
        } else if (pr.kind === "ice") {
          ctx.fillStyle = "rgba(180,240,255,0.45)";
          ctx.fillRect(pr.x - cam.x, pr.y - cam.y, pr.w, pr.h);
        } else if (pr.kind === "air") {
          ctx.strokeStyle = "rgba(255,255,255,0.8)";
          ctx.beginPath();
          ctx.arc(x, y, 8, 0, Math.PI * 2);
          ctx.stroke();
        }
      }
    }

    function drawDoor() {
      if (!state.door) return;
      var d = state.door;
      var cam = state.camera;
      ctx.fillStyle = "#6b3e22";
      roundRect(d.x - cam.x, d.y - cam.y, d.w, d.h, 8);
      ctx.fill();
      ctx.fillStyle = "#f0c14a";
      ctx.beginPath();
      ctx.arc(d.x - cam.x + 18, d.y - cam.y + 26, 2.4, 0, Math.PI * 2);
      ctx.fill();
      if (state.checkpoint) {
        ctx.fillStyle = state.checkpoint.active ? "#9dffb0" : "#dfe7ef";
        ctx.fillRect(state.checkpoint.x - cam.x + 14, state.checkpoint.y - cam.y - 18, 4, 28);
        ctx.beginPath();
        ctx.moveTo(state.checkpoint.x - cam.x + 18, state.checkpoint.y - cam.y - 18);
        ctx.lineTo(state.checkpoint.x - cam.x + 32, state.checkpoint.y - cam.y - 12);
        ctx.lineTo(state.checkpoint.x - cam.x + 18, state.checkpoint.y - cam.y - 6);
        ctx.fill();
      }
    }

    function drawFx() {
      var i, cam = state.camera;
      for (i = 0; i < state.particles.length; i++) {
        var pt = state.particles[i];
        ctx.globalAlpha = Math.max(0, pt.life / 24);
        ctx.fillStyle = pt.color;
        ctx.fillRect(pt.x - cam.x, pt.y - cam.y, pt.size, pt.size);
      }
      ctx.globalAlpha = 1;
      ctx.font = "bold 12px Trebuchet MS, sans-serif";
      for (i = 0; i < state.floats.length; i++) {
        var f = state.floats[i];
        ctx.fillStyle = f.color;
        ctx.fillText(f.text, f.x - cam.x, f.y - cam.y);
      }
    }

    function shade(hex, amt) {
      var n = hex.replace("#", "");
      var r = clamp(parseInt(n.slice(0, 2), 16) + amt, 0, 255);
      var g = clamp(parseInt(n.slice(2, 4), 16) + amt, 0, 255);
      var b = clamp(parseInt(n.slice(4, 6), 16) + amt, 0, 255);
      return "rgb(" + r + "," + g + "," + b + ")";
    }

    function drawHud() {
      ctx.fillStyle = "rgba(16,12,28,0.72)";
      ctx.fillRect(0, 0, VIEW_W, 38);
      ctx.fillStyle = "#fff";
      ctx.font = "bold 15px Trebuchet MS, sans-serif";
      ctx.fillText(state.level ? state.level.name : "Puffbound", 14, 24);
      var i;
      for (i = 0; i < state.maxHp; i++) {
        ctx.fillStyle = i < state.hp ? "#ff6b8a" : "rgba(255,255,255,0.25)";
        ctx.beginPath();
        ctx.arc(150 + i * 16, 18, 6, 0, Math.PI * 2);
        ctx.fill();
      }
      ctx.fillStyle = "#fff";
      ctx.fillText("Lives " + Math.max(0, state.lives), 270, 23);
      ctx.fillText("Score " + state.score, 350, 23);
      var ab = ABILITIES[state.player ? state.player.ability : "none"];
      ctx.fillStyle = ab.color;
      ctx.fillText(ab.name, 470, 23);
      ctx.fillStyle = state.padConnected ? "#9dffb0" : "#ffe08a";
      ctx.font = "12px Trebuchet MS, sans-serif";
      ctx.fillText(
        state.padConnected ? "Xbox pad ready" : "Press any Xbox button  ·  keyboard also works",
        620,
        23
      );
      if (state.bannerTime > 0 && state.level) {
        ctx.fillStyle = "rgba(20,16,32,0.45)";
        ctx.fillRect(VIEW_W / 2 - 140, 70, 280, 36);
        ctx.fillStyle = "#fff";
        ctx.font = "bold 20px Trebuchet MS, sans-serif";
        ctx.textAlign = "center";
        ctx.fillText(state.banner, VIEW_W / 2, 95);
        ctx.textAlign = "left";
      }
    }

    function drawTitle() {
      drawBackground();
      ctx.fillStyle = "rgba(20,12,28,0.28)";
      ctx.fillRect(0, 0, VIEW_W, VIEW_H);
      ctx.textAlign = "center";
      ctx.fillStyle = "#fff";
      ctx.font = "bold 64px Trebuchet MS, sans-serif";
      ctx.fillText("Puffbound", VIEW_W / 2, 150);
      ctx.font = "18px Trebuchet MS, sans-serif";
      ctx.fillStyle = "#ffe7f1";
      ctx.fillText("A pink puff, a deep breath, and a sky full of trouble.", VIEW_W / 2, 186);

      // mascot
      ctx.save();
      ctx.translate(VIEW_W / 2, 280);
      ctx.fillStyle = "#e23b4a";
      ctx.beginPath();
      ctx.ellipse(-16, 28, 16, 9, -0.3, 0, Math.PI * 2);
      ctx.ellipse(16, 28, 16, 9, 0.3, 0, Math.PI * 2);
      ctx.fill();
      ctx.fillStyle = "#ff8fb8";
      ctx.beginPath();
      ctx.ellipse(0, 0, 34, 32, 0, 0, Math.PI * 2);
      ctx.fill();
      ctx.fillStyle = "#243056";
      ctx.beginPath();
      ctx.ellipse(-10, -4, 5, 8, 0, 0, Math.PI * 2);
      ctx.ellipse(10, -4, 5, 8, 0, 0, Math.PI * 2);
      ctx.fill();
      ctx.fillStyle = "#fff";
      ctx.beginPath();
      ctx.arc(-8, -7, 2, 0, Math.PI * 2);
      ctx.arc(12, -7, 2, 0, Math.PI * 2);
      ctx.fill();
      ctx.restore();

      var items = ["Start Adventure", "How to Play"];
      var i;
      for (i = 0; i < items.length; i++) {
        ctx.font = state.menu === i ? "bold 24px Trebuchet MS, sans-serif" : "20px Trebuchet MS, sans-serif";
        ctx.fillStyle = state.menu === i ? "#ffe08a" : "#fff";
        ctx.fillText((state.menu === i ? "> " : "") + items[i], VIEW_W / 2, 370 + i * 36);
      }
      ctx.font = "14px Trebuchet MS, sans-serif";
      ctx.fillStyle = state.padConnected ? "#9dffb0" : "#fff";
      ctx.fillText(
        state.padConnected
          ? "Xbox controller connected  ·  A to start"
          : "Plug in an Xbox controller and press A  ·  Enter also starts",
        VIEW_W / 2,
        470
      );
      ctx.fillText("A jump / hover    X or B inhale    Y drop ability    Menu pause", VIEW_W / 2, 496);
      ctx.textAlign = "left";
    }

    function drawHelp() {
      ctx.fillStyle = "#1a1430";
      ctx.fillRect(0, 0, VIEW_W, VIEW_H);
      ctx.fillStyle = "#fff";
      ctx.font = "bold 32px Trebuchet MS, sans-serif";
      ctx.fillText("How to Play", 60, 70);
      ctx.font = "18px Trebuchet MS, sans-serif";
      var lines = [
        "Move: Left stick or D-pad          Keyboard: arrows or WASD",
        "Jump: A     Press A again in the air to hover. Press A to flap. Down drops the puff.",
        "Inhale: hold X or B, then A to spit a star, or Down to swallow",
        "Swallow a glowing foe to copy Fire, Ice, Spark, Blade, or Beam",
        "Use a copied power with X or B. Press Y to toss it away.",
        "Down in the air while hovering puffs out a small air shot.",
        "Walk into a door and press Up to leave the stage.",
        "Spiky grey foes cannot be inhaled. Freeze them or use a power.",
        "Menu / Start pauses. Keyboard: Esc, Z jump, X inhale, C drop.",
        "",
        "Press A or Enter to go back.",
      ];
      var i;
      for (i = 0; i < lines.length; i++) ctx.fillText(lines[i], 60, 120 + i * 30);
    }

    function drawOverlay(title, subtitle) {
      ctx.fillStyle = "rgba(16,10,24,0.55)";
      ctx.fillRect(0, 0, VIEW_W, VIEW_H);
      ctx.textAlign = "center";
      ctx.fillStyle = "#fff";
      ctx.font = "bold 42px Trebuchet MS, sans-serif";
      ctx.fillText(title, VIEW_W / 2, 240);
      ctx.font = "18px Trebuchet MS, sans-serif";
      ctx.fillText(subtitle, VIEW_W / 2, 280);
      ctx.textAlign = "left";
    }

    function drawPause() {
      drawOverlay("Paused", "");
      var items = ["Resume", "How to Play", "Quit to Title"];
      var i;
      ctx.textAlign = "center";
      for (i = 0; i < items.length; i++) {
        ctx.font = state.menu === i ? "bold 24px Trebuchet MS, sans-serif" : "20px Trebuchet MS, sans-serif";
        ctx.fillStyle = state.menu === i ? "#ffe08a" : "#fff";
        ctx.fillText(items[i], VIEW_W / 2, 320 + i * 36);
      }
      ctx.textAlign = "left";
    }

    function render() {
      ctx.save();
      if (state.shake) {
        ctx.translate((Math.random() - 0.5) * state.shake, (Math.random() - 0.5) * state.shake);
      }
      if (state.mode === "title") {
        drawTitle();
        ctx.restore();
        return;
      }
      if (state.mode === "help" && !state.level) {
        drawHelp();
        ctx.restore();
        return;
      }
      if (!state.level) {
        drawTitle();
        ctx.restore();
        return;
      }
      drawBackground();
      drawTiles();
      drawDoor();
      drawItems();
      drawEnemies();
      drawBoss();
      drawProjectiles();
      drawPlayer();
      drawFx();
      drawHud();
      if (state.mode === "help") drawHelp();
      if (state.mode === "pause") drawPause();
      if (state.mode === "clear") drawOverlay("Stage Clear!", "Score " + state.score);
      if (state.mode === "gameover") drawOverlay("Game Over", "Press A or Enter to return");
      if (state.mode === "victory") {
        drawOverlay("Dream Skies Restored", "Lord Bramble is napping. Score " + state.score);
      }
      ctx.restore();
    }

    function bootState() {
      state = {
        mode: "title",
        menu: 0,
        menuCount: 2,
        levelIndex: 0,
        lives: 3,
        score: 0,
        hp: 6,
        maxHp: 6,
        ability: "none",
        padConnected: false,
        padName: "",
        camera: { x: 0, y: 0 },
        shake: 0,
        time: 0,
      };
    }

    function tick() {
      var inp = input.frame();
      update(inp);
      render();
    }

    function loop(ts) {
      if (!running) return;
      if (!lastTs) lastTs = ts;
      var dt = ts - lastTs;
      lastTs = ts;
      if (dt > 100) dt = 100;
      acc += dt;
      while (acc >= 1000 / 60) {
        tick();
        acc -= 1000 / 60;
        frameId += 1;
      }
      root.requestAnimationFrame(loop);
    }

    function start() {
      bindKeys();
      bootState();
      running = true;
      lastTs = 0;
      acc = 0;
      root.requestAnimationFrame(loop);
    }

    function stepFrames(n) {
      var i;
      for (i = 0; i < n; i++) tick();
    }

    bootState();

    var api = {
      start: start,
      tick: tick,
      stepFrames: stepFrames,
      input: input,
      getState: function () {
        return state;
      },
      newGame: newGame,
      loadLevel: loadLevel,
      render: render,
    };
    root.Puffbound = api;
    return api;
  }

  root.PuffboundGame = { createGame: createGame, VIEW_W: VIEW_W, VIEW_H: VIEW_H, TILE: TILE };
})(typeof window !== "undefined" ? window : globalThis);
