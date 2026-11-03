import { defineConfig } from '@playwright/test'
import { randomBytes } from 'node:crypto'
import { existsSync } from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const root = fileURLToPath(new URL('../', import.meta.url))
const localGo = path.join(process.env.LOCALAPPDATA ?? '', 'CodexRouter/toolchains/go/bin/go.exe')
const go = process.env.GO_EXE ?? (existsSync(localGo) ? localGo : 'go')
process.env.CODEXROUTER_E2E_TOKEN ??= randomBytes(32).toString('hex')

export default defineConfig({
  testDir: './e2e',
  testMatch: '**/integration.spec.ts',
  fullyParallel: false,
  workers: 1,
  timeout: 45000,
  reporter: 'list',
  use: { baseURL: 'http://127.0.0.1:18788', browserName: 'chromium', trace: 'off' },
  webServer: {
    command: `"${go}" test -count=1 -run "^TestBrowserFixtureServer$" -timeout 120s ./internal/router`,
    cwd: root,
    url: 'http://127.0.0.1:18788/healthz',
    reuseExistingServer: false,
    timeout: 45000,
    env: { CODEXROUTER_E2E_TOKEN: process.env.CODEXROUTER_E2E_TOKEN },
  },
  outputDir: './test-results-integration',
})
