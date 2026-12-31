// Las cuentas del editor. Son las mismas que hace Manysize en
// internal/imaging/edit.go: si cambian allí, hay que cambiarlas aquí.
import type { Edit } from "./index.ts";

export interface Point { x: number; y: number }
export interface Size { width: number; height: number }
/** Un rectángulo por su centro, medido desde el centro de la imagen y en sus píxeles. */
export interface Box extends Size, Point {}

/**
 * Lo que se ha elegido. El recorte y el punto se guardan sobre la foto sin
 * girar: así siguen pegados a lo que se marcó aunque después se gire.
 */
export interface State {
  /** Cuartos de vuelta, de 0 a 3. */
  turns: number;
  /** Grados que se suman a los cuartos de vuelta, de -45 a 45. */
  angle: number;
  /** El centro va sobre la foto sin girar; las medidas, tal y como se ven. */
  crop: Box | null;
  focus: Point | null;
}

export const untouched: State = { turns: 0, angle: 0, crop: null, focus: null };

export const clamp = (value: number, min: number, max: number) => Math.max(min, Math.min(max, value));
const round = (value: number, decimals: number) => Number(value.toFixed(decimals));
const degrees = (state: State) => state.turns * 90 + state.angle;

function spin({ x, y }: Point, by: number): Point {
  const angle = (by * Math.PI) / 180;
  const [sin, cos] = [Math.sin(angle), Math.cos(angle)];
  return { x: x * cos - y * sin, y: x * sin + y * cos };
}

/** Lo que ocupa la foto entera una vez girada, con sus esquinas vacías. */
function bounds({ width, height }: Size, by: number): Size {
  const angle = (by * Math.PI) / 180;
  const [sin, cos] = [Math.abs(Math.sin(angle)), Math.abs(Math.cos(angle))];
  return { width: width * cos + height * sin, height: width * sin + height * cos };
}

/** Lo más grande que queda recto al girar, sin esquinas vacías. */
export function straighten(image: Size, state: State): Size {
  const [w, h] = state.turns % 2 ? [image.height, image.width] : [image.width, image.height];
  const angle = (Math.abs(state.angle) * Math.PI) / 180;
  const [sin, cos] = [Math.sin(angle), Math.cos(angle)];
  const [long, short] = [Math.max(w, h), Math.min(w, h)];
  if (short <= 2 * sin * cos * long || Math.abs(sin - cos) < 1e-9) {
    const half = short / 2;
    return w >= h ? { width: half / sin, height: half / cos } : { width: half / cos, height: half / sin };
  }
  const d = cos * cos - sin * sin;
  return { width: (w * cos - h * sin) / d, height: (h * cos - w * sin) / d };
}

/** Lo más grande con esa proporción que cabe en size. */
export function fit(ratio: number, { width, height }: Size): Size {
  return width / height > ratio ? { width: height * ratio, height } : { width, height: width / ratio };
}

/** Lo que ocupa la foto entera ya girada, con las esquinas vacías. */
export const turned = (image: Size, state: State): Size => bounds(image, degrees(state));

/** Lo más grande con esa proporción que cabe en la foto girada, sin esquinas vacías. */
export function largest(image: Size, state: State, ratio: number): Size {
  const needs = bounds({ width: ratio, height: 1 }, degrees(state));
  const height = Math.min(image.width / needs.width, image.height / needs.height);
  return { width: height * ratio, height };
}

/**
 * Mete box en la foto girada, sin esquinas vacías: primero la encoge, si no
 * cabe, y después la mueve lo justo. Sobre la foto sin girar, el sitio donde
 * puede estar su centro es un rectángulo.
 */
export function inside(image: Size, state: State, box: Box): Box {
  const needs = bounds(box, degrees(state));
  const scale = Math.min(1, image.width / needs.width, image.height / needs.height);
  const [x, y] = [(image.width - needs.width * scale) / 2, (image.height - needs.height * scale) / 2];
  const center = spin(box, -degrees(state));
  return {
    ...spin({ x: clamp(center.x, -x, x), y: clamp(center.y, -y, y) }, degrees(state)),
    width: box.width * scale, height: box.height * scale,
  };
}

