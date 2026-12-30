// Las cuentas del editor, solas y contra un Manysize de verdad.
import assert from "node:assert/strict";
import { test } from "node:test";
import { deflateSync } from "node:zlib";

import { cropped, cut, focusIn, fromEdit, output, straighten, toEdit, turn, untouched, withCrop, withFocus, type State } from "../src/geometry.ts";
import { Manysize } from "../src/index.ts";

const image = { width: 1200, height: 800 };
const near = (a: number, b: number, margin = 0.5) => assert.ok(Math.abs(a - b) <= margin, `${a} ≠ ${b}`);

const cropAt = (state: State, x: number, y: number, width: number, height: number) => {
  const area = straighten(image, state);
  return withCrop(image, state, { x: x * area.width, y: y * area.height, width: width * area.width, height: height * area.height });
};
const states: Record<string, State> = {
  "sin tocar": untouched,
  "girada": { ...untouched, angle: -7.5 },
  "a 45°": { ...untouched, angle: 45 },
  "de lado": { ...untouched, turns: 1 },
  "de lado y girada": { ...untouched, turns: 3, angle: 12 },
  "recortada": cropAt(untouched, 0.2, -0.1, 0.5, 0.6),
  "girada y recortada": cropAt({ ...untouched, turns: 2, angle: 9 }, -0.25, 0.2, 0.4, 0.5),
};

test("sin cambios no se manda nada", () => {
  assert.deepEqual(toEdit(image, untouched), {});
  assert.deepEqual(toEdit(image, fromEdit(image, {})), {});
  assert.deepEqual(toEdit(image, turn(turn(untouched, 1), -1)), {});
});

test("los retoques guardados se vuelven a abrir igual", () => {
  for (const [name, state] of Object.entries(states)) {
    const edit = toEdit(image, withFocus(state, cropped(image, state), { x: 0.3, y: 0.8 }));
    const again = toEdit(image, fromEdit(image, edit));
    assert.equal(again.rotate, edit.rotate, name);
    for (const key of ["x", "y", "width", "height"] as const) near(again.crop?.[key] ?? 0, edit.crop?.[key] ?? 0, 0.0002);
    for (const key of ["x", "y"] as const) near(again.focus![key], edit.focus![key], 0.0005);
  }
});

test("el recorte nunca se sale de la foto, y el punto sigue en su sitio al girar", () => {
  const start = withFocus(cropAt(untouched, 0.3, 0.3, 0.4, 0.4), cropped(image, cropAt(untouched, 0.3, 0.3, 0.4, 0.4)), { x: 0.5, y: 0.5 });
  for (let angle = -45; angle <= 45; angle += 5) {
    const state = { ...start, angle };
    const [box, area] = [cropped(image, state), straighten(image, state)];
    assert.ok(Math.abs(box.x) + box.width / 2 <= area.width / 2 + 1e-6 && Math.abs(box.y) + box.height / 2 <= area.height / 2 + 1e-6);
    near(box.width / box.height, 1.5, 1e-6);
  }
  assert.deepEqual(cropped(image, { ...start, angle: 0 }), cropped(image, start));
});

test("la proporción fija se respeta", () => {
  for (const [name, state] of Object.entries(states)) {
    const box = cropped(image, state, 1);
    near(box.width, box.height, 1e-6);
    // A 45° lo que queda ya es cuadrado: no hay nada que recortar.
    assert.equal(toEdit(image, state, 1).crop === undefined, name === "a 45°");
  }
});

test("lo que enseña el editor mide lo mismo que lo que hace Manysize", async () => {
  const manysize = new Manysize({ url: process.env.MANYSIZE_URL!, apiKey: process.env.MANYSIZE_API_KEY! });
  const file = png(image.width, image.height);
  const sizes = { wide: { width: 1920, height: 480 }, mobile: { width: 780, height: 480 } };
  for (const state of Object.values(states)) {
    const made = await manysize.upload("banner", file, { edit: toEdit(image, state) });
    const box = cropped(image, state);
    for (const [key, size] of Object.entries(sizes)) {
      const shown = output(cut(box, size, focusIn(state, box)), size);
      near(made.sizes[key]!.width, shown.width, 1);
      near(made.sizes[key]!.height, shown.height, 1);
    }
    await manysize.delete("banner", made.id);
  }
});

/** Un PNG gris de esas medidas. */
function png(width: number, height: number) {
  const chunk = (type: string, data: Uint8Array) => {
    const body = Buffer.concat([Buffer.from(type), data]);
    const out = Buffer.alloc(body.length + 8);
    out.writeUInt32BE(data.length);
    body.copy(out, 4);
    out.writeUInt32BE(crc(body), body.length + 4);
    return out;
  };
  const header = Buffer.alloc(13);
  header.writeUInt32BE(width);
  header.writeUInt32BE(height, 4);
  header.set([8, 0], 8);
  const rows = Buffer.alloc((width + 1) * height, 128);
  for (let y = 0; y < height; y++) rows[y * (width + 1)] = 0;
  return new Uint8Array(Buffer.concat([Buffer.from([137, 80, 78, 71, 13, 10, 26, 10]), chunk("IHDR", header), chunk("IDAT", deflateSync(rows)), chunk("IEND", Buffer.alloc(0))]));
}

function crc(data: Uint8Array): number {
  let value = ~0;
  for (const byte of data) {
    value ^= byte;
    for (let bit = 0; bit < 8; bit++) value = (value >>> 1) ^ (value & 1 ? 0xedb88320 : 0);
  }
  return ~value >>> 0;
}
