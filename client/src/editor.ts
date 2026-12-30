import {
  clamp, cropped, cut, fit, focusIn, fromEdit, inside, output, place, straighten, toEdit, turn, untouched, withCrop, withFocus,
  type Box, type Point, type Size, type State,
} from "./geometry.ts";
import type { Edit } from "./index.ts";
import { labelsFor, type EditorLabels } from "./labels.ts";
import { dialogStyle, editorStyle } from "./style.ts";

export type { Edit, EditorLabels };

export type EditorTool = "rotate" | "crop" | "zoom" | "focus";

/** Un tamaño que recorta (`crop: true` en Manysize), para enseñar cómo queda. */
export interface EditorPreview extends Size {
  label?: string;
}

/** Lo que hay que mandar a tu servidor. */
export interface EditorValue {
  /** La imagen elegida, sin tocar. `null` si se abrió con `src`. */
  file: File | Blob | null;
  edit: Edit;
}

const maxZoom = 5;
/** El recorte más pequeño, como parte de la foto. */
const minCrop = 0.1;
const accept = "image/jpeg,image/png,image/webp,image/gif,image/avif";
const parts = "button,confirm,cancel,title,dialog,footer,empty,stage,frame,handle,point,controls,slider,number,previews,preview,caption";

const template = `
<style>${editorStyle}</style>
<input type="file" hidden>
<div class="empty" part="empty">
  <p class="error" role="alert" hidden></p>
  <button type="button" class="button pick" part="button"></button>
  <span class="drop"></span>
</div>
<div class="editor" hidden>
  <div class="stage" part="stage">
    <div class="view">
      <div class="picture"><img alt="" draggable="false"><div class="shade"></div></div>
      <div class="frame" part="frame" role="application">
        ${[[-1, -1], [0, -1], [1, -1], [1, 0], [1, 1], [0, 1], [-1, 1], [-1, 0]].map(([x, y]) =>
          `<span class="handle" part="handle" data-x="${x}" data-y="${y}" style="left:${(x! + 1) * 50}%;top:${(y! + 1) * 50}%;cursor:${x && y ? (x === y ? "nwse" : "nesw") : x ? "ew" : "ns"}-resize"></span>`).join("")}
      </div>
      <button type="button" class="point" part="point"></button>
    </div>
  </div>
  <div class="controls" part="controls">
    <div class="control rotate">
      <span class="name"></span>
      <div class="row">
        <input type="range" class="angle" part="slider" min="-45" max="45" step="0.5">
        <input type="number" class="number" part="number" min="-45" max="45" step="0.1" inputmode="decimal">
      </div>
      <div class="row">
        <button type="button" class="button icon left" part="button"><svg viewBox="0 0 24 24" aria-hidden="true"><path d="M4 4v5h5"/><path d="M4.5 9A8 8 0 1 1 4 13"/></svg></button>
        <button type="button" class="button icon right" part="button"><svg viewBox="0 0 24 24" aria-hidden="true"><path d="M20 4v5h-5"/><path d="M19.5 9A8 8 0 1 0 20 13"/></svg></button>
      </div>
    </div>
    <label class="control zoom">
      <span class="name"></span>
      <span class="row"><input type="range" part="slider" min="1" max="${maxZoom}" step="0.01"></span>
    </label>
    <output class="keeps"></output>
    <div class="actions">
      <button type="button" class="button reset" part="button"></button>
      <button type="button" class="button change" part="button"></button>
    </div>
  </div>
  <div class="previews" part="previews"></div>
</div>`;

// En el servidor no hay HTMLElement: así se puede importar también desde allí.
const Base = (globalThis.HTMLElement ?? class {}) as typeof HTMLElement;

/**
 * Editor de imágenes: gira, recorta y centra. No toca la imagen ni la sube:
 * da el archivo y los retoques para que los mande tu servidor.
 *
 * Avisa con `change` (cada vez que cambia algo), `load` y `error`.
 */
