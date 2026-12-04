import tailwindcss from "@tailwindcss/vite";
import { defineConfig } from "vite";

export default defineConfig({
  base: "./",
  // The linked kit has its own dev install. Share the app React instance.
  resolve: { dedupe: ["react", "react-dom"] },
  plugins: [tailwindcss()],
  oxc: { jsx: { runtime: "automatic" } },
  build: { assetsInlineLimit: 0 },
});
