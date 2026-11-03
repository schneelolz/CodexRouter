<script setup lang="ts">
import { computed, onMounted, onUnmounted, reactive, ref } from 'vue'
import { NAlert, NButton, NConfigProvider, NInput, NPopconfirm, NSpin, NTag, zhCN } from 'naive-ui'
import type { GlobalThemeOverrides } from 'naive-ui'
import { ApiClient, ApiError, assertCompatible, consumeBootstrap } from './api/client'
import type { Capabilities, Config, CredentialStatus, Diagnostics, Route, Sessions, Status, UpstreamStatus } from './api/types.gen'

const theme: GlobalThemeOverrides = {
  common: { primaryColor: '#245da8', primaryColorHover: '#1b4e91', primaryColorPressed: '#183e73', borderRadius: '6px', fontFamily: '"Segoe UI Variable", "Microsoft YaHei UI", sans-serif', fontSize: '15px' },
  Button: { heightMedium: '42px', heightLarge: '46px' },
  Input: { heightMedium: '44px' },
}
const isMock = import.meta.env.MODE === 'mock'
type Panel = 'overview' | 'sessions' | 'settings' | 'diagnostics'
const panels: { id: Panel; label: string; path: string }[] = [
  { id: 'overview', label: '线路总览', path: 'M3 3h7v7H3zM14 3h7v7h-7zM3 14h7v7H3zM14 14h7v7h-7z' },
  { id: 'sessions', label: '会话登记', path: 'M4 4h16v12H9l-5 4zM8 8h8M8 12h5' },
  { id: 'settings', label: '上游与凭据', path: 'M5 6h14M5 12h14M5 18h14M9 3v6M15 9v6M9 15v6' },
  { id: 'diagnostics', label: '近期诊断', path: 'M4 3h16v18H4zM8 7h8M8 12h8M8 17h4' },
]
const panel = ref<Panel>('overview')
const currentTitle = computed(() => panels.find(x => x.id === panel.value)!.label)
const api = new ApiClient()
const lifetime = new AbortController()
let bootstrapToken = consumeBootstrap(window.location, window.history)
let timer: ReturnType<typeof setTimeout> | undefined
let refreshing = false
const loading = ref(true)
const connection = ref<'connecting' | 'connected' | 'disconnected' | 'unauthorized' | 'incompatible'>('connecting')
const error = ref('')
const actionError = ref('')
const notice = ref('')
const configNotice = ref('')
const busy = ref(false)
const lastUpdated = ref('')
const config = ref<Config>()
const draft = ref<Config>()
const capabilities = ref<Capabilities>()
const status = ref<Status>()
const credentials = ref<CredentialStatus>({ company_key_configured: false })
const sessions = ref<Sessions>({ bindings: [], pending: [] })
const diagnostics = ref<Diagnostics>({ items: [] })
const pendingRoutes = reactive<Record<string, Route>>({})
const selectedRoute = ref<Route>('official')
const key = ref('')
const canWrite = computed(() => connection.value === 'connected' && !busy.value)
const routeLabel = (route: Route) => route === 'official' ? '官方线路' : '公司线路'
const formatTime = (time: string) => time ? new Date(time).toLocaleString('zh-CN', { hour12: false }) : '尚无记录'
const stateLabel = (value?: UpstreamStatus) => !value || value.result === 'unverified' ? '未验证' : value.result === 'success' ? '最近成功' : '最近失败'
const stateType = (value?: UpstreamStatus) => value?.result === 'success' ? 'success' : value?.result === 'failure' ? 'error' : 'default'
const connectionLabel = computed(() => ({ connecting: '正在连接', connected: '本地服务运行中', disconnected: '本地服务不可达', unauthorized: '管理认证已失效', incompatible: '接口版本不兼容' })[connection.value])

function handleError(value: unknown) {
  const failure = value instanceof ApiError ? value : new ApiError('UNKNOWN', '读取失败，请刷新重试。')
  connection.value = failure.code === 'API_VERSION_INCOMPATIBLE' ? 'incompatible'
    : failure.status === 401 || failure.status === 403 ? 'unauthorized' : 'disconnected'
  error.value = connection.value === 'unauthorized' ? '管理认证已失效。请从 CodexRouter 重新打开管理页面。' : failure.message
}

