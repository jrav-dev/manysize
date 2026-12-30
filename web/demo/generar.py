"""Rehace las imágenes de la demo con el propio Manysize.

    python3 web/demo/generar.py        (desde la raíz del repo; necesita Docker)

Sube los originales de esta carpeta a un Manysize temporal con todas las medidas
que se pueden elegir en la portada, y guarda los resultados y sus pesos.
Si la web está arrancada, reiníciala después.
"""
import json, os, pathlib, shutil, subprocess, tempfile, time, urllib.request, uuid

WIDTHS = {
    "photo": [320, 480, 800, 1200, 1600, 2000],
    "avatar": [40, 80, 160, 240, 400, 640],
    "cover": [120, 240, 400, 600, 900, 1200],
}
FORMATS = ["webp", "avif", "jpeg"]
KEY = "clave-solo-para-desarrollo"
URL = "http://127.0.0.1:18080"

here = pathlib.Path(__file__).resolve().parent
web, root = here.parent, here.parent.parent
compose = ["docker", "compose", "-p", "manysize-demo", "--profile", "test"]


def upload(kind, data):
    mark = uuid.uuid4().hex
    body = (f'--{mark}\r\nContent-Disposition: form-data; name="file"; filename="a.jpg"\r\n\r\n').encode()
    body += data + f"\r\n--{mark}--\r\n".encode()
    headers = {"X-API-Key": KEY, "Content-Type": f"multipart/form-data; boundary={mark}"}
    return json.load(urllib.request.urlopen(urllib.request.Request(f"{URL}/images/{kind}", body, headers)))


config = {"types": {k: {"sizes": {f"{f}-{w}": {"width": w, "format": f} for w in ws for f in FORMATS}} for k, ws in WIDTHS.items()}}
with tempfile.TemporaryDirectory() as tmp:
    path = pathlib.Path(tmp, "config.json")
    path.write_text(json.dumps(config))
    os.chmod(tmp, 0o755)
    try:
        subprocess.run([*compose, "run", "-d", "--build", "--name", "manysize-demo", "-p", "127.0.0.1:18080:8080",
                        "-v", f"{path}:/etc/manysize/config.json:ro", "final"], cwd=root, check=True)
        for _ in range(60):
            try:
                urllib.request.urlopen(f"{URL}/health")
                break
            except OSError:
                time.sleep(1)
        result = {}
        for kind in WIDTHS:
            original = (here / f"{kind}.jpg").read_bytes()
            image = upload(kind, original)
            out = web / "public" / "demo" / kind
            shutil.rmtree(out, ignore_errors=True)
            out.mkdir(parents=True)
            sizes = {}
            for name, size in image["sizes"].items():
                file = f"{size['width']}.{size['format']}"
                (out / file).write_bytes(urllib.request.urlopen(f"{URL}/images/{kind}/{image['id']}/{name}").read())
                sizes.setdefault(size["format"], {})[size["width"]] = {"height": size["height"], "bytes": size["bytes"]}
            result[kind] = {"width": image["width"], "height": image["height"], "bytes": len(original),
                            "colors": image["colors"], "widths": WIDTHS[kind], "sizes": sizes}
        (web / "src" / "data" / "demo.json").write_text(json.dumps(result, indent=1) + "\n")
    finally:
        subprocess.run(["docker", "rm", "-f", "manysize-demo"], cwd=root, capture_output=True)
        subprocess.run([*compose, "down", "-v"], cwd=root, capture_output=True)
