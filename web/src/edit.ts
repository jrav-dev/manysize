// Las mismas cuentas que internal/imaging/edit.go, para enseñar el recorte sin
// subir nada. Si cambian allí, hay que cambiarlas aquí.
export type Point = { x: number; y: number };
export type Size = { width: number; height: number };
/** Una parte de la imagen ya girada: medidas, y lo que se aparta su centro del de la imagen. */
export type Region = Size & { dx: number; dy: number };

const clamp = (value: number, limit: number) => Math.max(-limit, Math.min(limit, value));

/** Lo más grande que queda recto al girar, sin esquinas vacías. Hasta 45°. */
export function straighten({ width: w, height: h }: Size, degrees: number): Region {
  const angle = (Math.abs(degrees) * Math.PI) / 180;
  const [sin, cos] = [Math.sin(angle), Math.cos(angle)];
  const [long, short] = [Math.max(w, h), Math.min(w, h)];
  if (short <= 2 * sin * cos * long) {
    const half = short / 2;
    const [width, height] = w >= h ? [half / sin, half / cos] : [half / cos, half / sin];
    return { width, height, dx: 0, dy: 0 };
  }
  const d = cos * cos - sin * sin;
  return { width: (w * cos - h * sin) / d, height: (h * cos - w * sin) / d, dx: 0, dy: 0 };
}

/** El trozo con la proporción de size que mejor deja el punto en el centro. */
export function crop(region: Region, size: Size, focus: Point): Region {
  const ratio = size.width / size.height;
  const { width: w, height: h } = region;
  const [width, height] = w / h > ratio ? [h * ratio, h] : [w, w / ratio];
  return {
    width, height,
    dx: region.dx + clamp((focus.x - 0.5) * w, (w - width) / 2),
    dy: region.dy + clamp((focus.y - 0.5) * h, (h - height) / 2),
  };
}

/** Estilo de la imagen dentro de una caja que solo enseña region. */
export const place = (image: Size, region: Region, degrees: number) => ({
  width: `${(image.width / region.width) * 100}%`,
  left: `${50 - (region.dx / region.width) * 100}%`,
  top: `${50 - (region.dy / region.height) * 100}%`,
  transform: `translate(-50%, -50%) rotate(${degrees}deg)`,
});