function fits(image: Size, state: State, box: Box): boolean {
  const needs = bounds(box, degrees(state));
  const { x, y } = spin(box, -degrees(state));
  return Math.abs(x) * 2 + needs.width <= image.width + 1e-3 && Math.abs(y) * 2 + needs.height <= image.height + 1e-3;
}

/**
 * Mueve box. Al girar, lo más grande que cabe no tiene hacia dónde moverse:
 * entonces se encoge según se aparta, hasta la mitad.
 */
export function move(image: Size, state: State, box: Box, dx: number, dy: number): Box {
  const target = { ...box, x: box.x + dx, y: box.y + dy };
  const needs = bounds(box, degrees(state));
  const room = Math.max(1 - needs.width / image.width, 1 - needs.height / image.height);
  if (!state.angle || room > 0.02) return inside(image, state, target);
  const { x, y } = spin(target, -degrees(state));
  const scale = clamp(Math.min((image.width - 2 * Math.abs(x)) / needs.width, (image.height - 2 * Math.abs(y)) / needs.height), 0.5, 1);
  return inside(image, state, { ...target, width: box.width * scale, height: box.height * scale });
}

/**
 * Mueve un lado o una esquina de box, sin mover lo de enfrente, hasta width y
 * height o hasta donde llegue la foto.
 */
export function resize(image: Size, state: State, box: Box, [hx, hy]: [number, number], to: Size, aspect?: number): Box {
  const at = ({ width, height }: Size): Box =>
    ({ width, height, x: box.x + (hx * (width - box.width)) / 2, y: box.y + (hy * (height - box.height)) / 2 });
  // De from a to, lo más lejos que se pueda.
  const reach = (from: Size, to: Size): Size => {
    if (fits(image, state, at(to))) return to;
    let [min, max, size] = [0, 1, from];
    for (let step = 0; step < 24; step++) {
      const half = (min + max) / 2;
      const next = { width: from.width + (to.width - from.width) * half, height: from.height + (to.height - from.height) * half };
      if (fits(image, state, at(next))) [min, size] = [half, next];
      else max = half;
    }
    return size;
  };
  let size = reach(box, to);
  if (!aspect) {
    // Si un lado ya no da más de sí, el otro puede seguir.
    size = reach(size, { width: to.width, height: size.height });
    size = reach(size, { width: size.width, height: to.height });
  }
  return at(size);
}

/** Lo que se queda de la foto ya girada. Con aspect, siempre en esa proporción. */
export function cropped(image: Size, state: State, aspect?: number): Box {
  if (!state.crop) return { ...(aspect ? largest(image, state, aspect) : straighten(image, state)), x: 0, y: 0 };
  const size = aspect && Math.abs(state.crop.width / state.crop.height / aspect - 1) > 1e-3 ? fit(aspect, state.crop) : state.crop;
  return inside(image, state, { ...spin(state.crop, degrees(state)), width: size.width, height: size.height });
}

/** Es lo que Manysize deja si no se le manda ningún recorte. */
function whole(image: Size, state: State, box: Box): boolean {
  const area = straighten(image, state);
  return Math.abs(area.width - box.width) < 0.5 && Math.abs(area.height - box.height) < 0.5 && Math.hypot(box.x, box.y) < 0.5;
}

/** Cambia el recorte. box va sobre la foto ya girada. */
export function withCrop(image: Size, state: State, box: Box): State {
  if (whole(image, state, box)) return { ...state, crop: null };
  return { ...state, crop: { ...spin(box, -degrees(state)), width: box.width, height: box.height } };
}

