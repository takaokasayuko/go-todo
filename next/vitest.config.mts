import { defineConfig } from "vitest/config";
import react from "@vitejs/plugin-react";

export default defineConfig({
  plugins: [react()],
  resolve: { tsconfigPaths: true }, // Vite 標準の機能で @/ を解決する
  test: {
    environment: "jsdom",
    setupFiles: ["./vitest.setup.ts"],
  },
});
