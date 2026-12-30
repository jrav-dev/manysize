// Los colores del componente se cambian desde fuera con las variables --manysize-*.
const theme: string = `
:host {
  --accent: var(--manysize-accent, light-dark(#a83c17, #f6b89a));
  --accent-text: var(--manysize-accent-text, light-dark(#fff, #2b1a14));
  --surface: var(--manysize-surface, light-dark(#fff, #1c100c));
  --text: var(--manysize-text, light-dark(#2b1a14, #fbe9df));
  --muted: var(--manysize-muted, light-dark(#6d5046, #c9a798));
  --line: var(--manysize-line, light-dark(#dcc4b8, #5a3a2e));
  --stage: var(--manysize-stage, light-dark(#f4e9e3, #120a07));
  --radius: var(--manysize-radius, 0.75rem);
  font-family: var(--manysize-font, inherit);
  color: var(--text);
  line-height: 1.4;
}
:host([hidden]), [hidden] { display: none !important; }
*, *::before, *::after { box-sizing: border-box; }
button, input { font: inherit; color: inherit; margin: 0; }
button { cursor: pointer; }
:focus-visible { outline: 3px solid var(--accent); outline-offset: 2px; }
.button {
  min-height: 2.5rem; padding: 0.45rem 1rem; font-weight: 500;
  background: none; border: 1px solid var(--line); border-radius: var(--radius);
}
.button:hover:not(:disabled) { border-color: currentColor; }
.button:disabled { opacity: 0.45; cursor: default; }
`;