export class ManysizeEditor extends Base {
  static observedAttributes = ["src", "tools", "previews", "aspect", "accept", "lang"];
  static formAssociated = true;

  #internals?: ElementInternals;
  #file: File | Blob | null = null;
  #url: string | null = null;
  #image: Size | null = null;
  #state: State = untouched;
  /** Retoques puestos antes de que cargara la imagen. */
  #pending: Edit | null = null;
  #previews: EditorPreview[] | null = null;
  #labels: Partial<EditorLabels> = {};
  /** La imagen se eligió aquí, y no desde la aplicación. */
  #picked = false;
  #load = 0;
  #loading = false;

  constructor() {
    super();
    this.#internals = this.attachInternals?.();
    this.attachShadow({ mode: "open" }).innerHTML = template;
    this.#listen();
  }

  connectedCallback() {
    // Lo que se puso antes de que existiera el componente.
    for (const name of ["file", "edit", "previews", "labels"] as const) {
      if (!Object.hasOwn(this, name)) continue;
      const value = this[name];
      delete (this as Record<string, unknown>)[name];
      (this as Record<string, unknown>)[name] = value;
    }
    if (this.#file && !this.#url) this.#open(this.#file);
    this.#text();
  }

  disconnectedCallback() {
    if (this.#file) this.#release();
  }

  attributeChangedCallback(name: string, before: string | null, value: string | null) {
    if (before === value) return;
    if (name === "src") {
      if (value === null && this.#file) return;
      this.#file = null;
      this.#picked = false;
      this.#open(value);
    } else if (name === "lang") this.#text();
    else {
      if (name === "previews") this.#previews = null;
      this.#draw();
    }
  }

  formResetCallback() {
    this.file = null;
  }

  /** La imagen que se ajusta. */
  get file(): File | Blob | null { return this.#file; }
  set file(file: File | Blob | null | undefined) {
    this.#picked = false;
    this.#file = file ?? null;
    this.#open(this.#file ?? this.getAttribute("src"));
  }

  /** Los retoques, listos para `upload` y `regenerate`. */
  get edit(): Edit {
    return this.#image ? toEdit(this.#image, this.#state, this.#aspect) : (this.#pending ?? {});
  }
  set edit(edit: Edit | null | undefined) {
    if (this.#image) {
      this.#state = fromEdit(this.#image, edit ?? {});
      this.#draw();
    } else this.#pending = edit ?? null;
  }

  /** Los tamaños que se enseñan. También como atributo: `previews="Ordenador 1920x480, Móvil 800x800"`. */
  get previews(): EditorPreview[] {
    return this.#previews ?? (this.getAttribute("previews") ?? "").split(",").flatMap((text) => {
      const [, label, width, height] = /^\s*(.*?)\s*(\d+)\s*[x×]\s*(\d+)\s*$/.exec(text) ?? [];
      return Number(width) && Number(height) ? [{ width: Number(width), height: Number(height), ...(label && { label }) }] : [];
    });
  }
  set previews(previews: EditorPreview[] | null | undefined) {
    this.#previews = previews ?? null;
    this.#draw();
  }

  /** Cambia los textos que quieras; el resto se queda igual. */
  get labels(): EditorLabels {
    return { ...labelsFor((this.closest("[lang]") ?? document.documentElement).getAttribute("lang") ?? ""), ...this.#labels };
  }
  set labels(labels: Partial<EditorLabels> | null | undefined) {
    this.#labels = labels ?? {};
    this.#text();
  }

  /** Vuelve a dejar la imagen como estaba. */
  reset() {
    this.#set(untouched);
  }

  get #aspect(): number | undefined {
    const [width, height = 1] = (this.getAttribute("aspect") ?? "").split(/[/:x]/).map(Number);
    return width && height && width > 0 && height > 0 ? width / height : undefined;
  }

  #has(tool: EditorTool): boolean {
    const tools = this.getAttribute("tools");
    return tools === null || tools.split(/[\s,]+/).includes(tool);
  }

  #$<T extends HTMLElement = HTMLElement>(selector: string): T {
    return this.shadowRoot!.querySelector<T>(selector)!;
  }

