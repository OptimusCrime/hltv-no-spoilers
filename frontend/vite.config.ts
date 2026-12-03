/// <reference types="vitest/config" />

import path from "node:path";
import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

export default defineConfig({
  // Relative asset paths: the build is served from a sub-path on GitHub Pages.
  base: "./",
  plugins: [react(), tailwindcss()],
  resolve: {
    alias: { "@": path.resolve(import.meta.dirname, "./src") },
  },
  server: {
    port: 3000,
    proxy: {
      // Talk to the Go API on :8182 without CORS in development.
      "/v1": { target: "http://localhost:8182", changeOrigin: true },
    },
  },
  test: {
    environment: "node",
  },
});
