/** Los textos del editor. */
export interface EditorLabels {
  pick: string;
  drop: string;
  change: string;
  unreadable: string;
  rotate: string;
  degrees: string;
  left: string;
  right: string;
  zoom: string;
  reset: string;
  /** Recibe el ancho y el alto en píxeles. */
  keeps: (width: number, height: number) => string;
  crop: string;
  focus: string;
  title: string;
  cancel: string;
  confirm: string;
}

const es: EditorLabels = {
  pick: "Elige una imagen",
  drop: "o arrástrala aquí",
  change: "Cambiar imagen",
  unreadable: "Este navegador no puede enseñar la imagen, así que no se puede ajustar.",
  rotate: "Girar",
  degrees: "Grados",
  left: "Girar un cuarto a la izquierda",
  right: "Girar un cuarto a la derecha",
  zoom: "Acercar",
  reset: "Quitar los cambios",
  keeps: (width, height) => `Se queda con ${width} × ${height} px`,
  crop: "Recorte. Muévelo con las flechas y cambia su tamaño con mayúsculas y las flechas",
  focus: "Lo importante. Muévelo con las flechas",
  title: "Ajustar la imagen",
  cancel: "Cancelar",
  confirm: "Usar la imagen",
};

const en: EditorLabels = {
  pick: "Choose an image",
  drop: "or drop it here",
  change: "Change image",
  unreadable: "This browser can't show the image, so it can't be adjusted.",
  rotate: "Rotate",
  degrees: "Degrees",
  left: "Rotate a quarter turn left",
  right: "Rotate a quarter turn right",
  zoom: "Zoom",
  reset: "Undo changes",
  keeps: (width, height) => `Keeps ${width} × ${height} px`,
  crop: "Crop. Move it with the arrow keys and resize it with Shift and the arrow keys",
  focus: "Focal point. Move it with the arrow keys",
  title: "Adjust the image",
  cancel: "Cancel",
  confirm: "Use image",
};

/** Español si la página no dice su idioma, y si no es ninguno de los dos, inglés. */
export const labelsFor = (lang: string): EditorLabels => (/^(es\b|$)/i.test(lang) ? es : en);
