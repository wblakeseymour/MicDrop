import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import vm from "node:vm";

const root = join(dirname(fileURLToPath(import.meta.url)), "..");
const context = { console, window: {}, globalThis: {} };
context.window = context;
context.globalThis = context;
vm.runInNewContext(readFileSync(join(root, "js/levels.js"), "utf8"), context);
const levels = context.PuffboundLevels.LEVELS;

assert.equal(levels.length, 4);

for (const level of levels) {
  const width = level.rows[0].length;
  assert.ok(width >= 32, level.id + " too narrow");
  for (const row of level.rows) {
    assert.equal(row.length, width, level.id + " ragged row");
  }
  const joined = level.rows.join("");
  assert.equal((joined.match(/P/g) || []).length, 1, level.id + " needs one player");
  if (level.id !== "throneroom") {
    assert.equal((joined.match(/D/g) || []).length, 1, level.id + " needs one door");
  } else {
    assert.equal((joined.match(/B/g) || []).length, 1, "boss stage needs Bramble");
  }

  const ground = level.rows[level.rows.length - 1];
  assert.ok(ground.includes("#"), level.id + " needs a floor");

  if (level.id !== "throneroom") {
    const floor = level.rows[12];
    let gap = 0;
    for (let x = 0; x < width; x++) {
      if (floor[x] !== "#") {
        gap += 1;
        assert.ok(gap <= 2, level.id + " gap wider than 2 at x=" + x);
      } else {
        gap = 0;
      }
    }
    assert.equal(level.rows[16], "#".repeat(width), level.id + " needs a solid safety floor");
  }
}

console.log("levels.test.mjs: all assertions passed");
