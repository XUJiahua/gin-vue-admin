import { defineConfig } from '@playwright/test'
export default defineConfig({ testDir: './tests', testMatch: '**/fresh-application.spec.js', workers: 1, fullyParallel: false,
  use: { baseURL: process.env.STARTER_FRESH_URL, headless: true, trace: 'retain-on-failure' } })
