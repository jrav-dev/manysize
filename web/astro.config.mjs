import starlight from "@astrojs/starlight";
import { defineConfig } from "astro/config";

export default defineConfig({
  site: "https://manysize.vercel.app",
  trailingSlash: "ignore",
  devToolbar: { enabled: false },
  // El editor de la portada está en ../client.
  vite: { server: { fs: { allow: [".", "../client"] } } },
  integrations: [
    starlight({
      title: "Manysize",
      description: "Una imagen, todos sus tamaños.",
      logo: { light: "./src/assets/manysize-claro.svg", dark: "./src/assets/manysize-oscuro.svg", alt: "Manysize", replacesTitle: true },
      favicon: "/favicon.svg",
      locales: { root: { label: "Español", lang: "es" } },
      social: [{ icon: "github", label: "GitHub", href: "https://github.com/jrav-dev/manysize" }],
      editLink: { baseUrl: "https://github.com/jrav-dev/manysize/edit/main/web/" },
      customCss: ["@fontsource-variable/outfit", "@fontsource/commit-mono", "./src/styles/docs.css"],
      components: { ThemeSelect: "./src/components/ThemeButton.astro" },
      head: [
        { tag: "meta", attrs: { name: "theme-color", content: "#fde0d2" } },
        { tag: "meta", attrs: { property: "og:image", content: "https://manysize.vercel.app/og.png" } },
      ],
      expressiveCode: {
        themes: ["vesper"],
        styleOverrides: { codeBackground: "var(--code)", borderColor: "transparent", borderRadius: "0.9rem", codeFontSize: "0.875rem", frames: { shadowColor: "transparent", editorTabBarBackground: "var(--code)", editorActiveTabBackground: "var(--code)", editorActiveTabIndicatorTopColor: "#ea7446", editorTabBarBorderBottomColor: "#ffffff1f", terminalBackground: "var(--code)", terminalTitlebarBackground: "var(--code)", terminalTitlebarBorderBottomColor: "#ffffff1f" } },
      },
      sidebar: [
        { label: "Empezar", items: [
          { label: "Qué es Manysize", link: "/docs/" },
          "docs/empezar/instalacion",
          "docs/empezar/primera-imagen",
        ] },
        { label: "Guías", items: [
          "docs/guias/elegir-tamanos",
          "docs/guias/girar-y-recortar",
          "docs/guias/editor",
          "docs/guias/en-tu-codigo",
          "docs/guias/el-original",
          "docs/guias/cambiar-tamanos",
          "docs/guias/almacenamiento",
          "docs/guias/en-un-servidor",
        ] },
        { label: "Referencia", items: [
          "docs/referencia/configuracion",
          "docs/referencia/variables",
          "docs/referencia/api",
          "docs/referencia/errores",
        ] },
      ],
    }),
  ],
});
