// Se prueba contra un Manysize de verdad: docker compose run --rm --build test-client
import assert from "node:assert/strict";
import { createServer } from "node:http";
import type { AddressInfo } from "node:net";
import { test } from "node:test";

import { Manysize, ManysizeError } from "../src/index.ts";

const url = process.env.MANYSIZE_URL;
const apiKey = process.env.MANYSIZE_API_KEY;
if (!url || !apiKey) throw new Error("Faltan MANYSIZE_URL y MANYSIZE_API_KEY");

const manysize = new Manysize({ url, apiKey });
// PNG rojo de 1×1.
const pixel = new Uint8Array(Buffer.from(
  "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAIAAACQd1PeAAAADElEQVR4nGP4z8AAAAMBAQDJ/pLvAAAAAElFTkSuQmCC", "base64"));

const fails = (status: number, code: string) => (error: unknown) => {
  assert.ok(error instanceof ManysizeError, String(error));
  assert.deepEqual([error.status, error.code], [status, code]);
  assert.ok(error.message);
  return true;
};

test("subir, ver, regenerar y borrar", async () => {
  const image = await manysize.upload("avatar", pixel);
  assert.equal(image.type, "avatar");
  assert.deepEqual([image.width, image.height, image.animated], [1, 1, false]);
  assert.match(image.colors.dominant ?? "", /^#f[ef]0000$/);
  assert.deepEqual(Object.keys(image.sizes).sort(), ["large", "small"]);

  const small = image.sizes.small;
  assert.ok(small);
  const served = await fetch(small.url);
  assert.equal(served.status, 200);
  assert.equal(served.headers.get("content-type"), "image/webp");
  assert.equal((await served.arrayBuffer()).byteLength, small.bytes);

  assert.deepEqual(await manysize.regenerate("avatar", image.id), image);

  await manysize.delete("avatar", image.id);
  assert.equal((await fetch(small.url)).status, 404);
  await assert.rejects(manysize.delete("avatar", image.id), fails(404, "not_found"));
  await assert.rejects(manysize.regenerate("avatar", image.id), fails(404, "not_found"));
});

test("girar, recortar y centrar", async () => {
  const image = await manysize.upload("banner", pixel, { edit: { rotate: 90, focus: { x: 0.5, y: 0.2 } } });
  const same = await manysize.regenerate("banner", image.id);
  assert.deepEqual(same, image);
  const edited = await manysize.regenerate("banner", image.id, { edit: { crop: { x: 0, y: 0, width: 1, height: 1 } } });
  assert.equal(edited.id, image.id);
  await assert.rejects(manysize.regenerate("banner", image.id, { edit: { rotate: 999 } }), fails(400, "invalid_edit"));
  await assert.rejects(manysize.upload("banner", pixel, { edit: { rotate: 999 } }), fails(400, "invalid_edit"));
  await manysize.delete("banner", image.id);
});

test("admite Blob, File y ArrayBuffer", async () => {
  for (const file of [new Blob([pixel]), new File([pixel], "foto ñ.png"), pixel.buffer]) {
    const { id } = await manysize.upload("avatar", file);
    await manysize.delete("avatar", id);
  }
});

test("los errores de Manysize llegan con su código", async () => {
  await assert.rejects(manysize.upload("nada", pixel), fails(404, "unknown_type"));
  await assert.rejects(manysize.upload("avatar", new Blob(["hola"])), fails(415, "unsupported_format"));
  const intruder = new Manysize({ url, apiKey: "otra-clave-cualquiera" });
  await assert.rejects(intruder.upload("avatar", pixel), fails(401, "unauthorized"));
});

test("no se puede salir de la ruta con el tipo o el id", async () => {
  for (const id of ["", ".", ".."]) {
    await assert.rejects(manysize.delete("avatar", id), TypeError);
  }
  await assert.rejects(manysize.delete("avatar", "../cover/x"), fails(404, "not_found"));
});

test("configuración incorrecta", () => {
  assert.throws(() => new Manysize({ url: "manysize", apiKey }), TypeError);
  assert.throws(() => new Manysize({ url, apiKey: "" }), TypeError);
});

test("respuestas ajenas, redirecciones, esperas y cancelaciones", async (t) => {
  const server = createServer((request, response) => {
    if (request.url?.includes("/html/")) response.writeHead(502).end("<h1>Bad gateway</h1>");
    else if (request.url?.includes("/ok/")) response.writeHead(200).end("<h1>Hola</h1>");
    else if (request.url?.includes("/lejos/")) response.writeHead(307, { location: "http://example.invalid/" }).end();
    // El resto se queda sin respuesta.
  });
  await new Promise<void>((resolve) => server.listen(0, resolve));
  t.after(() => {
    server.closeAllConnections();
    server.close();
  });
  const fake = new Manysize({ url: `http://localhost:${(server.address() as AddressInfo).port}/`, apiKey, timeoutMs: 300 });

  await assert.rejects(fake.regenerate("html", "x"), fails(502, "unexpected_response"));
  await assert.rejects(fake.regenerate("ok", "x"), fails(200, "unexpected_response"));
  await assert.rejects(fake.regenerate("lejos", "x"), TypeError);
  await assert.rejects(fake.regenerate("nunca", "x"), { name: "TimeoutError" });
  await assert.rejects(fake.regenerate("nunca", "x", { signal: AbortSignal.abort() }), { name: "AbortError" });
});
