import { defineConfig } from '@playwright/test'

export default defineConfig({
  testDir: './tests',
  fullyParallel: false,
  workers: 1,
  use: {
    baseURL: 'http://127.0.0.1:18080',
    headless: true,
    launchOptions: process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE
      ? { executablePath: process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE } : {},
    trace: 'retain-on-failure'
  },
  webServer: [
    { command: 'cd ../server && go run -tags=starter_e2e ./internal/starter/e2e', url: 'http://127.0.0.1:18888/health', timeout: 120000 },
    { command: 'npx vite --host 127.0.0.1 --port 18080 --mode test', url: 'http://127.0.0.1:18080', timeout: 60000 }
  ]
})
