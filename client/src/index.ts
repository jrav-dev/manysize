/** Uno de los tamaños de una imagen. */
export interface ImageSize {
  /** Dirección para enseñarla. Lleva una versión que cambia si cambia la imagen. */
  url: string;
  width: number;
  height: number;
  bytes: number;
  format: "webp" | "avif" | "jpeg" | "png";
}

/** Colores principales, en `#rrggbb`, o `null` si la imagen no tiene ninguno así. */
export interface ImageColors {
  dominant: string | null;
  vibrant: string | null;
  darkVibrant: string | null;
  lightVibrant: string | null;
  muted: string | null;
  darkMuted: string | null;
  lightMuted: string | null;
}

export interface Image {
  id: string;
  type: string;
  /** Medidas de la imagen subida. Al regenerar, las del original guardado, que puede ser una copia reducida. */
  width: number;
  height: number;
  animated: boolean;
  colors: ImageColors;
  /** Los tamaños, por el nombre que tienen en la configuración. */
  sizes: Record<string, ImageSize>;
}

/**
 * Retoques. Primero se gira y después se recorta. Las medidas van de 0 a 1, no
 * en píxeles. El original no cambia.
 */
export interface Edit {
  /**
   * Grados, en el sentido de las agujas del reloj. Sin `crop`, se recorta lo
   * justo para que no queden esquinas vacías.
   */
  rotate?: number;
  /** La parte que se queda, medida sobre la imagen ya girada. */
  crop?: { x: number; y: number; width: number; height: number };
  /** El punto que no se debe perder en los tamaños que recortan. Por defecto, el centro. */
  focus?: { x: number; y: number };
}

export interface ManysizeOptions {
  /** Dirección de Manysize desde tu servidor, por ejemplo `http://manysize:8080`. */
  url: string;
  apiKey: string;
  /** Lo que se espera por cada petición, en milisegundos. Un minuto por defecto. */
  timeoutMs?: number;
}

export interface RequestOptions {
  /** Para cancelar la petición. */
  signal?: AbortSignal;
}

export interface UploadOptions extends RequestOptions {
  edit?: Edit;
}

export interface RegenerateOptions extends RequestOptions {
  /** Sustituye a los retoques que tenía; `{}` los quita. Si no se pasa, se mantienen. */
  edit?: Edit;
}

/** Manysize ha respondido con un error. */
export class ManysizeError extends Error {
  override readonly name = "ManysizeError";
  /** Estado HTTP. */
  readonly status: number;
  /**
   * Código fijo: `file_too_large`, `unsupported_format`, `not_found`… Si quien
   * responde no es Manysize (un proxy, por ejemplo), `unexpected_response`.
   */
  readonly code: string;

  constructor(status: number, code: string, message: string) {
    super(message);
    this.status = status;
    this.code = code;
  }
}

/**
 * Cliente de Manysize. Solo para el servidor: con la clave se puede subir y
 * borrar, así que no debe llegar al navegador.
 */
export class Manysize {
  readonly #url: string;
  readonly #apiKey: string;
  readonly #timeoutMs: number;

  constructor({ url, apiKey, timeoutMs = 60_000 }: ManysizeOptions) {
    if (!URL.canParse(url)) throw new TypeError("Manysize: `url` no es una dirección válida");
    if (!apiKey) throw new TypeError("Manysize: falta `apiKey`");
    this.#url = url.replace(/\/+$/, "");
    this.#apiKey = apiKey;
    this.#timeoutMs = timeoutMs;
  }

  /** Sube una imagen y crea sus tamaños. */
  async upload(type: string, file: Blob | Uint8Array<ArrayBuffer> | ArrayBuffer, options?: UploadOptions): Promise<Image> {
    const form = new FormData();
    if (options?.edit) form.set("edit", JSON.stringify(options.edit));
    form.set("file", file instanceof Blob ? file : new Blob([file]), "file");
    return this.#image(await this.#request("POST", [type], options, form));
  }

  /**
   * Rehace los tamaños con la configuración actual de Manysize. Si guardas las
   * direcciones, cámbialas por las que devuelve. Si no se guardó el original,
   * falla con `no_original`.
   */
  async regenerate(type: string, id: string, options?: RegenerateOptions): Promise<Image> {
    return this.#image(await this.#request("POST", [type, id, "regenerate"], options, options?.edit && JSON.stringify(options.edit)));
  }

  /** Borra una imagen con todos sus tamaños. Si no existe, falla con `not_found`. */
  async delete(type: string, id: string, options?: RequestOptions): Promise<void> {
    await this.#request("DELETE", [type, id], options);
  }

  async #request(method: string, path: string[], options?: RequestOptions, body?: FormData | string): Promise<Response> {
    // Con una parte vacía, «.» o «..», la petición acabaría en otra ruta.
    if (path.some((part) => /^\.{0,2}$/.test(part))) {
      throw new TypeError("Manysize: el tipo o el id no son válidos");
    }
    const timeout = AbortSignal.timeout(this.#timeoutMs);
    const response = await fetch(`${this.#url}/images/${path.map(encodeURIComponent).join("/")}`, {
      method,
      headers: {
        "X-API-Key": this.#apiKey,
        ...(typeof body === "string" && { "Content-Type": "application/json" }),
      },
      // La clave no debe seguir una redirección hasta otro sitio.
      redirect: "error",
      signal: options?.signal ? AbortSignal.any([options.signal, timeout]) : timeout,
      ...(body && { body }),
    });
    if (!response.ok) throw await toError(response);
    return response;
  }

  async #image(response: Response): Promise<Image> {
    const text = await response.text();
    try {
      return JSON.parse(text) as Image;
    } catch {
      throw unexpected(response);
    }
  }
}

async function toError(response: Response): Promise<ManysizeError> {
  const text = await response.text();
  try {
    const { code, message } = JSON.parse(text).error;
    if (typeof code === "string" && typeof message === "string") {
      return new ManysizeError(response.status, code, message);
    }
  } catch {
    // No es una respuesta de Manysize.
  }
  return unexpected(response);
}

function unexpected(response: Response): ManysizeError {
  return new ManysizeError(response.status, "unexpected_response", `Respuesta inesperada (${response.status}): puede que la dirección no sea la de Manysize.`);
}
