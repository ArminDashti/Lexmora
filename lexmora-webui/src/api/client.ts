import { t } from '../i18n'

const TOKEN_KEY = 'lexmora_token'
const USERNAME_KEY = 'lexmora_username'
const USER_ID_KEY = 'lexmora_user_id'
const EMAIL_KEY = 'lexmora_email'
const FIRST_NAME_KEY = 'lexmora_first_name'
const LAST_NAME_KEY = 'lexmora_last_name'
const ROLE_KEY = 'lexmora_role'

export type UserRole = 'admin' | 'user'

export interface AuthProfile {
  user_id?: string
  email?: string
  first_name?: string
  last_name?: string
  role?: string
}

export function getToken(): string | null {
  return localStorage.getItem(TOKEN_KEY)
}

export function setAuth(token: string, username: string, profile?: AuthProfile) {
  localStorage.setItem(TOKEN_KEY, token)
  localStorage.setItem(USERNAME_KEY, username)
  if (profile?.user_id) localStorage.setItem(USER_ID_KEY, profile.user_id)
  if (profile?.email) localStorage.setItem(EMAIL_KEY, profile.email)
  if (profile?.first_name) localStorage.setItem(FIRST_NAME_KEY, profile.first_name)
  if (profile?.last_name) localStorage.setItem(LAST_NAME_KEY, profile.last_name)
  if (profile?.role) localStorage.setItem(ROLE_KEY, profile.role)
}

export function clearAuth() {
  localStorage.removeItem(TOKEN_KEY)
  localStorage.removeItem(USERNAME_KEY)
  localStorage.removeItem(USER_ID_KEY)
  localStorage.removeItem(EMAIL_KEY)
  localStorage.removeItem(FIRST_NAME_KEY)
  localStorage.removeItem(LAST_NAME_KEY)
  localStorage.removeItem(ROLE_KEY)
}

export function getUsername(): string | null {
  return localStorage.getItem(USERNAME_KEY)
}

export function getUserId(): string | null {
  return localStorage.getItem(USER_ID_KEY)
}

export function getRole(): string | null {
  return localStorage.getItem(ROLE_KEY)
}

export function isAdmin(): boolean {
  return getRole() === 'admin'
}

export function getDisplayName(): string {
  const first = localStorage.getItem(FIRST_NAME_KEY)?.trim() ?? ''
  const last = localStorage.getItem(LAST_NAME_KEY)?.trim() ?? ''
  const name = `${first} ${last}`.trim()
  if (name) return name
  return localStorage.getItem(EMAIL_KEY) || getUsername() || ''
}

export function isAuthenticated(): boolean {
  return !!getToken()
}

function withBase(path: string): string {
  const base = (import.meta.env.BASE_URL || '/').replace(/\/$/, '')
  if (!base || base === '/') return path
  return `${base}${path.startsWith('/') ? path : `/${path}`}`
}

function apiUrl(path: string): string {
  const apiBase = (import.meta.env.VITE_API_BASE_URL as string | undefined)?.replace(/\/$/, '') || ''
  const rel = withBase(`/api/v1${path}`)
  if (!apiBase) return rel
  return `${apiBase}${rel.startsWith('/') ? rel : `/${rel}`}`
}

// Full-page URL that starts Google/Microsoft OAuth on the API.
export function oauthStartUrl(provider: 'google' | 'microsoft'): string {
  return apiUrl(`/auth/oauth/${provider}`)
}

async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    ...(options.headers as Record<string, string> | undefined),
  }

  const token = getToken()
  if (token) {
    headers.Authorization = `Bearer ${token}`
  }

  const res = await fetch(apiUrl(path), { ...options, headers })

  if (res.status === 401) {
    clearAuth()
    window.location.href = `${(import.meta.env.BASE_URL || '/').replace(/\/$/, '')}/login`
    throw new Error(t('api.unauthorized'))
  }

  if (!res.ok) {
    const body = await res.json().catch(() => ({ error: res.statusText }))
    throw new Error(body.error || t('api.requestFailed'))
  }

  if (res.status === 204) {
    return undefined as T
  }

  return res.json()
}

