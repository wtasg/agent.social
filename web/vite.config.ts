import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";

// Dev server proxies /api to the Go API (container name in compose,
// localhost when developing outside docker).
const apiTarget = process.env.API_TARGET ?? "http://localhost:11080";

export default defineConfig({
  plugins: [react(), tailwindcss()],
  server: {
    port: 11081,
    host: true,
    proxy: {
      "/api": apiTarget,
    },
  },
  preview: {
    port: 11081,
    host: true,
  },
});
