import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';

// The Go server answers /api. Start it with `go run ./cmd/server` in package/backend,
// or point MAPLE_API at another address.
const api = process.env.MAPLE_API ?? 'http://127.0.0.1:6543';

export default defineConfig({
  plugins: [react()],
  server: {
    proxy: { '/api': { target: api, changeOrigin: true } },
  },
  preview: {
    proxy: { '/api': { target: api, changeOrigin: true } },
  },
  build: {
    outDir: 'dist',
    assetsInlineLimit: 0,
    chunkSizeWarningLimit: 700,
  },
  test: {
    environment: 'node',
    include: ['src/**/*.test.js'],
  },
});
