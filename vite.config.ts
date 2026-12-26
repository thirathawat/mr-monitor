import react from '@vitejs/plugin-react';
import { defineConfig } from 'vitest/config';

// The server reads PORT too and has the same default.
const serverPort = process.env.PORT || '8080';

export default defineConfig({
  plugins: [react()],
  resolve: { tsconfigPaths: true },
  server: {
    proxy: {
      '/api': { target: `http://127.0.0.1:${serverPort}` },
    },
  },
  test: {
    environment: 'jsdom',
    include: ['src/**/index.spec.{ts,tsx}'],
    setupFiles: ['src/testUtils/setup.ts'],
    mockReset: true,
    restoreMocks: true,
    unstubGlobals: true,
    unstubEnvs: true,
  },
});
