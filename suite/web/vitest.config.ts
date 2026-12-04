// Controls tests run in a DOM with reduced motion. The Vite build test
// uses Node; neither needs a server.
import { defineConfig } from "vitest/config";

export default defineConfig({
  test: {
    environment: "happy-dom",
    environmentOptions: {
      happyDOM: { settings: { device: { prefersReducedMotion: "reduce" } } },
    },
    include: ["test/**/*.test.ts", "test/**/*.test.tsx"],
  },
});
