import { defineConfig, type Plugin } from "vite";
import { writeFileSync } from "node:fs";
import { resolve } from "node:path";
import { iconSvg, isIconName } from "./src/ui/icons.ts";

const FRONTEND_PORT = Number(process.env.FORMLEDGER_UI_PORT ?? 5340);
const BACKEND = `http://127.0.0.1:${Number(process.env.FORMLEDGER_SERVER_PORT ?? 8340)}`;

const toBackend = {
  target: BACKEND,
  changeOrigin: true,
  configure: (proxy: { on(event: "proxyReq", fn: (req: { getHeader(name: string): unknown; setHeader(name: string, value: string): void }) => void): void }) => {
    proxy.on("proxyReq", (req) => {
      if (req.getHeader("origin")) req.setHeader("origin", BACKEND);
    });
  },
};

const keepDistPlaceholder: Plugin = {
  name: "formledger-keep-dist-placeholder",
  apply: "build",
  closeBundle() {
    writeFileSync(resolve(import.meta.dirname, "dist/.gitkeep"), "");
  },
};

const inlineIcons: Plugin = {
  name: "formledger-inline-icons",
  transformIndexHtml(html) {
    return html.replace(/<i data-icon="([a-z-]+)"(?: class="([^"]*)")?><\/i>/g, (tag, name: string, cls?: string) => {
      if (!isIconName(name)) throw new Error(`index.html: unknown icon ${tag}`);
      return iconSvg(name, cls ?? "");
    });
  },
};

export default defineConfig({
  root: ".",
  publicDir: "public",
  plugins: [inlineIcons, keepDistPlaceholder],

  server: {
    port: FRONTEND_PORT,
    host: false,
    strictPort: true,
    proxy: {
      "/api": toBackend,
      "/desktop": toBackend,
    },
  },

  preview: {
    port: FRONTEND_PORT + 1,
    host: false,
    strictPort: true,
    proxy: {
      "/api": toBackend,
    },
  },

  build: {
    outDir: "dist",
    emptyOutDir: true,
    sourcemap: false,
    target: "es2022",
    assetsInlineLimit: 0,
  },
});
