import { defineConfig } from "vite";
import { svelte } from "@sveltejs/vite-plugin-svelte";

export default defineConfig(({ mode }) => {
  const fixture = mode === "packaged";
  return {
    plugins: [svelte()],
    publicDir: false,
    build: {
      target: "es2022",
      outDir: fixture ? "packaged" : "../cmd/grove-desktop/assets",
      emptyOutDir: false,
      rolldownOptions: {
        input: fixture ? "../tests/packaged/actions.ts" : "src/main.ts",
        preserveEntrySignatures: "strict",
        external: ["/wails/runtime.js"],
        output: {
          entryFileNames: "app.js",
        },
      },
    },
  };
});
