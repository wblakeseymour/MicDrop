(function (root) {
  "use strict";

  // Legend:
  // . empty   # solid   = one-way platform   ^ spikes   * star block
  // P player  D door    C checkpoint         o star     h food     1 extra life
  // w walker  f fire    i ice    s spark    b blade    m beam    y flyer    k spiky
  // B boss

  function padRow(row, width) {
    if (row.length >= width) return row.slice(0, width);
    return row + new Array(width - row.length + 1).join(".");
  }

  function makeLevel(def) {
    var width = 0;
    var r;
    for (r = 0; r < def.rows.length; r++) {
      if (def.rows[r].length > width) width = def.rows[r].length;
    }
    var rows = def.rows.map(function (row) {
      return padRow(row, width);
    });
    return {
      id: def.id,
      name: def.name,
      sky: def.sky,
      hill: def.hill,
      ground: def.ground,
      grass: def.grass,
      accent: def.accent,
      width: width,
      height: rows.length,
      rows: rows,
    };
  }

  function blank(width) {
    return new Array(width + 1).join(".");
  }

  function paint(row, x, text) {
    return row.slice(0, x) + text + row.slice(x + text.length);
  }

  function groundBand(width, gaps) {
    var row = new Array(width + 1).join("#");
    var i, g;
    for (i = 0; i < gaps.length; i++) {
      g = gaps[i];
      row = row.slice(0, g[0]) + new Array(g[1] + 1).join(".") + row.slice(g[0] + g[1]);
    }
    return row;
  }

  function buildAdventure(spec) {
    var width = spec.width;
    var rows = [];
    var y;
    for (y = 0; y < 17; y++) rows.push(blank(width));

    var i, p, gap;
    for (i = 0; i < spec.platforms.length; i++) {
      p = spec.platforms[i];
      rows[p.y] = paint(rows[p.y], p.x, new Array(p.w + 1).join("="));
    }
    for (i = 0; i < spec.stars.length; i++) {
      p = spec.stars[i];
      rows[p.y] = paint(rows[p.y], p.x, "o");
    }
    for (i = 0; i < spec.actors.length; i++) {
      p = spec.actors[i];
      rows[p.y] = paint(rows[p.y], p.x, p.ch);
    }
    rows[11] = paint(rows[11], 2, "P");
    rows[11] = paint(rows[11], spec.checkpoint, "C");
    rows[11] = paint(rows[11], width - 4, "D");
    if (spec.food) rows[11] = paint(rows[11], spec.food, "h");
    if (spec.life) rows[6] = paint(rows[6], spec.life, "1");

    var floor = groundBand(width, spec.gaps);
    rows[12] = floor;
    rows[13] = floor;
    rows[14] = floor;
    rows[15] = floor;
    rows[16] = new Array(width + 1).join("#");

    // Bridge every pit at ground height so walking the critical path stays fair.
    for (i = 0; i < spec.gaps.length; i++) {
      gap = spec.gaps[i];
      rows[12] = paint(rows[12], gap[0], new Array(gap[1] + 1).join("="));
    }
    return rows;
  }

  var LEVELS = [
    makeLevel({
      id: "sunmeadow",
      name: "Sunmeadow",
      sky: ["#7ec8ff", "#c9f0ff", "#ffe7b0"],
      hill: "#7dce6a",
      ground: "#c9843a",
      grass: "#4caf50",
      accent: "#ff8fb8",
      rows: buildAdventure({
        width: 80,
        gaps: [
          [14, 2],
          [28, 2],
          [44, 2],
          [60, 2],
        ],
        platforms: [
          { x: 8, y: 9, w: 4 },
          { x: 18, y: 8, w: 4 },
          { x: 24, y: 6, w: 3 },
          { x: 34, y: 9, w: 4 },
          { x: 40, y: 7, w: 3 },
          { x: 50, y: 8, w: 4 },
          { x: 56, y: 6, w: 3 },
          { x: 66, y: 9, w: 4 },
          { x: 72, y: 7, w: 3 },
        ],
        stars: [
          { x: 9, y: 8 },
          { x: 19, y: 7 },
          { x: 35, y: 8 },
          { x: 51, y: 7 },
          { x: 67, y: 8 },
          { x: 22, y: 10 },
          { x: 48, y: 10 },
          { x: 70, y: 10 },
        ],
        actors: [
          { x: 18, y: 11, ch: "w" },
          { x: 26, y: 11, ch: "w" },
          { x: 33, y: 11, ch: "f" },
          { x: 41, y: 8, ch: "y" },
          { x: 52, y: 11, ch: "w" },
          { x: 64, y: 11, ch: "f" },
          { x: 73, y: 6, ch: "y" },
        ],
        checkpoint: 46,
        food: 58,
        life: 25,
      }),
    }),
    makeLevel({
      id: "frostcave",
      name: "Frostcave",
      sky: ["#1b2a4a", "#2f4d78", "#8fb7d9"],
      hill: "#4d6d8c",
      ground: "#5b6d86",
      grass: "#9ad7ef",
      accent: "#9be7ff",
      rows: buildAdventure({
        width: 88,
        gaps: [
          [12, 2],
          [24, 2],
          [38, 2],
          [52, 2],
          [68, 2],
        ],
        platforms: [
          { x: 7, y: 9, w: 4 },
          { x: 16, y: 7, w: 4 },
          { x: 22, y: 5, w: 3 },
          { x: 30, y: 8, w: 4 },
          { x: 36, y: 6, w: 3 },
          { x: 46, y: 9, w: 4 },
          { x: 56, y: 7, w: 4 },
          { x: 62, y: 5, w: 3 },
          { x: 74, y: 8, w: 4 },
          { x: 80, y: 6, w: 3 },
        ],
        stars: [
          { x: 8, y: 8 },
          { x: 17, y: 6 },
          { x: 31, y: 7 },
          { x: 47, y: 8 },
          { x: 57, y: 6 },
          { x: 75, y: 7 },
          { x: 28, y: 10 },
          { x: 60, y: 10 },
        ],
        actors: [
          { x: 9, y: 11, ch: "i" },
          { x: 18, y: 6, ch: "y" },
          { x: 32, y: 11, ch: "s" },
          { x: 42, y: 11, ch: "i" },
          { x: 50, y: 11, ch: "b" },
          { x: 58, y: 6, ch: "y" },
          { x: 70, y: 11, ch: "m" },
          { x: 78, y: 11, ch: "s" },
        ],
        checkpoint: 48,
        food: 64,
        life: 23,
      }),
    }),
    makeLevel({
      id: "starkeep",
      name: "Star Keep",
      sky: ["#2a1848", "#5a2d78", "#f0a35e"],
      hill: "#6b3d78",
      ground: "#6a4a3a",
      grass: "#d4a017",
      accent: "#ffd36a",
      rows: buildAdventure({
        width: 92,
        gaps: [
          [12, 2],
          [26, 2],
          [40, 2],
          [54, 2],
          [70, 2],
          [82, 2],
        ],
        platforms: [
          { x: 7, y: 9, w: 4 },
          { x: 16, y: 7, w: 4 },
          { x: 22, y: 5, w: 3 },
          { x: 32, y: 8, w: 4 },
          { x: 38, y: 6, w: 3 },
          { x: 48, y: 9, w: 4 },
          { x: 58, y: 7, w: 4 },
          { x: 64, y: 5, w: 3 },
          { x: 76, y: 8, w: 4 },
          { x: 86, y: 6, w: 3 },
        ],
        stars: [
          { x: 8, y: 8 },
          { x: 17, y: 6 },
          { x: 33, y: 7 },
          { x: 49, y: 8 },
          { x: 59, y: 6 },
          { x: 77, y: 7 },
          { x: 30, y: 10 },
          { x: 66, y: 10 },
        ],
        actors: [
          { x: 18, y: 11, ch: "w" },
          { x: 18, y: 6, ch: "y" },
          { x: 24, y: 11, ch: "k" },
          { x: 34, y: 11, ch: "m" },
          { x: 44, y: 11, ch: "b" },
          { x: 50, y: 11, ch: "f" },
          { x: 60, y: 6, ch: "y" },
          { x: 66, y: 11, ch: "i" },
          { x: 74, y: 11, ch: "k" },
          { x: 80, y: 11, ch: "s" },
        ],
        checkpoint: 52,
        food: 68,
        life: 39,
      }),
    }),
    makeLevel({
      id: "throneroom",
      name: "Throne of Bramble",
      sky: ["#1a0d28", "#4a1d4a", "#ff7a59"],
      hill: "#5a2a4a",
      ground: "#4a3040",
      grass: "#c45c7a",
      accent: "#ffb0c8",
      rows: [
        "................................",
        "................................",
        "................................",
        "..............o.................",
        ".............===................",
        "................................",
        "................................",
        "................................",
        "................................",
        "................................",
        ".................B..............",
        "..P.............................",
        "################################",
        "################################",
        "################################",
        "################################",
        "################################",
      ],
    }),
  ];

  root.PuffboundLevels = { LEVELS: LEVELS, makeLevel: makeLevel };
})(typeof window !== "undefined" ? window : globalThis);
