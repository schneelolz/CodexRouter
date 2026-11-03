import type {
  AuthSession, Binding, Capabilities, Config, CredentialStatus,
  Diagnostics, ErrorResponse, RegisterInput, Sessions, Status,
} from './types.gen'

/** 表示可供界面判断的管理接口错误。 */
export class ApiError extends Error {
  constructor(public readonly code: string, message: string, public readonly status = 0) {
    super(message)
  }
}

/** 说明 fetch 传输函数，供 mock 和独立测试注入。 */
export type FetchTransport = (input: RequestInfo | URL, init?: RequestInit) => Promise<Response>

/** 校验管理接口的主版本。 */
export function assertCompatible(capabilities: Capabilities) {
  if (!/^1\./.test(capabilities.api_version)) {
    throw new ApiError('API_VERSION_INCOMPATIBLE', `管理接口版本 ${capabilities.api_version} 不兼容，请使用配套前端。`)
  }
}

/** 立即移除 URL 中的引导令牌，只返回给当前页面内存。 */
export function consumeBootstrap(location: Pick<Location, 'hash' | 'pathname' | 'search'>, history: Pick<History, 'replaceState'>) {
  const token = new URLSearchParams(location.hash.slice(1)).get('token')
  if (token !== null) history.replaceState(null, '', location.pathname + location.search)
  return token
}

/** 管理 API 客户端；CSRF 令牌只存在于该实例内存。 */
export class ApiClient {
  private csrf = ''
  constructor(private readonly transport: FetchTransport = (input, init) => globalThis.fetch(input, init)) {}

  private async request<T>(path: string, method = 'GET', body?: unknown, signal?: AbortSignal): Promise<T> {
    const controller = new AbortController()
    const timeout = setTimeout(() => controller.abort(), 10000)
    const headers: Record<string, string> = { Accept: 'application/json' }
    if (body !== undefined) headers['Content-Type'] = 'application/json'
    if (method !== 'GET' && this.csrf) headers['X-CSRF-Token'] = this.csrf
    try {
      const response = await this.transport(`/api/v1/${path}`, {
        method, headers, body: body === undefined ? undefined : JSON.stringify(body),
        credentials: 'same-origin', cache: 'no-store',
        signal: signal ? AbortSignal.any([signal, controller.signal]) : controller.signal,
      })
      if (!response.ok) {
        let error: ErrorResponse | undefined
        try { error = await response.json() as ErrorResponse } catch { /* 非 JSON 错误保持通用说明。 */ }
        throw new ApiError(error?.error?.code ?? 'HTTP_ERROR', error?.error?.message ?? `请求失败（${response.status}），请重试。`, response.status)
      }
      return await response.json() as T
    } catch (error) {
      if (error instanceof ApiError) throw error
      if (signal?.aborted) throw error
      throw new ApiError('BACKEND_UNREACHABLE', '无法连接本地服务。请确认 CodexRouter 正在运行，再刷新重试。')
    } finally { clearTimeout(timeout) }
  }

  async authenticate(token: string | null, signal?: AbortSignal) {
    const session = token
      ? await this.request<AuthSession>('auth/exchange', 'POST', { token }, signal)
      : await this.request<AuthSession>('auth/session', 'GET', undefined, signal)
    this.csrf = session.csrf_token
  }

  capabilities(signal?: AbortSignal) { return this.request<Capabilities>('capabilities', 'GET', undefined, signal) }
  config(signal?: AbortSignal) { return this.request<Config>('config', 'GET', undefined, signal) }
  saveConfig(config: Config, signal?: AbortSignal) { return this.request<Config>('config', 'PUT', config, signal) }
  status(signal?: AbortSignal) { return this.request<Status>('status', 'GET', undefined, signal) }
  credentials(signal?: AbortSignal) { return this.request<CredentialStatus>('credentials', 'GET', undefined, signal) }
  saveKey(key: string, signal?: AbortSignal) { return this.request<CredentialStatus>('credentials', 'PUT', { key }, signal) }
  deleteKey(signal?: AbortSignal) { return this.request<CredentialStatus>('credentials', 'DELETE', undefined, signal) }
  sessions(signal?: AbortSignal) { return this.request<Sessions>('sessions', 'GET', undefined, signal) }
  register(input: RegisterInput, signal?: AbortSignal) { return this.request<Binding>('sessions/register', 'POST', input, signal) }
  diagnostics(signal?: AbortSignal) { return this.request<Diagnostics>('diagnostics', 'GET', undefined, signal) }
}