export const api = {
  login: (identifier: string, password: string) =>
    request<LoginResponse>('/auth/login', {
      method: 'POST',
      body: JSON.stringify({ email: identifier, username: identifier, password }),
    }),

  register: (payload: RegisterPayload) =>
    request<LoginResponse>('/auth/register', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),

  getAuthProviders: () => request<AuthProviders>('/auth/providers'),

  listUsers: (params: { q?: string; role?: string; is_active?: boolean } = {}) => {
    const q = new URLSearchParams()
    if (params.q) q.set('q', params.q)
    if (params.role) q.set('role', params.role)
    if (params.is_active != null) q.set('is_active', String(params.is_active))
    const suffix = q.toString() ? `?${q}` : ''
    return request<ManagedUser[]>(`/users${suffix}`)
  },

  createUser: (payload: CreateUserPayload) =>
    request<ManagedUser>('/users', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),

  updateUser: (id: string, payload: UpdateUserPayload) =>
    request<ManagedUser>(`/users/${id}`, {
      method: 'PATCH',
      body: JSON.stringify(payload),
    }),

  resetUserPassword: (id: string, password: string) =>
    request<void>(`/users/${id}/password`, {
      method: 'POST',
      body: JSON.stringify({ password }),
    }),

  listUserLoginHistory: (id: string, limit = 50) =>
    request<UserLoginRecord[]>(`/users/${id}/login-history?limit=${limit}`),

  listApiKeys: () => request<ApiKeyRecord[]>('/auth/api-keys'),

  createApiKey: (name: string) =>
    request<CreatedApiKey>('/auth/api-keys', {
      method: 'POST',
      body: JSON.stringify({ name }),
    }),

  revokeApiKey: (id: string) =>
    request<void>(`/auth/api-keys/${id}`, { method: 'DELETE' }),

  transform: (payload: Record<string, unknown>) =>
    request<TransformResult>('/transform', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),

  getTransformOptions: () => request<TransformOptions>('/transform/options'),

  getHistory: (params: {
    sort_by?: string
    sort_order?: string
    type?: string | string[]
    from?: string
    to?: string
    limit?: number
    offset?: number
  }) => {
    const q = new URLSearchParams()
    if (params.sort_by) q.set('sort_by', params.sort_by)
    if (params.sort_order) q.set('sort_order', params.sort_order)
    if (params.type != null) {
      const types = Array.isArray(params.type)
        ? params.type.filter(Boolean)
        : params.type
          ? [params.type]
          : []
      if (types.length) q.set('type', types.join(','))
    }
    if (params.from) q.set('from', params.from)
    if (params.to) q.set('to', params.to)
    if (params.limit != null) q.set('limit', String(params.limit))
    if (params.offset != null) q.set('offset', String(params.offset))
    return request<HistoryPage>(`/history?${q}`)
  },

  createQuiz: (payload: { count: number }) =>
    request<QuizResponse>('/quiz', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),

  getHistoryItem: (id: string) => request<HistoryRecord>(`/history/${id}`),

  deleteHistory: (id: string) =>
    request<void>(`/history/${id}`, { method: 'DELETE' }),

  setReaction: (id: string, value: number) =>
    request<ReactionResult>(`/history/${id}/reaction`, {
      method: 'PUT',
      body: JSON.stringify({ value }),
    }),

  getStats: () => request<StatsResponse>('/stats'),

  getInstructions: () => request<Instruction[]>('/instructions'),

  getInstruction: (key: string) => request<Instruction>(`/instructions/${key}`),

  createInstruction: (payload: CreateInstructionPayload) =>
    request<Instruction>('/instructions', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),

  updateInstruction: (key: string, content: string) =>
    request<Instruction>(`/instructions/${key}`, {
      method: 'PUT',
      body: JSON.stringify({ content }),
    }),

  getSettings: () => request<AppSettings>('/settings'),

  updateSettings: (payload: Partial<AppSettings>) =>
    request<AppSettings>('/settings', {
      method: 'PATCH',
      body: JSON.stringify(payload),
    }),

  searchModels: (q: string) => {
    const params = new URLSearchParams()
    if (q) params.set('q', q)
    return request<OpenRouterModel[]>(`/settings/models?${params}`)
  },

  getCredits: () => request<CreditsInfo>('/settings/credits'),

  clearData: () => request<void>('/settings/data', { method: 'DELETE' }),
}