  #release() {
    if (this.#url) URL.revokeObjectURL(this.#url);
    this.#url = null;
  }

  async #open(source: Blob | string | null) {
    const load = ++this.#load;
    // Al volver a la página con la misma imagen se conserva lo que se había hecho.
    const kept = this.#image && !this.#url && source instanceof Blob ? this.edit : this.#pending;
    const had = this.#image !== null;
    this.#release();
    this.#image = null;
    this.#state = untouched;
    this.#pending = kept;
    this.#problem(false);
    this.#loading = source !== null;
    if (source === null) {
      // Vue y otros ponen `file` a null al principio: los retoques aún pueden estar esperando.
      if (had) this.#pending = null;
      return this.#draw();
    }
    if (!had) this.#draw();
    const src = source instanceof Blob ? (this.#url = URL.createObjectURL(source)) : source;
    const image = this.#$<HTMLImageElement>(".picture img");
    const loaded = await new Promise<boolean>((resolve) => {
      image.onload = () => resolve(image.naturalWidth > 0 && image.naturalHeight > 0);
      image.onerror = () => resolve(false);
      image.src = src;
    });
    if (load !== this.#load) return;
    this.#loading = false;
    if (!loaded) {
      this.#problem(true);
      this.#draw();
      this.dispatchEvent(new Event("error"));
      return;
    }
    this.#image = { width: image.naturalWidth, height: image.naturalHeight };
    this.#state = fromEdit(this.#image, this.#pending ?? {});
    this.#pending = null;
    // Ni tan alto que no quepa ni tan bajo que no se pueda tocar.
    this.#$(".stage").style.setProperty("--room", String(clamp(image.naturalWidth / image.naturalHeight, 1, 1.8)));
    this.#draw();
    this.dispatchEvent(new Event("load"));
    this.#changed();
  }

  #pick(file: File | undefined) {
    if (!file) return;
    this.#pending = null;
    this.#image = null;
    this.file = file;
    this.#picked = true;
  }

