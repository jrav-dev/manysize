import data from "./data/demo.json";

export type Kind = keyof typeof data;
export const names = ["small", "medium", "large"] as const;
type Sizes = Record<(typeof names)[number], { width: number; format: string }>;

export const kinds: Record<Kind, { label: string; alt: string }> = {
  photo: { label: "Foto", alt: "Una barca en un lago al amanecer, con montañas al fondo" },
  avatar: { label: "Avatar", alt: "Una gata con jersey amarillo" },
  cover: { label: "Portada", alt: "Portada de un libro llamado Azoteas, con una ciudad de noche" },
};

const webp = (small: number, medium: number, large: number): Sizes => ({
  small: { width: small, format: "webp" },
  medium: { width: medium, format: "webp" },
  large: { width: large, format: "webp" },
});

export const start: Record<Kind, Sizes> = {
  photo: webp(480, 1200, 2000),
  avatar: webp(160, 400, 640),
  cover: webp(240, 600, 1200),
};

/** Qué parte del escenario ocupa un ancho, en %. El mayor que se puede elegir lo llena. */
export const scale = (kind: Kind, width: number) => (width / Math.max(...data[kind].widths)) * 100;

/** Los colores de la imagen, sin repetir los que cumplen dos papeles. */
export const palette = (kind: Kind) =>
  Object.entries(data[kind].colors).filter(([, value], i, all) => all.findIndex((other) => other[1] === value) === i);

export const pixels = (width: number, height: number) => `${width} × ${height} px`;

export function weight(bytes: number) {
  const [value, unit] = bytes >= 1e6 ? [bytes / 1e6, "MB"] : [bytes / 1e3, "KB"];
  return `${value.toLocaleString("es", { maximumFractionDigits: value < 10 ? 1 : 0 })} ${unit}`;
}
