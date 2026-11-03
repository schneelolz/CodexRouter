import type { FetchTransport } from './api/client'
import type { Config, Sessions, Diagnostic, RegisterInput } from './api/types.gen'

/** 创建仅用于开发及测试的合成管理 API。 */
export function createMockApi(): FetchTransport {
  let config: Config = {
    version: 1, default_route: 'official', official_url: 'https://chatgpt.com/backend-api/codex', company_url: '',
    connect_timeout_ms: 10000, header_timeout_ms: 30000, idle_timeout_ms: 120000, write_timeout_ms: 30000,
    max_concurrent: 16, upstreams_locked: true,
  }
  let keyConfigured = false
  const sessions: Sessions = {
    bindings: [{ id: 'demo-official-session', route: 'official', created_at: new Date().toISOString() }],
    pending: [{ id: 'demo-pending-session', first_seen: new Date().toISOString(), reason: 'unknown_origin' }],
  }
  const diagnostics: Diagnostic[] = [{ time: new Date().toISOString(), code: 'SESSION_PENDING', route: 'official' }]
  const json = (body: unknown, status = 200) => new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } })
  return async (input, init) => {
    await new Promise(resolve => setTimeout(resolve, 70))
    if (init?.signal?.aborted) throw new DOMException('Aborted', 'AbortError')
    const path = String(input).replace('/api/v1/', '')
    const method = init?.method ?? 'GET'
    if (path === 'auth/session' || path === 'auth/exchange') return json({ csrf_token: 'synthetic-csrf-only' })
    if (method !== 'GET' && new Headers(init?.headers).get('X-CSRF-Token') !== 'synthetic-csrf-only') return json({ error: { code: 'CSRF_INVALID', message: '请重新打开管理页面。' } }, 403)
    if (path === 'capabilities') return json({ api_version: '1.0', protocol_status: 'experimental', transports: ['http-sse'] })
    if (path === 'config') {
      if (method === 'PUT') config = { ...JSON.parse(String(init?.body)) as Config, upstreams_locked: true }
      return json(config)
    }
    if (path === 'status') return json({ local: 'running', active_requests: 0, upstreams: {
      official: { result: 'unverified', checked_at: '', code: '' }, company: { result: 'unverified', checked_at: '', code: '' },
    } })
    if (path === 'credentials') {
      if (method === 'PUT') keyConfigured = true
      if (method === 'DELETE') keyConfigured = false
      return json({ company_key_configured: keyConfigured })
    }
    if (path === 'sessions') return json(sessions)
    if (path === 'sessions/register') {
      const value = JSON.parse(String(init?.body)) as RegisterInput
      const pending = sessions.pending.findIndex(x => x.id === value.id)
      if (pending < 0) return json({ error: { code: 'SESSION_NOT_PENDING', message: '此会话不在待登记列表。' } }, 409)
      sessions.pending.splice(pending, 1)
      const binding = { ...value, created_at: new Date().toISOString() }
      sessions.bindings.push(binding)
      return json(binding)
    }
    if (path === 'diagnostics') return json({ items: diagnostics })
    return json({ error: { code: 'NOT_FOUND', message: '接口不存在。' } }, 404)
  }
}
