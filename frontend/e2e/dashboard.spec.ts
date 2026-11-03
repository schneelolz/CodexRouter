import { test, expect } from '@playwright/test'
import type { Page } from '@playwright/test'
import type { Config, Route as UpstreamRoute, Sessions } from '../src/api/types.gen'

async function backend(page: Page) {
  const state = {
    failConfig: false,
    disconnected: false,
    version: '1.0',
    authenticated: true,
    configured: false,
    config: { version: 1, default_route: 'official', official_url: 'https://chatgpt.com/backend-api/codex', company_url: 'https://example.test/v1', connect_timeout_ms: 10000, header_timeout_ms: 30000, idle_timeout_ms: 120000, write_timeout_ms: 30000, max_concurrent: 16, upstreams_locked: true } as Config,
    sessions: { bindings: [{ id: 'isolated-official-session', route: 'official', created_at: '2026-11-03T12:30:00Z' }], pending: [{ id: 'isolated-pending-session', first_seen: '2026-11-03T12:35:00Z', reason: 'unknown_origin' }] } as Sessions,
  }
  await page.route('**/api/v1/**', async route => {
    const request = route.request()
    const path = new URL(request.url()).pathname.replace('/api/v1/', '')
    const method = request.method()
    const json = (body: unknown, status = 200) => route.fulfill({ status, contentType: 'application/json', body: JSON.stringify(body) })
    if (state.disconnected) return route.abort('connectionrefused')
    if (!state.authenticated) return json({ error: { code: 'UNAUTHORIZED', message: '管理会话失效。' } }, 401)
    if (path === 'auth/exchange' || path === 'auth/session') return json({ csrf_token: 'synthetic-csrf' })
    if (method !== 'GET' && request.headers()['x-csrf-token'] !== 'synthetic-csrf') return json({ error: { code: 'CSRF_INVALID', message: 'CSRF 校验失败。' } }, 403)
    if (path === 'capabilities') return json({ api_version: state.version, protocol_status: 'experimental', transports: ['http-sse'] })
    if (path === 'config') {
      if (method === 'PUT') {
        if (state.failConfig) return json({ error: { code: 'STORE_WRITE_FAILED', message: '保存失败：无法写入配置。请检查数据目录。' } }, 500)
        state.config = { ...request.postDataJSON(), upstreams_locked: true }
      }
      return json(state.config)
    }
    if (path === 'status') return json({ local: 'running', active_requests: 0, upstreams: { official: { result: 'success', checked_at: '2026-11-03T12:30:00Z', code: 'HTTP_200' }, company: { result: 'unverified', checked_at: '', code: '' } } })
    if (path === 'credentials') {
      if (method === 'PUT') state.configured = true
      if (method === 'DELETE') state.configured = false
      return json({ company_key_configured: state.configured })
    }
    if (path === 'sessions') return json(state.sessions)
    if (path === 'sessions/register') {
      const { id, route: chosen } = request.postDataJSON() as { id: string; route: UpstreamRoute }
      state.sessions.pending = state.sessions.pending.filter(x => x.id !== id)
      const binding = { id, route: chosen, created_at: '2026-11-03T12:36:00Z' }
      state.sessions.bindings.push(binding)
      return json(binding)
    }
    if (path === 'diagnostics') return json({ items: [{ time: '2026-11-03T12:35:00Z', code: 'SESSION_PENDING', route: 'official' }] })
    return json({ error: { code: 'NOT_FOUND', message: '不存在。' } }, 404)
  })
  return state
}

test('桌面总览、保存失败与首次登记', async ({ page }) => {
  await page.setViewportSize({ width: 1440, height: 900 })
  const state = await backend(page)
  await page.goto('/#token=synthetic-bootstrap')
  await expect(page.getByText('本地服务运行中')).toBeVisible()
  await expect(page.getByRole('button', { name: '刷新', exact: true })).toBeEnabled()
  expect(new URL(page.url()).hash).toBe('')
  await expect(page.getByText('最近成功', { exact: true })).toBeVisible()
  await page.screenshot({ path: 'test-results/desktop-overview.png', fullPage: true, animations: 'disabled' })
  await page.getByRole('button', { name: /^公司 公司线路/ }).click()
  state.failConfig = true
  await page.getByRole('button', { name: '保存默认线路' }).click()
  await expect(page.getByText('保存失败：无法写入配置。请检查数据目录。')).toBeVisible()
  expect(state.config.default_route).toBe('official')
  state.failConfig = false
  await page.getByRole('button', { name: '保存默认线路' }).click()
  await expect(page.getByText('已保存新会话默认线路。已有会话保持原线路。')).toBeVisible()
  await page.getByRole('button', { name: '会话登记' }).click()
  await page.getByLabel('首次线路').selectOption('official')
  await page.getByRole('button', { name: '确认线路' }).click()
  await expect(page.getByText('请在客户端重试原请求', { exact: false })).toBeVisible()
  await expect(page.getByRole('heading', { name: 'isolated-pending-session' })).toBeVisible()
  await expect(page.getByText('没有等待登记的会话')).toBeVisible()
})