export interface TransformResult {
  id: string
  type: string
  type_display: string
  input_text: string
  result_text: string
  model: string
  instruction_key: string
  created_at?: string
  formatted_date: string
  likes: number
  dislikes: number
  my_reaction: number
}

export interface ReactionResult {
  likes: number
  dislikes: number
  my_reaction: number
}

export interface OptionItem {
  value: string
  label: string
}

export interface ModeOption {
  value: string
  label: string
  topics?: OptionItem[]
}

export interface DirectionOption {
  value: string
  label: string
  modes: ModeOption[]
}

export interface OperationOption {
  value: string
  label: string
  directions?: DirectionOption[]
  styles?: OptionItem[]
  languages?: OptionItem[]
}

export interface TransformOptions {
  operations: OperationOption[]
}

export interface CreateInstructionPayload {
  operation: string
  direction?: string
  mode?: string
  topic?: string
  style?: string
  language?: string
  content?: string
}

export interface HistoryPage {
  items: HistoryRecord[]
  total: number
  limit: number
  offset: number
}

export interface HistoryRecord {
  id: string
  type: string
  type_display: string
  mode?: string
  input_text: string
  result_text: string
  model: string
  instruction_key: string
  metadata?: Record<string, string>
  created_at?: string
  formatted_date: string
  likes: number
  dislikes: number
  my_reaction: number
}

export interface QuizQuestion {
  history_id: string
  type: string
  type_display: string
  prompt: string
  answer: string
}

export interface QuizResponse {
  questions: QuizQuestion[]
}

export interface StatsBucket {
  simplify: number
  en_fa: number
  fa_en: number
  term: number
  refine: number
  symptoms: number
  compare: number
  grammar: number
  total: number
}

export interface StatsResponse {
  today: StatsBucket
  yesterday: StatsBucket
  week: StatsBucket
  month: StatsBucket
  all_time: StatsBucket
}

export interface Instruction {
  key: string
  content: string
  updated_at: string
}

export interface AppSettings {
  openrouter_api_key: string
  gemini_api_key: string
  opencode_go_api_key: string
  api_provider: 'openrouter' | 'gemini' | 'opencode_go'
  model_name: string
  updated_at: string
}

export interface OpenRouterModel {
  id: string
  name: string
  context_length: number
}

export interface CreditsInfo {
  source: 'credits' | 'key'
  remaining: number | null
  total_credits: number | null
  total_usage: number | null
  limit_remaining: number | null
  usage: number | null
}

export interface LoginResponse {
  token: string
  user_id: string
  username: string
  email: string
  first_name: string
  last_name: string
  role: UserRole
  is_active: boolean
}

export interface RegisterPayload {
  email: string
  first_name: string
  last_name: string
  password: string
}

export interface AuthProviders {
  email: boolean
  google: boolean
  microsoft: boolean
}

export interface ManagedUser {
  id: string
  username: string
  email: string
  first_name: string
  last_name: string
  role: UserRole
  is_active: boolean
  auth_provider?: string
  email_verified?: boolean
  created_at: string
  updated_at: string
  last_login_at?: string
  last_login_ip?: string
  last_login_user_agent?: string
  login_count?: number
}

export interface UserLoginRecord {
  id: string
  user_id?: string
  ip_address: string
  user_agent: string
  auth_provider: string
  successful: boolean
  created_at: string
}

export interface ApiKeyRecord {
  id: string
  user_id: string
  name: string
  key_prefix: string
  last_used_at?: string
  created_at: string
}

// The plaintext key is returned only once, at creation time.
export interface CreatedApiKey extends ApiKeyRecord {
  key: string
}

export interface CreateUserPayload {
  email: string
  first_name: string
  last_name: string
  password: string
  role: UserRole
  is_active?: boolean
}

export interface UpdateUserPayload {
  email?: string
  first_name?: string
  last_name?: string
  role?: UserRole
  is_active?: boolean
}