  #problem(shown: boolean) {
    this.#$(".error").hidden = !shown;
  }

  #set(state: State) {
    if (!this.#image) return;
    this.#state = state;
    this.#draw();
    this.#changed();
  }

  #changed() {
    this.dispatchEvent(new CustomEvent<EditorValue>("change", { bubbles: true, detail: { file: this.#file, edit: this.edit } }));
  }

  #text() {
    if (!this.isConnected) return;
    const labels = this.labels;
    const texts = {
      ".pick": labels.pick, ".drop": labels.drop, ".change": labels.change, ".error": labels.unreadable,
      ".rotate .name": labels.rotate, ".zoom .name": labels.zoom, ".reset": labels.reset,
    };
    for (const [selector, text] of Object.entries(texts)) this.#$(selector).textContent = text;
    const names = {
      ".left": labels.left, ".right": labels.right, ".angle": labels.rotate, ".number": labels.degrees,
      ".frame": labels.crop, ".point": labels.focus,
    };
    for (const [selector, name] of Object.entries(names)) this.#$(selector).setAttribute("aria-label", name);
    for (const selector of [".left", ".right"]) this.#$(selector).title = this.#$(selector).ariaLabel ?? "";
    this.#draw();
  }

  #draw() {
    const image = this.#image;
    this.#$(".empty").hidden = image !== null;
    this.#$(".empty").classList.toggle("loading", this.#loading);
    this.#$(".editor").hidden = image === null;
    this.#$<HTMLInputElement>("input[type=file]").accept = this.getAttribute("accept") ?? accept;
    this.#submit();
    if (!image) return;

    const state = this.#state;
    const area = straighten(image, state);
    const box = cropped(image, state, this.#aspect);
    const focus = focusIn(state, box);
    const whole = { ...area, x: 0, y: 0 };
    const percent = (value: number) => `${value * 100}%`;

    const [x, y] = [(box.x - box.width / 2) / area.width + 0.5, (box.y - box.height / 2) / area.height + 0.5];
    const view = this.#$(".view").style;
    const values = {
      "--ratio": String(area.width / area.height),
      "--x": percent(x), "--y": percent(y), "--w": percent(box.width / area.width), "--h": percent(box.height / area.height),
      "--px": percent(x + (focus.x * box.width) / area.width), "--py": percent(y + (focus.y * box.height) / area.height),
    };
    for (const [name, value] of Object.entries(values)) view.setProperty(name, value);
    const picture = this.#$<HTMLImageElement>(".picture img");
    Object.assign(picture.style, place(image, whole, state));

    const [crop, zoom, rotate, point] = [this.#has("crop"), this.#has("zoom"), this.#has("rotate"), this.#has("focus")];
    const smaller = area.width - box.width > 0.5 || area.height - box.height > 0.5;
    const frame = this.#$(".frame");
    this.#$(".shade").hidden = !smaller;
    // Aunque no se pueda recortar, el marco recoge los clics del punto.
    frame.style.boxShadow = crop || smaller ? "" : "none";
    frame.classList.toggle("moves", smaller && (crop || zoom || this.#aspect !== undefined));
    frame.tabIndex = crop || (smaller && frame.classList.contains("moves")) ? 0 : -1;
    for (const handle of this.shadowRoot!.querySelectorAll<HTMLElement>(".handle")) {
      const corner = handle.dataset.x !== "0" && handle.dataset.y !== "0";
      handle.hidden = !crop || (this.#aspect !== undefined && !corner);
    }
    this.#$(".point").hidden = !point;

    this.#$(".rotate").hidden = !rotate;
    this.#$<HTMLInputElement>(".angle").value = String(state.angle);
    const number = this.#$<HTMLInputElement>(".number");
    // Mientras se escribe no se toca: «-» o «2.» todavía no son un número.
    if (this.shadowRoot!.activeElement !== number) number.value = String(Number(state.angle.toFixed(1)));
    this.#$(".zoom").hidden = !zoom;
    this.#$<HTMLInputElement>(".zoom input").value = String(fit(box.width / box.height, area).width / box.width);
    const keeps = this.#$(".keeps");
    keeps.hidden = !crop && !zoom;
    keeps.textContent = this.labels.keeps(Math.round(box.width), Math.round(box.height));
    this.#$<HTMLButtonElement>(".reset").disabled = !state.turns && !state.angle && !state.crop && !state.focus;
    this.#$(".reset").hidden = !crop && !zoom && !rotate && !point;
    this.#$(".change").hidden = !this.#picked;

    const previews = this.previews;
    const list = this.#$(".previews");
    list.hidden = !previews.length;
    while (list.children.length > previews.length) list.lastElementChild!.remove();
    previews.forEach((size, index) => {
      let figure = list.children[index] as HTMLElement | undefined;
      if (!figure) {
        figure = document.createElement("figure");
        figure.innerHTML = `<div class="cut" part="preview"><img alt=""></div><figcaption part="caption"></figcaption>`;
        list.append(figure);
      }
      figure.style.setProperty("--ratio", String(size.width / size.height));
      const result = cut(box, size, focus);
      const thumb = figure.querySelector("img")!;
      if (thumb.src !== picture.src) thumb.src = picture.src;
      Object.assign(thumb.style, place(image, result, state));
      const real = output(result, size);
      const pixels = document.createElement("span");
      pixels.textContent = `${real.width} × ${real.height}`;
      figure.querySelector("figcaption")!.replaceChildren(...(size.label ? [size.label, " "] : []), pixels);
    });
  }

  /** En un formulario viajan el archivo, con el nombre del componente, y los retoques, con `-edit` detrás. */
  #submit() {
    if (!this.#internals?.setFormValue) return;
    const name = this.getAttribute("name");
    if (!name || (!this.#file && !this.#image)) return this.#internals.setFormValue(null);
    const data = new FormData();
    if (this.#file) data.append(name, this.#file);
    data.append(`${name}-edit`, JSON.stringify(this.edit));
    this.#internals.setFormValue(data);
  }

  #listen() {
    const input = this.#$<HTMLInputElement>("input[type=file]");
    const pick = () => input.click();
    this.#$(".pick").addEventListener("click", pick);
    this.#$(".change").addEventListener("click", pick);
    input.addEventListener("change", () => {
      this.#pick(input.files?.[0]);
      input.value = "";
    });

    const root = this.shadowRoot!;
    // Fuera solo sale el `change` del componente, no los de sus controles.
    for (const name of ["input", "change"]) root.addEventListener(name, (event) => event.stopPropagation());

    const empty = this.#$(".empty");
    for (const name of ["dragenter", "dragover"]) {
      empty.addEventListener(name, (event) => {
        event.preventDefault();
        empty.classList.add("over");
      });
    }
    empty.addEventListener("dragleave", (event) => {
      if (!empty.contains(event.relatedTarget as Node | null)) empty.classList.remove("over");
    });
    empty.addEventListener("drop", (event) => {
      event.preventDefault();
      empty.classList.remove("over");
      this.#pick(event.dataTransfer?.files[0]);
    });

    const rotate = (value: string) => {
      if (value.trim() && Number.isFinite(Number(value))) this.#set({ ...this.#state, angle: clamp(Number(value), -45, 45) });
    };
    const angle = this.#$<HTMLInputElement>(".angle");
    const number = this.#$<HTMLInputElement>(".number");
    angle.addEventListener("input", () => rotate(angle.value));
    number.addEventListener("input", () => rotate(number.value));
    number.addEventListener("blur", () => this.#draw());
    this.#$(".left").addEventListener("click", () => this.#set(turn(this.#state, -1)));
    this.#$(".right").addEventListener("click", () => this.#set(turn(this.#state, 1)));
    this.#$(".reset").addEventListener("click", () => {
      this.reset();
      // El botón se apaga y perdería el foco.
      this.#$(".reset").closest<HTMLElement>(".controls")!.querySelector<HTMLElement>("input:not([hidden])")?.focus({ preventScroll: true });
    });
    const zoom = this.#$<HTMLInputElement>(".zoom input");
    zoom.addEventListener("input", () => {
      const { box, area } = this.#now();
      const { width, height } = fit(box.width / box.height, area);
      this.#crop({ ...box, width: width / Number(zoom.value), height: height / Number(zoom.value) });
    });

    this.#drag();
    this.#keys();
  }

  #now() {
    const image = this.#image!;
    return { area: straighten(image, this.#state), box: cropped(image, this.#state, this.#aspect) };
  }

  #crop(box: Box) {
    this.#set(withCrop(this.#image!, this.#state, inside(box, this.#now().area)));
  }

  #focus(at: Point) {
    this.#set(withFocus(this.#state, this.#now().box, at));
  }

  #drag() {
    const view = this.#$(".view");
    const point = this.#$(".point");
    let from: { x: number; y: number; box: Box; focus: Point; handle: [number, number] | null; point: boolean; moved: boolean } | null = null;

    view.addEventListener("pointerdown", (event) => {
      if (event.button !== 0 || !event.isPrimary || !this.#image) return;
      const target = event.target as HTMLElement;
      const { box } = this.#now();
      from = {
        x: event.clientX, y: event.clientY, box, focus: focusIn(this.#state, box), moved: false, point: target === point,
        handle: target.classList.contains("handle") ? [Number(target.dataset.x), Number(target.dataset.y)] : null,
      };
      view.setPointerCapture(event.pointerId);
      if (target === point) point.focus({ preventScroll: true });
    });
    view.addEventListener("pointermove", (event) => {
      if (!from) return;
      const { area } = this.#now();
      const scale = area.width / view.getBoundingClientRect().width;
      const [dx, dy] = [(event.clientX - from.x) * scale, (event.clientY - from.y) * scale];
      // Un clic con algo de temblor sigue siendo un clic.
      if (!from.moved && Math.hypot(event.clientX - from.x, event.clientY - from.y) < 4) return;
      from.moved = true;
      const { box, focus, handle } = from;
      if (from.point) this.#focus({ x: focus.x + dx / box.width, y: focus.y + dy / box.height });
      else if (handle) this.#resize(box, handle, dx, dy);
      else if (this.#$(".frame").classList.contains("moves")) this.#crop({ ...box, x: box.x + dx, y: box.y + dy });
    });
    view.addEventListener("pointerup", (event) => {
      const start = from;
      from = null;
      if (!start || start.moved || start.point || start.handle || !this.#has("focus")) return;
      const { area, box } = this.#now();
      const rect = view.getBoundingClientRect();
      const x = ((event.clientX - rect.left) / rect.width - 0.5) * area.width;
      const y = ((event.clientY - rect.top) / rect.height - 0.5) * area.height;
      this.#focus({ x: (x - box.x) / box.width + 0.5, y: (y - box.y) / box.height + 0.5 });
    });
    view.addEventListener("pointercancel", () => { from = null; });
  }

  /** Mueve un lado o una esquina de box; lo de enfrente no se mueve. */
  #resize(box: Box, [hx, hy]: [number, number], dx: number, dy: number) {
    const { area } = this.#now();
    const aspect = this.#aspect;
    // Hasta dónde puede crecer sin salirse de la foto.
    const maxWidth = hx ? area.width / 2 - hx * (box.x - (hx * box.width) / 2) : box.width;
    const maxHeight = hy ? area.height / 2 - hy * (box.y - (hy * box.height) / 2) : box.height;
    let width = clamp(box.width + hx * dx, area.width * minCrop, maxWidth);
    let height = clamp(box.height + hy * dy, area.height * minCrop, maxHeight);
    if (aspect) {
      const wanted = Math.max(box.width + hx * dx, (box.height + hy * dy) * aspect);
      width = clamp(wanted, area.width * minCrop, Math.min(maxWidth, maxHeight * aspect));
      height = width / aspect;
    }
    this.#crop({ width, height, x: box.x + (hx * (width - box.width)) / 2, y: box.y + (hy * (height - box.height)) / 2 });
  }

  #keys() {
    const arrows: Record<string, [number, number]> = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, -1], ArrowDown: [0, 1] };
    this.#$(".point").addEventListener("keydown", (event) => {
      const by = arrows[event.key];
      if (!by) return;
      event.preventDefault();
      const step = event.shiftKey ? 0.1 : 0.01;
      const { x, y } = focusIn(this.#state, this.#now().box);
      this.#focus({ x: x + by[0] * step, y: y + by[1] * step });
    });
    this.#$(".frame").addEventListener("keydown", (event) => {
      const by = arrows[event.key];
      if (!by) return;
      event.preventDefault();
      const { box, area } = this.#now();
      const [dx, dy] = [by[0] * area.width * 0.01, by[1] * area.height * 0.01];
      if (!event.shiftKey) return this.#crop({ ...box, x: box.x + dx, y: box.y + dy });
      if (!this.#has("crop")) return;
      const aspect = this.#aspect;
      const width = clamp(box.width + (aspect ? dx + dy * aspect : dx), area.width * minCrop, area.width);
      this.#crop({ ...box, width, height: aspect ? width / aspect : clamp(box.height + dy, area.height * minCrop, area.height) });
    });
  }
}

export interface EditImageOptions {
  /** La imagen. Sin ella, se elige dentro de la ventana. */
  file?: File | Blob;
  /** Una dirección, para ajustar una imagen que ya está en la web. */
  src?: string;
  /** Retoques de los que partir. */
  edit?: Edit;
  /** Lo que se puede hacer. Sin indicarlo, todo. */
  tools?: EditorTool[];
  previews?: EditorPreview[];
  /** Proporción obligatoria del recorte: `1`, `"16/9"`… */
  aspect?: number | string;
  accept?: string;
  lang?: string;
  labels?: Partial<EditorLabels>;
  /** Clase que se pone a `<manysize-dialog>`, para darle estilo. */
  className?: string;
}

/** La ventana de editImage. */
export class ManysizeDialog extends Base {
  constructor() {
    super();
    this.attachShadow({ mode: "open" }).innerHTML = `
<style>${dialogStyle}</style>
<dialog part="dialog" aria-labelledby="title">
  <h2 id="title" part="title"></h2>
  <div class="body"><manysize-editor exportparts="${parts}"></manysize-editor></div>
  <div class="footer" part="footer">
    <button type="button" class="button cancel" part="button cancel"></button>
    <button type="button" class="button confirm" part="button confirm" disabled></button>
  </div>
</dialog>`;
  }

  /** Abre la ventana. Da `null` si se cierra sin aceptar. */
  open({ file, src, edit, tools, previews, aspect, accept: types, lang, labels }: EditImageOptions = {}): Promise<EditorValue | null> {
    const $ = <T extends HTMLElement>(selector: string) => this.shadowRoot!.querySelector<T>(selector)!;
    const dialog = $<HTMLDialogElement>("dialog");
    const editor = $<ManysizeEditor>("manysize-editor");
    const confirm = $<HTMLButtonElement>(".confirm");
    editor.lang = lang ?? (this.closest("[lang]") ?? document.documentElement).getAttribute("lang") ?? "";
    if (labels) editor.labels = labels;
    if (tools) editor.setAttribute("tools", tools.join(" "));
    if (aspect) editor.setAttribute("aspect", String(aspect));
    if (types) editor.setAttribute("accept", types);
    if (previews) editor.previews = previews;
    $("h2").textContent = editor.labels.title;
    $(".cancel").textContent = editor.labels.cancel;
    confirm.textContent = editor.labels.confirm;

    return new Promise((resolve) => {
      const finish = (value: EditorValue | null) => {
        dialog.close();
        resolve(value);
      };
      editor.addEventListener("load", () => { confirm.disabled = false; });
      editor.addEventListener("error", () => { confirm.disabled = true; });
      confirm.addEventListener("click", () => finish({ file: editor.file, edit: editor.edit }));
      $(".cancel").addEventListener("click", () => finish(null));
      // Al cerrarla con Escape.
      dialog.addEventListener("close", () => resolve(null));
      if (edit) editor.edit = edit;
      if (file) editor.file = file;
      else if (src) editor.setAttribute("src", src);
      dialog.showModal();
    });
  }
}

/**
 * Abre el editor en una ventana y espera a que se acepte o se cancele.
 *
 *     const result = await editImage({ file, tools: ["crop"], aspect: 1 });
 *     if (result) enviar(result.file, result.edit);
 */
export async function editImage(options: EditImageOptions = {}): Promise<EditorValue | null> {
  const dialog = document.createElement("manysize-dialog");
  if (options.className) dialog.className = options.className;
  document.body.append(dialog);
  try {
    return await dialog.open(options);
  } finally {
    dialog.remove();
  }
}

declare global {
  interface HTMLElementTagNameMap {
    "manysize-editor": ManysizeEditor;
    "manysize-dialog": ManysizeDialog;
  }
}

if (globalThis.customElements) {
  if (!customElements.get("manysize-editor")) customElements.define("manysize-editor", ManysizeEditor);
  if (!customElements.get("manysize-dialog")) customElements.define("manysize-dialog", ManysizeDialog);
}