test('手机布局、键盘导航与密钥不回显', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 })
  await backend(page)
  await page.goto('/')
  await expect(page.getByText('本地服务运行中')).toBeVisible()
  await expect(page.getByRole('button', { name: '刷新', exact: true })).toBeEnabled()
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
  await page.screenshot({ path: 'test-results/mobile-overview.png', fullPage: true, animations: 'disabled' })
  await page.getByRole('button', { name: '上游与凭据' }).focus()
  await page.keyboard.press('Enter')
  await expect(page.getByRole('heading', { name: '上游连接' })).toBeVisible()
  await expect(page.getByLabel('官方上游基址')).toBeDisabled()
  await page.getByLabel('设置公司密钥').fill('synthetic-browser-key')
  await page.getByRole('button', { name: '保存密钥' }).click()
  await expect(page.getByText('公司密钥已保存到系统凭据存储。')).toBeVisible()
  await expect(page.getByLabel('替换公司密钥')).toHaveValue('')
  expect(await page.evaluate(() => ({ local: localStorage.length, session: sessionStorage.length }))).toEqual({ local: 0, session: 0 })
  expect(await page.content()).not.toContain('synthetic-browser-key')
  await expect(page.getByRole('button', { name: '保存上游设置' })).toBeEnabled()
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
  await page.getByRole('heading', { name: '上游连接' }).click()
  await page.evaluate(() => scrollTo(0, 0))
  await page.screenshot({ path: 'test-results/mobile-settings.png', fullPage: true, animations: 'disabled' })
  await page.getByRole('button', { name: '删除密钥' }).click()
  await page.getByRole('button', { name: '确认' }).click()
  await expect(page.getByText('未配置', { exact: true })).toBeVisible()
})

test('断连显示过期状态，恢复无需刷新服务', async ({ page }) => {
  const state = await backend(page)
  await page.goto('/')
  await expect(page.getByText('本地服务运行中')).toBeVisible()
  state.disconnected = true
  await expect(page.getByText('本地服务不可达')).toBeVisible({ timeout: 10000 })
  await expect(page.getByText('数据已过期').first()).toBeVisible()
  await expect(page.getByRole('button', { name: /^官方 官方线路/ })).toBeDisabled()
  await page.screenshot({ path: 'test-results/disconnected.png', fullPage: true, animations: 'disabled' })
  state.disconnected = false
  await expect(page.getByText('本地服务运行中')).toBeVisible({ timeout: 10000 })
  await expect(page.getByText('最近成功', { exact: true })).toBeVisible()
})

test('认证失效与不兼容版本均禁止写入', async ({ page }) => {
  const state = await backend(page)
  state.authenticated = false
  await page.goto('/')
  await expect(page.getByText('管理认证已失效', { exact: true })).toBeVisible()
  state.authenticated = true
  state.version = '2.0'
  await page.getByRole('button', { name: '刷新', exact: true }).click()
  await expect(page.getByText('接口版本不兼容', { exact: true })).toBeVisible()
  await expect(page.getByRole('button', { name: '保存默认线路' })).toHaveCount(0)
})

test('后台首次绑定及时锁定地址，保留未保存设置和线路选择', async ({ page }) => {
  const state = await backend(page)
  state.config.upstreams_locked = false
  state.sessions.bindings = []
  await page.goto('/')
  await expect(page.getByText('本地服务运行中')).toBeVisible()
  state.config.default_route = 'company'
  await expect(page.getByRole('button', { name: /^公司 公司线路/ })).toHaveAttribute('aria-pressed', 'true', { timeout: 10000 })
  await page.getByRole('button', { name: /^官方 官方线路/ }).click()
  await page.getByRole('button', { name: '上游与凭据' }).click()
  await page.getByLabel('连接超时（毫秒）').fill('24000')
  await page.getByLabel('官方上游基址').fill('https://unsaved.example.test/v1')
  state.config.upstreams_locked = true
  state.config.header_timeout_ms = 45000
  state.sessions.bindings.push({ id: 'new-binding', route: 'company', created_at: '2026-11-03T12:40:00Z' })
  await expect(page.getByLabel('官方上游基址')).toBeDisabled({ timeout: 10000 })
  await expect(page.getByLabel('官方上游基址')).toHaveValue(state.config.official_url)
  await expect(page.getByLabel('连接超时（毫秒）')).toHaveValue('24000')
  await expect(page.getByLabel('响应头超时（毫秒）')).toHaveValue('45000')
  await expect(page.getByText('未保存的地址已恢复为实际配置', { exact: false })).toBeVisible()
  await page.getByRole('button', { name: '线路总览' }).click()
  await expect(page.getByRole('button', { name: /^官方 官方线路/ })).toHaveAttribute('aria-pressed', 'true')
  state.config.connect_timeout_ms = 19000
  await page.getByRole('button', { name: '保存默认线路' }).click()
  await expect(page.getByText('已保存新会话默认线路。已有会话保持原线路。')).toBeVisible()
  expect(state.config.connect_timeout_ms).toBe(19000)
  expect(state.config.default_route).toBe('official')
  await page.getByRole('button', { name: '上游与凭据' }).click()
  await expect(page.getByLabel('连接超时（毫秒）')).toHaveValue('24000')
})
