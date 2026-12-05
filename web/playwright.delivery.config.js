import { defineConfig } from '@playwright/test'
export default defineConfig({
  testDir: './tests', testMatch: '**/delivery.spec.js', workers: 1, fullyParallel: false,
  use: { baseURL: process.env.STARTER_DELIVERY_URL || 'http://127.0.0.1:18081', headless: true, trace: 'retain-on-failure' }
})
