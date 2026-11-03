// 由 scripts/generate-contract.mjs 生成，请勿手改。

export type Route = "official" | "company"

/** 定义非敏感路由配置。 */
export interface Config {
  version: 1
  default_route: Route
  official_url: string
  company_url: string
  connect_timeout_ms: number
  header_timeout_ms: number
  idle_timeout_ms: number
  write_timeout_ms: number
  max_concurrent: number
  upstreams_locked: boolean
}

/** 说明管理 API 兼容版本和当前协议边界。 */
export interface Capabilities {
  api_version: string
  protocol_status: string
  transports: Array<string>
}

/** 表示上游最近一次请求结果，不能代表当前可达性。 */
export interface UpstreamStatus {
  result: "unverified" | "success" | "failure"
  checked_at: string
  code: string
}

/** 列出两个上游最近结果。 */
export interface UpstreamStates {
  official: UpstreamStatus
  company: UpstreamStatus
}

/** 表示本地状态及上游最近结果。 */
export interface Status {
  local: string
  active_requests: number
  upstreams: UpstreamStates
}

/** 只返回密钥是否已配置。 */
export interface CredentialStatus {
  company_key_configured: boolean
}

/** 设置公司密钥，仅用于写入。 */
export interface CredentialInput {
  key: string
}

/** 定义持久化的固定会话绑定。 */
export interface Binding {
  id: string
  route: Route
  created_at: string
}

/** 定义尚未确认来源的会话。 */
export interface PendingSession {
  id: string
  first_seen: string
  reason: string
}

/** 列出已绑定与待登记会话。 */
export interface Sessions {
  bindings: Array<Binding>
  pending: Array<PendingSession>
}

/** 只允许首次确认线路，不允许改线。 */
export interface RegisterInput {
  id: string
  route: Route
}

/** 定义无正文及凭据的近期诊断。 */
export interface Diagnostic {
  time: string
  code: string
  route: Route
}

/** 返回有界诊断集合。 */
export interface Diagnostics {
  items: Array<Diagnostic>
}

/** 定义稳定错误码与可读说明。 */
export interface ErrorDetail {
  code: string
  message: string
}

/** 统一管理接口错误格式。 */
export interface ErrorResponse {
  error: ErrorDetail
}

/** 交换一次性引导令牌。 */
export interface AuthInput {
  token: string
}

/** 返回当前会话的 CSRF 令牌，仅保存在页面内存。 */
export interface AuthSession {
  csrf_token: string
}