/** El punto importante, de 0 a 1 dentro del recorte. */
export function focusIn(state: State, box: Box): Point {
  if (!state.focus) return { x: 0.5, y: 0.5 };
  const { x, y } = spin(state.focus, degrees(state));
  return { x: clamp((x - box.x) / box.width + 0.5, 0, 1), y: clamp((y - box.y) / box.height + 0.5, 0, 1) };
}

export function withFocus(state: State, box: Box, { x, y }: Point): State {
  const point = { x: box.x + (clamp(x, 0, 1) - 0.5) * box.width, y: box.y + (clamp(y, 0, 1) - 0.5) * box.height };
  return { ...state, focus: spin(point, -degrees(state)) };
}

/** Gira un cuarto de vuelta: 1 a la derecha, -1 a la izquierda. */
export function turn(state: State, by: 1 | -1): State {
  const { crop } = state;
  return {
    ...state,
    turns: (state.turns + by + 4) % 4,
    crop: crop && { ...crop, width: crop.height, height: crop.width },
  };
}

/** Lo que hay que mandar a Manysize. Sin cambios, `{}`. */
export function toEdit(image: Size, state: State, aspect?: number): Edit {
  const edit: Edit = {};
  const by = degrees(state) > 180 ? degrees(state) - 360 : degrees(state);
  if (by) edit.rotate = round(by, 2);
  const box = cropped(image, state, aspect);
  if (!whole(image, state, box)) {
    const full = bounds(image, by);
    const [width, height] = [round(box.width / full.width, 5), round(box.height / full.height, 5)];
    edit.crop = {
      x: round(clamp((box.x - box.width / 2) / full.width + 0.5, 0, 1 - width), 5),
      y: round(clamp((box.y - box.height / 2) / full.height + 0.5, 0, 1 - height), 5),
      width, height,
    };
  }
  if (state.focus) {
    const { x, y } = focusIn(state, box);
    edit.focus = { x: round(x, 4), y: round(y, 4) };
  }
  return edit;
}

/** Lo contrario de toEdit, para seguir con unos retoques guardados. */
export function fromEdit(image: Size, { rotate = 0, crop, focus }: Edit): State {
  const quarters = Math.round(rotate / 90);
  let state: State = { ...untouched, turns: ((quarters % 4) + 4) % 4, angle: rotate - quarters * 90 };
  if (crop) {
    const full = bounds(image, rotate);
    state = withCrop(image, state, inside(image, state, {
      x: (crop.x + crop.width / 2 - 0.5) * full.width,
      y: (crop.y + crop.height / 2 - 0.5) * full.height,
      width: crop.width * full.width,
      height: crop.height * full.height,
    }));
  }
  return focus ? withFocus(state, cropped(image, state), focus) : state;
}

/** El trozo de box que usa un tamaño con recorte: lo más centrado posible en el punto. */
export function cut(box: Box, size: Size, focus: Point): Box {
  const { width, height } = fit(size.width / size.height, box);
  const [x, y] = [(box.width - width) / 2, (box.height - height) / 2];
  return {
    width, height,
    x: box.x + clamp((focus.x - 0.5) * box.width, -x, x),
    y: box.y + clamp((focus.y - 0.5) * box.height, -y, y),
  };
}

/** Las medidas con las que sale: Manysize reduce, pero nunca agranda. */
export function output(box: Size, size: Size): Size {
  const scale = Math.min(1, size.width / box.width, size.height / box.height);
  return { width: Math.max(1, Math.round(box.width * scale)), height: Math.max(1, Math.round(box.height * scale)) };
}

/** Estilo de la foto dentro de una caja que solo enseña box. */
export function place(image: Size, box: Box, state: State): Record<string, string> {
  return {
    width: `${(image.width / box.width) * 100}%`,
    left: `${50 - (box.x / box.width) * 100}%`,
    top: `${50 - (box.y / box.height) * 100}%`,
    transform: `translate(-50%, -50%) rotate(${degrees(state)}deg)`,
  };
}