function applyConfig(next: Config) {
  const previous = config.value
  if (!previous || !draft.value) {
    draft.value = { ...next }
    selectedRoute.value = next.default_route
  } else {
    if (selectedRoute.value === previous.default_route) selectedRoute.value = next.default_route
    for (const field of ['connect_timeout_ms', 'header_timeout_ms', 'idle_timeout_ms', 'write_timeout_ms', 'max_concurrent'] as const) {
      if (draft.value[field] === previous[field]) draft.value[field] = next[field]
    }
    let resetAddress = false
    for (const field of ['official_url', 'company_url'] as const) {
      if (next.upstreams_locked || draft.value[field] === previous[field]) {
        resetAddress ||= next.upstreams_locked && draft.value[field] !== next[field]
        draft.value[field] = next[field]
      }
    }
    draft.value.upstreams_locked = next.upstreams_locked
    draft.value.default_route = next.default_route
    if (resetAddress) configNotice.value = '已有会话产生绑定，上游基址已锁定。未保存的地址已恢复为实际配置，其他未保存设置继续保留。'
  }
  config.value = next
}

async function refresh() {
  if (refreshing || lifetime.signal.aborted) return
  refreshing = true
  try {
    const [nextStatus, nextSessions, nextDiagnostics, nextCredentials, nextCapabilities, nextConfig] = await Promise.all([
      api.status(lifetime.signal), api.sessions(lifetime.signal), api.diagnostics(lifetime.signal), api.credentials(lifetime.signal), api.capabilities(lifetime.signal), api.config(lifetime.signal),
    ])
    if (lifetime.signal.aborted) return
    assertCompatible(nextCapabilities)
    applyConfig(nextConfig)
    capabilities.value = nextCapabilities
    status.value = nextStatus
    sessions.value = nextSessions
    diagnostics.value = nextDiagnostics
    credentials.value = nextCredentials
    lastUpdated.value = new Date().toISOString()
    connection.value = 'connected'
    error.value = ''
  } catch (value) {
    if (!lifetime.signal.aborted) handleError(value)
  } finally { refreshing = false }
}

function schedule() {
  clearTimeout(timer)
  if (lifetime.signal.aborted || ['unauthorized', 'incompatible'].includes(connection.value)) return
  timer = setTimeout(async () => {
    if (document.visibilityState !== 'hidden') await refresh()
    schedule()
  }, 5000)
}

async function connect() {
  loading.value = true
  error.value = ''
  connection.value = 'connecting'
  clearTimeout(timer)
  try {
    const token = bootstrapToken
    bootstrapToken = null
    await api.authenticate(token, lifetime.signal)
    const nextCapabilities = await api.capabilities(lifetime.signal)
    assertCompatible(nextCapabilities)
    capabilities.value = nextCapabilities
    applyConfig(await api.config(lifetime.signal))
    await refresh()
  } catch (value) {
    if (!lifetime.signal.aborted) handleError(value)
  } finally {
    loading.value = false
    schedule()
  }
}

async function act(work: () => Promise<void>, success: string) {
  if (!canWrite.value) return
  busy.value = true
  actionError.value = ''
  notice.value = ''
  try {
    await work()
    notice.value = success
    await refresh()
  } catch (value) {
    if (lifetime.signal.aborted) return
    if (value instanceof ApiError && (value.status === 401 || value.status === 403 || value.code === 'BACKEND_UNREACHABLE')) handleError(value)
    actionError.value = value instanceof Error ? value.message : '保存失败，请重试。'
  } finally { busy.value = false }
}

async function saveDefault() {
  const desiredRoute = selectedRoute.value
  await act(async () => {
    const latest = await api.config(lifetime.signal)
    applyConfig(latest)
    const saved = await api.saveConfig({ ...latest, default_route: desiredRoute }, lifetime.signal)
    applyConfig(saved)
    selectedRoute.value = saved.default_route
  }, '已保存新会话默认线路。已有会话保持原线路。')
}

async function saveSettings() {
  await act(async () => {
    const latest = await api.config(lifetime.signal)
    applyConfig(latest)
    const saved = await api.saveConfig({ ...draft.value!, default_route: latest.default_route }, lifetime.signal)
    applyConfig(saved)
    draft.value = { ...saved }
  }, '上游设置已保存。')
}

async function saveKey() {
  if (!key.value.trim()) { actionError.value = '请输入公司密钥。'; return }
  try {
    await act(async () => { credentials.value = await api.saveKey(key.value, lifetime.signal) }, '公司密钥已保存到系统凭据存储。')
  } finally { key.value = '' }
}

async function deleteKey() {
  await act(async () => { credentials.value = await api.deleteKey(lifetime.signal) }, '公司密钥已删除。公司线路请求将暂停，直到重新配置密钥。')
}

async function registerSession(id: string) {
  const route = pendingRoutes[id]
  if (!route) { actionError.value = '请先为该会话选择线路。'; return }
  await act(async () => { await api.register({ id, route }, lifetime.signal) }, '会话线路已确认。请在客户端重试原请求，路由器不会自动补发。')
}

