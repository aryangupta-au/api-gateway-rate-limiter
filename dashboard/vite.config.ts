import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// The dashboard talks to the Go gateway on :8080 during local development.
export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    proxy: {
      "/admin": "http://localhost:8080",
      "/healthz": "http://localhost:8080",
      "/readyz": "http://localhost:8080",
    },
  },
});
