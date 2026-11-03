import { describe, expect, it, vi } from 'vitest'
import { ApiClient, ApiError, assertCompatible, consumeBootstrap } from './client'
import type { FetchTransport } from './client'
import { createMockApi } from '../mock'

describe('管理 API 边界', () => {
  it('默认传输保留浏览器 fetch 的全局接收者', async () => {
    vi.stubGlobal('fetch', function (this: unknown) {
      if (this !== globalThis) throw new TypeError('Illegal invocation')
      return Promise.resolve(new Response(JSON.stringify({ company_key_configured: false })))
    })
    try { expect(await new ApiClient().credentials()).toEqual({ company_key_configured: false }) }
    finally { vi.unstubAllGlobals() }
  })

  it('消费 fragment 后立即清除令牌，不写入查询参数', () => {
    const replaceState = vi.fn()
    expect(consumeBootstrap({ hash: '#token=synthetic-one-use', pathname: '/', search: '?view=overview' }, { replaceState })).toBe('synthetic-one-use')
    expect(replaceState).toHaveBeenCalledWith(null, '', '/?view=overview')
    replaceState.mockClear()
    expect(consumeBootstrap({ hash: '', pathname: '/', search: '' }, { replaceState })).toBeNull()
    expect(replaceState).not.toHaveBeenCalled()
  })

  it('拒绝不兼容的主版本', () => {
    expect(() => assertCompatible({ api_version: '2.0', protocol_status: 'experimental', transports: [] })).toThrow('不兼容')
    expect(() => assertCompatible({ api_version: '10.0', protocol_status: 'experimental', transports: [] })).toThrow('不兼容')
    expect(() => assertCompatible({ api_version: '1.3', protocol_status: 'experimental', transports: [] })).not.toThrow()
  })

  it('认证用 cookie，写入使用内存 CSRF，读取不携带 CSRF', async () => {
    const calls: RequestInit[] = []
    const mock = createMockApi()
    const client = new ApiClient(async (input, init) => { calls.push(init!); return mock(input, init) })
    await client.authenticate('synthetic')
    await client.saveKey('synthetic-company-key')
    await client.credentials()
    expect(calls[0].credentials).toBe('same-origin')
    expect(new Headers(calls[0].headers).has('X-CSRF-Token')).toBe(false)
    expect(new Headers(calls[1].headers).get('X-CSRF-Token')).toBe('synthetic-csrf-only')
    expect(new Headers(calls[2].headers).has('X-CSRF-Token')).toBe(false)
  })

  it('保存失败保留服务端错误码，不将失败当成功', async () => {
    const client = new ApiClient(async () => new Response(JSON.stringify({ error: { code: 'STORE_WRITE_FAILED', message: '持久化失败。' } }), { status: 500 }))
    await expect(client.config()).rejects.toMatchObject({ code: 'STORE_WRITE_FAILED', status: 500, message: '持久化失败。' })
  })

  it('非 JSON 网关错误有可读反馈', async () => {
    const client = new ApiClient(async () => new Response('<html>failure</html>', { status: 502 }))
    await expect(client.status()).rejects.toMatchObject({ code: 'HTTP_ERROR', status: 502 })
  })

  it('后端不可达返回明确错误', async () => {
    const client = new ApiClient(async () => { throw new TypeError('network failed') })
    await expect(client.status()).rejects.toMatchObject({ code: 'BACKEND_UNREACHABLE' })
  })

  it('保留调用方取消，不误报断网', async () => {
    const controller = new AbortController()
    const transport: FetchTransport = async () => { controller.abort(); throw new DOMException('cancelled', 'AbortError') }
    const client = new ApiClient(transport)
    await expect(client.status(controller.signal)).rejects.not.toBeInstanceOf(ApiError)
  })

  it('合成后端支持首次登记，密钥读取永不回显', async () => {
    const client = new ApiClient(createMockApi())
    await client.authenticate(null)
    const before = await client.sessions()
    const id = before.pending[0].id
    await client.register({ id, route: 'official' })
    const after = await client.sessions()
    expect(after.pending).toHaveLength(0)
    expect(after.bindings.some(x => x.id === id && x.route === 'official')).toBe(true)
    await expect(client.register({ id, route: 'company' })).rejects.toMatchObject({ status: 409 })
    await client.saveKey('synthetic-company-key')
    expect(await client.credentials()).toEqual({ company_key_configured: true })
    await client.deleteKey()
    expect(await client.credentials()).toEqual({ company_key_configured: false })
  })
})
