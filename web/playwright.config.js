import { defineConfig } from '@playwright/test'
import { randomUUID } from 'node:crypto'
import { tmpdir } from 'node:os'
import { join } from 'node:path'

if (process.env.STARTER_E2E_ROLES === '1' || process.env.STARTER_E2E_KEYCLOAK_ISSUER) {
  process.env.STARTER_E2E_ACCESS_STATE ||= join(tmpdir(), `starter-access-${randomUUID()}.json`)
}

if (process.env.STARTER_E2E_PROVISIONING === '1') {
  process.env.STARTER_E2E_PROVISIONING_STATE ||= join(tmpdir(), `starter-provision-${randomUUID()}.json`)
}

export default defineConfig({
  testDir: './tests',
  testMatch: process.env.STARTER_E2E_ROLES === '1' ? '**/roles.spec.js' : process.env.STARTER_E2E_APPLICATION === '1' ? '**/application.spec.js' : process.env.STARTER_E2E_CUSTOMERS === '1' ? '**/customers.spec.js' : process.env.STARTER_E2E_PROVISIONING === '1' ? '**/provisioning.spec.js' : process.env.STARTER_E2E_ATTACHMENTS === '1' ? '**/attachments.spec.js' : process.env.STARTER_E2E_MEMBERS === '1' ? '**/members.spec.js' : process.env.STARTER_E2E_ADMIN_BOUNDARY === '1' ? '**/admin-boundary.spec.js' : process.env.STARTER_E2E_MODULE === 'workorders' ? '**/generated.spec.js' : process.env.STARTER_E2E_KEYCLOAK_ISSUER ? '**/oidc.spec.js' : '**/starter.spec.js',
  fullyParallel: false,
  workers: 1,
  use: {
    baseURL: `http://127.0.0.1:${process.env.STARTER_E2E_WEB_PORT || 18080}`,
    headless: true,
    launchOptions: process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE
      ? { executablePath: process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE } : {},
    trace: 'retain-on-failure'
  },
  webServer: [
    { command: 'cd ../server && go run -tags=starter_e2e ./internal/starter/e2e', url: 'http://127.0.0.1:18888/health', timeout: 180000 },
    { command: `corepack pnpm exec vite --host 127.0.0.1 --port ${process.env.STARTER_E2E_WEB_PORT || 18080} --strictPort --mode test`, url: `http://127.0.0.1:${process.env.STARTER_E2E_WEB_PORT || 18080}`, timeout: 60000 }
  ]
})