export const editorStyle: string = `${theme}
:host { display: block; container-type: inline-size; }
.empty {
  display: grid; place-content: center; justify-items: center; gap: 0.75rem;
  width: 100%; min-height: 14rem; padding: 1.5rem; text-align: center;
  border: 2px dashed var(--line); border-radius: var(--radius); color: var(--muted);
}
.empty.over { border-color: var(--accent); background: var(--stage); }
.empty.loading { border-color: transparent; }
.empty.loading > * { visibility: hidden; }
.empty .button { color: var(--text); }
.error { margin: 0; max-width: 34ch; }
.editor { display: grid; gap: 1.25rem; }

/* El hueco no cambia al girar: dentro, la foto se ajusta. */
.stage {
  aspect-ratio: var(--room, 1.5); max-height: var(--manysize-stage-height, 55dvh); width: 100%; padding: 0.75rem;
  container-type: size; display: grid; place-items: center; overflow: clip;
  background: var(--stage); border-radius: var(--radius);
}
.view { position: relative; width: min(100cqw, 100cqh * var(--ratio)); aspect-ratio: var(--ratio); user-select: none; -webkit-user-select: none; }
.picture, .cut { position: relative; overflow: clip; }
.picture { position: absolute; inset: 0; }
.picture img, .cut img { position: absolute; height: auto; max-width: none; pointer-events: none; }
.shade, .frame { position: absolute; left: var(--x); top: var(--y); width: var(--w); height: var(--h); }
.shade { box-shadow: 0 0 0 100vmax rgb(20 10 6 / 0.6); }
.frame { box-shadow: 0 0 0 1px #fff, 0 0 0 2px rgb(0 0 0 / 0.45); }
.frame.moves { cursor: move; touch-action: none; }
.frame.moves:active { cursor: grabbing; }

/* La zona que se toca es bastante más grande que la marca que se ve. */
.handle { position: absolute; width: 2.5rem; height: 2.5rem; translate: -50% -50%; touch-action: none; }
.handle::after {
  content: ""; position: absolute; inset: 0; margin: auto; width: 0.85rem; height: 0.85rem;
  background: #fff; border-radius: 50%; box-shadow: 0 0 0 1px rgb(0 0 0 / 0.45);
}
.handle[data-x="0"] { width: calc(100% - 2.5rem); height: 1.5rem; }
.handle[data-y="0"] { height: calc(100% - 2.5rem); width: 1.5rem; }
.handle[data-x="0"]::after { width: 1.5rem; height: 0.35rem; border-radius: 1rem; }
.handle[data-y="0"]::after { height: 1.5rem; width: 0.35rem; border-radius: 1rem; }

.point {
  position: absolute; left: var(--px); top: var(--py); width: 2.75rem; height: 2.75rem; translate: -50% -50%;
  padding: 0; border: 3px solid #fff; border-radius: 50%; cursor: grab; touch-action: none;
  background: radial-gradient(circle, #fff 0 0.13rem, #2b1a14 0.15rem 0.22rem, transparent 0.25rem);
  box-shadow: 0 0 0 2px #2b1a14, inset 0 0 0 2px #2b1a14;
}
.point:active { cursor: grabbing; }

.controls { display: grid; gap: 1rem; align-content: center; }
.control { display: grid; gap: 0.35rem; }
.row { display: flex; align-items: center; gap: 0.5rem; }
.name { font-weight: 500; }
.row input[type="range"] { flex: 1; min-width: 0; height: 2rem; accent-color: var(--accent); cursor: pointer; }
.number {
  width: 4.6rem; min-height: 2.25rem; padding: 0.2rem 0.4rem; text-align: right; font-variant-numeric: tabular-nums;
  background: none; border: 1px solid var(--line); border-radius: calc(var(--radius) * 0.7);
}
.icon { display: grid; place-items: center; flex: none; width: 2.5rem; padding: 0; }
.icon svg { width: 1.25rem; height: 1.25rem; fill: none; stroke: currentColor; stroke-width: 2; stroke-linecap: round; stroke-linejoin: round; }
.keeps { color: var(--muted); font-size: 0.9375em; font-variant-numeric: tabular-nums; }
.actions { display: flex; flex-wrap: wrap; gap: 0.5rem; }

.previews { display: flex; flex-wrap: wrap; align-items: start; gap: 1rem; }
.previews figure { margin: 0; flex: var(--ratio) 1 0; min-width: min(100%, 7rem, 11rem * var(--ratio)); max-width: calc(11rem * var(--ratio)); }
.cut { aspect-ratio: var(--ratio); border-radius: calc(var(--radius) * 0.7); background: var(--stage); }
figcaption { margin-top: 0.4rem; font-size: 0.9375em; font-weight: 500; }
figcaption span { color: var(--muted); font-weight: 400; font-variant-numeric: tabular-nums; white-space: nowrap; }

@container (min-width: 44rem) {
  .editor { grid-template-columns: minmax(0, 1.8fr) minmax(14rem, 1fr); gap: 1.5rem; }
  .previews { grid-column: 1 / -1; }
}
`;

export const dialogStyle: string = `${theme}
dialog {
  width: min(64rem, 100% - 2rem); max-width: none; max-height: calc(100dvh - 2rem); padding: 0; border: 0;
  color: var(--text); background: var(--surface); border-radius: calc(var(--radius) * 1.4); overflow: clip;
  box-shadow: 0 1.5rem 4rem rgb(20 10 6 / 0.35);
}
dialog[open] { display: flex; flex-direction: column; }
dialog::backdrop { background: rgb(20 10 6 / 0.6); }
h2 { margin: 0; padding: 1.1rem 1.5rem 0.9rem; font-size: 1.25rem; font-weight: 600; line-height: 1.2; }
.body { flex: 1; min-height: 0; padding: 0.25rem 1.5rem 1.5rem; overflow-y: auto; overscroll-behavior: contain; }
.footer { display: flex; justify-content: flex-end; gap: 0.6rem; padding: 0.9rem 1.5rem; border-top: 1px solid var(--line); }
.confirm { background: var(--accent); color: var(--accent-text); border-color: transparent; }
@media (max-width: 40rem) {
  dialog { width: 100%; height: 100dvh; max-height: none; margin: 0; border-radius: 0; }
  h2, .body, .footer { padding-inline: 1rem; }
  .footer { padding-bottom: max(0.9rem, env(safe-area-inset-bottom)); }
  .footer .button { flex: 1; }
}
`;