function visibilityChanged() {
  if (document.visibilityState === 'visible' && connection.value === 'connected') void refresh()
}
onMounted(() => { void connect(); document.addEventListener('visibilitychange', visibilityChanged) })
onUnmounted(() => {
  lifetime.abort()
  clearTimeout(timer)
  key.value = ''
  document.removeEventListener('visibilitychange', visibilityChanged)
})
</script>

<template>
  <NConfigProvider :locale="zhCN" :theme-overrides="theme">
    <a class="skip-link" href="#main-content">跳到主要内容</a>
    <div class="shell">
      <aside class="sidebar">
        <div class="brand"><svg viewBox="0 0 32 32" aria-hidden="true"><path d="M6 6v20M6 16h10M16 16l10-10M16 16l10 10"/><circle cx="6" cy="6" r="3"/><circle cx="26" cy="6" r="3"/><circle cx="26" cy="26" r="3"/></svg><div>CodexRouter<span>本地线路管理</span></div></div>
        <nav aria-label="主要导航">
          <button v-for="item in panels" :key="item.id" :class="{ active: panel === item.id }" :aria-current="panel === item.id ? 'page' : undefined" @click="panel = item.id; notice = ''; actionError = ''">
            <svg viewBox="0 0 24 24" aria-hidden="true"><path :d="item.path" /></svg>{{ item.label }}
            <span v-if="item.id === 'sessions' && sessions.pending.length" class="nav-count">{{ sessions.pending.length }}</span>
          </button>
        </nav>
        <div class="sidebar-note"><span class="local-symbol" aria-hidden="true">●</span> 仅本机访问<p>会话一经绑定，始终使用原线路。</p></div>
      </aside>

      <div class="workspace">
        <header class="topbar">
          <span class="connection" :class="connection"><span aria-hidden="true"></span>{{ connectionLabel }}</span>
          <span class="refresh-time">{{ lastUpdated ? `页面更新于 ${formatTime(lastUpdated)}` : '等待读取状态' }}</span>
          <NButton secondary :disabled="loading || busy" @click="connect">刷新</NButton>
        </header>
        <main id="main-content" tabindex="-1" :aria-busy="loading">
          <div class="page-heading"><div><h1>{{ currentTitle }}</h1><p>{{ panel === 'overview' ? '选择新会话的起点，已有会话各循原路。' : panel === 'sessions' ? '确认未知会话的来源，查看已经固定的线路。' : panel === 'settings' ? '管理上游连接、超时与公司密钥。' : '查看近期请求结果，不包含正文或认证信息。' }}</p></div><NTag v-if="isMock" type="warning" :bordered="false">合成演示数据</NTag><NTag v-else :bordered="false">测试构建</NTag></div>

          <NAlert v-if="error" type="error" class="feedback" title="当前数据不能代表实时状态" role="alert">{{ error }}<p v-if="lastUpdated">下方保留的是 {{ formatTime(lastUpdated) }} 的旧数据。</p></NAlert>
          <NAlert v-if="actionError" type="error" class="feedback" role="alert">{{ actionError }}</NAlert>
          <NAlert v-if="configNotice" type="info" class="feedback" role="status">{{ configNotice }}</NAlert>
          <NAlert v-if="notice" type="success" class="feedback" role="status">{{ notice }}</NAlert>
          <div v-if="loading && !config" class="loading-state"><NSpin size="large" /><p>正在读取本地配置…</p></div>
          <div v-else-if="!config" class="empty-state"><h2>管理页面尚未连接</h2><p>请确认服务正在运行，并从 CodexRouter 重新打开管理页面。</p><NButton @click="connect">重新连接</NButton></div>

          <template v-else>
            <section v-if="panel === 'overview'" aria-label="线路总览">
              <div class="route-section">
                <div class="section-heading"><div><h2>新会话默认线路</h2><p>仅对来源已确认的新会话生效。未知会话会等待首次登记。</p></div><span class="saved-route">当前：{{ routeLabel(config.default_route) }}</span></div>
                <div class="route-options" role="group" aria-label="新会话默认线路">
                  <button class="route-option" :class="{ selected: selectedRoute === 'official' }" :aria-pressed="selectedRoute === 'official'" :disabled="!canWrite" @click="selectedRoute = 'official'">
                    <span class="route-top"><span class="route-badge official">官方</span><span class="radio-dot" aria-hidden="true"></span></span><strong>官方线路</strong><span>沿用 Codex 的官方登录身份</span><span class="route-destination">ChatGPT</span>
                  </button>
                  <button class="route-option" :class="{ selected: selectedRoute === 'company' }" :aria-pressed="selectedRoute === 'company'" :disabled="!canWrite" @click="selectedRoute = 'company'">
                    <span class="route-top"><span class="route-badge company">公司</span><span class="radio-dot" aria-hidden="true"></span></span><strong>公司线路</strong><span>使用独立的公司 API 密钥</span><span class="route-destination">{{ config.company_url ? '已配置上游地址' : '尚未配置上游地址' }}</span>
                  </button>
                </div>
                <div class="section-footer"><p>默认线路的变更不会迁移历史会话。</p><NButton type="primary" :loading="busy" :disabled="!canWrite || selectedRoute === config.default_route" @click="saveDefault">保存默认线路</NButton></div>
              </div>

              <button v-if="sessions.pending.length" class="pending-banner" @click="panel = 'sessions'"><span class="pending-mark" aria-hidden="true">!</span><span><strong>{{ sessions.pending.length }} 个会话等待首次登记</strong><span>确认来源后选择线路，再由客户端重试请求。</span></span><span class="text-link">前往登记</span></button>

              <div class="section-heading upstream-heading"><div><h2>上游最近结果</h2><p>只反映最近一次请求。没有发起请求时，保持“未验证”。</p></div><span class="request-count">活动请求 {{ status?.active_requests ?? '—' }}</span></div>
              <div class="upstream-list">
                <article v-for="route in (['official', 'company'] as const)" :key="route" class="upstream-row">
                  <div><h3>{{ routeLabel(route) }}</h3><p class="endpoint">{{ route === 'official' ? config.official_url : config.company_url || '尚未设置公司上游地址' }}</p></div>
                  <div class="upstream-result"><NTag :type="connection === 'connected' ? stateType(status?.upstreams[route]) : 'warning'" :bordered="false">{{ connection === 'connected' ? stateLabel(status?.upstreams[route]) : '数据已过期' }}</NTag><span>{{ formatTime(status?.upstreams[route].checked_at ?? '') }}</span></div>
                </article>
              </div>
              <p class="protocol-note">兼容性验收尚未完成。当前支持 {{ capabilities?.transports.join('、') || '未读取' }}；CLI、桌面版与公司实机结果以交付验证记录为准。</p>
            </section>

            <section v-if="panel === 'sessions'" aria-label="会话登记">
              <div class="section-heading"><div><h2>等待首次登记 <span class="heading-count">{{ sessions.pending.length }}</span></h2><p>请根据真实来源选择线路。确认后固定绑定，不保存或补发原请求。</p></div></div>
              <div v-if="!sessions.pending.length" class="empty-state compact"><h3>没有等待登记的会话</h3><p>来源不明的请求会显示在这里，不会自动发往公司线路。</p></div>
              <article v-for="item in sessions.pending" :key="item.id" class="pending-row"><div class="session-details"><h3>{{ item.id }}</h3><p>首次出现 {{ formatTime(item.first_seen) }}</p><p>{{ item.reason === 'unknown_origin' ? '无法可靠确认历史来源' : item.reason }}</p></div><div class="register-controls"><label :for="`route-${item.id}`">首次线路</label><select :id="`route-${item.id}`" v-model="pendingRoutes[item.id]" :disabled="!canWrite"><option disabled :value="undefined">请选择线路</option><option value="official">官方线路</option><option value="company">公司线路</option></select><NButton type="primary" :disabled="!canWrite || !pendingRoutes[item.id]" :loading="busy" @click="registerSession(item.id)">确认线路</NButton></div></article>
              <div class="section-heading bindings-heading"><div><h2>已绑定会话 <span class="heading-count">{{ sessions.bindings.length }}</span></h2><p>绑定持久保存。首期不提供已绑定会话改线。</p></div></div>
              <div v-if="!sessions.bindings.length" class="empty-state compact"><h3>还没有已绑定会话</h3><p>完成首次登记后，可在这里查看固定线路。</p></div>
              <article v-for="item in sessions.bindings" :key="item.id" class="binding-row"><div class="session-details"><h3>{{ item.id }}</h3><p>绑定于 {{ formatTime(item.created_at) }}</p></div><NTag :bordered="false" :type="item.route === 'official' ? 'info' : 'default'">{{ routeLabel(item.route) }}</NTag></article>
            </section>

            <section v-if="panel === 'settings' && draft" aria-label="上游与凭据">
              <form class="settings-form" @submit.prevent="saveSettings">
                <div class="section-heading"><div><h2>上游连接</h2><p>产生绑定后，两个基址锁定。更换后端请使用独立数据目录。</p></div><NTag v-if="config.upstreams_locked" :bordered="false">基址已锁定</NTag></div>
                <div class="field"><label for="official-url">官方上游基址</label><NInput v-model:value="draft.official_url" :input-props="{ id: 'official-url', autocomplete: 'off' }" :disabled="config.upstreams_locked || !canWrite" /><p v-if="config.upstreams_locked" class="locked-endpoint">{{ draft.official_url }}</p><p>保持与官方登录方式相匹配的接口地址。</p></div>
                <div class="field"><label for="company-url">公司上游基址</label><NInput v-model:value="draft.company_url" placeholder="确认公司地址后填写" :input-props="{ id: 'company-url', autocomplete: 'off' }" :disabled="config.upstreams_locked || !canWrite" /><p v-if="config.upstreams_locked && draft.company_url" class="locked-endpoint">{{ draft.company_url }}</p><p>仅填写确认过的 Responses API 基址；HTTP 地址不提供传输加密。</p></div>
                <h3 class="form-subheading">超时与并发</h3>
                <div class="number-grid">
                  <div class="field"><label for="connect-timeout">连接超时（毫秒）</label><input id="connect-timeout" v-model.number="draft.connect_timeout_ms" type="number" min="100" max="300000" required :disabled="!canWrite" /></div>
                  <div class="field"><label for="header-timeout">响应头超时（毫秒）</label><input id="header-timeout" v-model.number="draft.header_timeout_ms" type="number" min="100" max="300000" required :disabled="!canWrite" /></div>
                  <div class="field"><label for="idle-timeout">流空闲超时（毫秒）</label><input id="idle-timeout" v-model.number="draft.idle_timeout_ms" type="number" min="100" max="3600000" required :disabled="!canWrite" /></div>
                  <div class="field"><label for="write-timeout">客户端写停滞（毫秒）</label><input id="write-timeout" v-model.number="draft.write_timeout_ms" type="number" min="100" max="300000" required :disabled="!canWrite" /></div>
                  <div class="field"><label for="max-concurrent">最大并发请求</label><input id="max-concurrent" v-model.number="draft.max_concurrent" type="number" min="1" max="128" required :disabled="!canWrite" /></div>
                </div>
                <div class="section-footer"><p>分别限制等待阶段，不使用短统一总超时。</p><NButton attr-type="submit" type="primary" :disabled="!canWrite" :loading="busy">保存上游设置</NButton></div>
              </form>
              <form class="credential-section" @submit.prevent="saveKey">
                <div class="section-heading"><div><h2>公司密钥</h2><p>保存在系统凭据存储中。保存后不回显。</p></div><NTag :type="credentials.company_key_configured ? 'success' : 'default'" :bordered="false">{{ credentials.company_key_configured ? '已配置' : '未配置' }}</NTag></div>
                <div class="field"><label for="company-key">{{ credentials.company_key_configured ? '替换公司密钥' : '设置公司密钥' }}</label><NInput v-model:value="key" type="password" placeholder="输入公司 API 密钥" :input-props="{ id: 'company-key', autocomplete: 'new-password' }" :disabled="!canWrite" /><p>最多 2560 个 UTF-8 字节。密钥不进入浏览器持久存储，提交后输入框会清空。</p></div>
                <div class="credential-actions"><NButton attr-type="submit" type="primary" :disabled="!canWrite || !key.trim()" :loading="busy">保存密钥</NButton><NPopconfirm @positive-click="deleteKey"><template #trigger><NButton type="error" secondary :disabled="!canWrite || !credentials.company_key_configured">删除密钥</NButton></template>删除后公司线路将无法发起请求。确认删除？</NPopconfirm></div>
              </form>
            </section>

            <section v-if="panel === 'diagnostics'" aria-label="近期诊断">
              <div class="section-heading"><div><h2>近期脱敏记录</h2><p>只保留时间、结果码和线路。记录数量由后端限制。</p></div></div>
              <div v-if="!diagnostics.items.length" class="empty-state compact"><h3>暂无诊断记录</h3><p>请求发生后，可在这里查看近期结果。</p></div>
              <ol v-else class="diagnostic-list"><li v-for="(item, index) in diagnostics.items" :key="index"><time>{{ formatTime(item.time) }}</time><code>{{ item.code }}</code><span>{{ routeLabel(item.route) }}</span></li></ol>
            </section>
          </template>
          <footer class="page-footer">CodexRouter <span>固定会话线路 · 不自动回退 · 不自动重放</span></footer>
        </main>
      </div>
    </div>
  </NConfigProvider>
</template>
