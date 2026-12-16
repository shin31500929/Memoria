import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

// https://vite.dev/config/
export default defineConfig({
  plugins: [react()],
  server: {
    // 開発時はAPIをGoサーバーへ転送し、本番と同じく同一オリジンで動かす（Cookie・CORSの差をなくす）。
    proxy: {
      "/api": "http://localhost:8080",
    },
  },
});
