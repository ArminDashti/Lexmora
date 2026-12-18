import { Hono } from 'hono'
import { cors } from 'hono/cors'
import bcrypt from 'bcryptjs'
import { createToken, ensureDefaultUser, hashPassword, validateToken, verifyPassword } from './auth'
import * as openrouter from './openrouter'
import { createQuiz } from './quiz'
import { ensureDefaultInstructions, ensureSettingsRow } from './seed'
import { buildInstructionKey, getTransformOptions, transform, type TransformRequest } from './transform'
import type { Env, HistoryRow, HistoryType, InstructionRow, SettingsRow, UserRow } from './types'
import { enrichHistory, HISTORY_TYPE_DISPLAY } from './types'
import { ensureSeeded, loadState, mutateState, nowIso, type State } from './store'

type Vars = { userId: string; username: string; role: string }

const app = new Hono<{ Bindings: Env; Variables: Vars }>()

async function bootstrap(env: Env) {
  if (!env.JWT_SECRET) throw new Error('JWT_SECRET is required')
  await ensureSettingsRow(env)
  await ensureDefaultInstructions(env)
  await ensureDefaultUser(env)
  await ensureSeeded(env)
}

app.use('*', async (c, next) => {
  await bootstrap(c.env)
  await next()
})

app.use('*', async (c, next) => {
  const origins = (c.env.CORS_ORIGINS || '')
    .split(',')
    .map((s) => s.trim())
    .filter(Boolean)
  const handler = cors({
    origin: (origin) => {
      if (!origin) return origins[0] || '*'
      if (origins.includes(origin)) return origin
      if (origin.endsWith('.workers.dev') && (origin.includes('lexmora.armindashti') || origin.includes('lexmora-webui'))) return origin
      if (origins.includes('*')) return origin
      return origins[0] || ''
    },
    allowMethods: ['GET', 'POST', 'PUT', 'PATCH', 'DELETE', 'OPTIONS'],
    allowHeaders: ['Authorization', 'Content-Type'],
    credentials: true,
  })
  return handler(c, next)
})

function apiError(error: string, code: string, status: number) {
  return Response.json({ error, code }, { status })
}

function mapError(err: unknown): Response {
  const message = err instanceof Error ? err.message : String(err)
  if (message.includes('invalid username or password')) return apiError(message, 'INVALID_CREDENTIALS', 401)
  if (message.includes('not found') && !message.includes('instruction not found for key')) return apiError(message, 'NOT_FOUND', 404)
  if (message.includes('not configured')) return apiError(message, 'VALIDATION_ERROR', 400)
  if (message.includes('openrouter') || message.includes('opencode')) return apiError(message, 'OPENROUTER_ERROR', 502)
  if (
    message.includes('required') || message.includes('invalid') || message.includes('not found for key') ||
    message.includes('not enough') || message.includes('already exists') || message.includes('unauthorized')
  ) {
    return apiError(message, 'VALIDATION_ERROR', 400)
  }
  return apiError(message, 'INTERNAL_ERROR', 500)
}

function bool(v: unknown): boolean {
  return v === true || v === 1 || v === '1' || v === 'true'
}

function userDTO(u: Record<string, unknown>) {
  return {
    id: u.id,
    username: u.username ?? '',
    email: u.email ?? '',
    first_name: u.first_name ?? '',
    last_name: u.last_name ?? '',
    role: u.role ?? 'user',
    is_active: u.is_active === undefined ? true : bool(u.is_active),
    auth_provider: u.auth_provider ?? 'password',
    email_verified: bool(u.email_verified),
    created_at: u.created_at ?? '',
    updated_at: u.updated_at ?? '',
    last_login_at: u.last_login_at ?? undefined,
    last_login_ip: u.last_login_ip ?? undefined,
    last_login_user_agent: u.last_login_user_agent ?? undefined,
    login_count: Number(u.login_count ?? 0),
  }
}

function newUserRow(input: {
  username: string
  email: string
  firstName: string
  lastName: string
  passwordHash: string
  role?: string
  isActive?: boolean
}): Record<string, unknown> {
  const now = nowIso()
  return {
    id: crypto.randomUUID(),
    username: input.username,
    password_hash: input.passwordHash,
    created_at: now,
    email: input.email,
    first_name: input.firstName,
    last_name: input.lastName,
    role: input.role === 'admin' ? 'admin' : 'user',
    is_active: input.isActive === false ? 0 : 1,
    updated_at: now,
    last_login_at: null,
    auth_provider: 'password',
    oauth_subject: '',
    email_verified: 0,
    daily_limit: 0,
    weekly_limit: 0,
    access_initialized: 0,
    last_login_ip: '',
    last_login_user_agent: '',
    login_count: 0,
  }
}

function findUser(state: State, identifier: string): UserRow | undefined {
  const id = identifier.trim().toLowerCase()
  if (!id) return undefined
  return state.users.find((u) => String(u.username).toLowerCase() === id || String((u as unknown as Record<string, unknown>).email ?? '').toLowerCase() === id)
}

function loginResponse(user: UserRow, token: string) {
  const u = user as unknown as Record<string, unknown>
  return {
    token,
    user_id: user.id,
    username: user.username,
    email: u.email ?? '',
    first_name: u.first_name ?? '',
    last_name: u.last_name ?? '',
    role: u.role ?? 'user',
    is_active: u.is_active === undefined ? true : bool(u.is_active),
  }
}

async function recordLogin(env: Env, user: UserRow, successful: boolean, req: Request) {
  await mutateState(env, (s) => {
    const row = s.users.find((u) => u.id === user.id) as unknown as Record<string, unknown> | undefined
    const now = nowIso()
    const ip = req.headers.get('x-forwarded-for') || req.headers.get('cf-connecting-ip') || ''
    const ua = req.headers.get('user-agent') || ''
    if (row) {
      row.updated_at = now
      if (successful) {
        row.last_login_at = now
        row.last_login_ip = ip
        row.last_login_user_agent = ua
        row.login_count = Number(row.login_count ?? 0) + 1
      }
    }
    s.user_login_history.push({
      id: crypto.randomUUID(),
      user_id: user.id,
      ip_address: ip,
      user_agent: ua,
      auth_provider: 'password',
      successful: successful ? 1 : 0,
      created_at: now,
    })
  })
}

async function requireAuth(
  c: { req: { header: (n: string) => string | undefined }; env: Env; set: (k: keyof Vars, v: string) => void },
) {
  const header = c.req.header('Authorization') || ''
  const token = header.startsWith('Bearer ') ? header.slice(7) : ''
  if (!token) throw new Error('unauthorized')
  const claims = await validateToken(c.env, token)
  c.set('userId', claims.user_id)
  c.set('username', claims.username)
  const state = await loadState(c.env)
  const u = state.users.find((x) => x.id === claims.user_id) as unknown as Record<string, unknown> | undefined
  c.set('role', String(u?.role ?? 'user'))
}

const auth = new Hono<{ Bindings: Env; Variables: Vars }>()
auth.use('*', async (c, next) => {
  try {
    await requireAuth(c)
    await next()
  } catch {
    return apiError('Unauthorized', 'UNAUTHORIZED', 401)
  }
})

function reactionsFor(state: State, historyId: string, userId?: string) {
  const rows = state.history_reactions.filter((r) => r.history_id === historyId)
  const likes = rows.filter((r) => Number(r.value) === 1).length
  const dislikes = rows.filter((r) => Number(r.value) === -1).length
  const mine = userId ? rows.find((r) => r.user_id === userId) : undefined
  return { likes, dislikes, my_reaction: mine ? Number(mine.value) : 0 }
}

function enrichWithReactions(state: State, row: HistoryRow, userId?: string) {
  return { ...enrichHistory(row), ...reactionsFor(state, row.id, userId) }
}

app.get('/api/v1/health', (c) => c.json({ status: 'ok' }))

app.get('/api/v1/auth/providers', (c) => c.json({ email: true, google: false, microsoft: false }))

app.post('/api/v1/auth/login', async (c) => {
  try {
    const body = await c.req.json<{ username?: string; email?: string; password?: string }>()
    const identifier = (body.email || body.username || '').trim()
    const password = body.password || ''
    if (!identifier || !password) throw new Error('email and password required')
    const state = await loadState(c.env)
    const user = findUser(state, identifier)
    if (!user || !(await verifyPassword(password, user.password_hash))) {
      if (user) await recordLogin(c.env, user, false, c.req.raw)
      throw new Error('invalid username or password')
    }
    if ((user as unknown as Record<string, unknown>).is_active !== undefined && !bool((user as unknown as Record<string, unknown>).is_active)) {
      throw new Error('account is inactive')
    }
    const token = await createToken(c.env, user)
    await recordLogin(c.env, user, true, c.req.raw)
    return c.json(loginResponse(user, token))
  } catch (err) {
    return mapError(err)
  }
})

app.post('/api/v1/auth/register', async (c) => {
  try {
    const body = await c.req.json<{ email?: string; first_name?: string; last_name?: string; password?: string }>()
    const email = (body.email || '').trim().toLowerCase()
    const firstName = (body.first_name || '').trim()
    const lastName = (body.last_name || '').trim()
    const password = body.password || ''
    if (!email || !firstName || !lastName || !password) throw new Error('email, first_name, last_name and password are required')
    const state = await loadState(c.env)
    if (state.users.some((u) => String((u as unknown as Record<string, unknown>).email ?? '').toLowerCase() === email || u.username.toLowerCase() === email)) {
      throw new Error('user already exists')
    }
    const row = newUserRow({
      username: email,
      email,
      firstName,
      lastName,
      passwordHash: await hashPassword(password),
      role: 'user',
      isActive: true,
    })
    const user = row as unknown as UserRow
    await mutateState(c.env, (s) => { s.users.push(user) })
    const token = await createToken(c.env, user)
    await recordLogin(c.env, user, true, c.req.raw)
    return c.json(loginResponse(user, token), 201)
  } catch (err) {
    return mapError(err)
  }
})

auth.get('/auth/me', async (c) => {
  const state = await loadState(c.env)
  const user = state.users.find((u) => u.id === c.get('userId'))
  if (!user) return apiError('not found', 'NOT_FOUND', 404)
  return c.json(userDTO(user as unknown as Record<string, unknown>))
})

auth.get('/auth/api-keys', async (c) => {
  const state = await loadState(c.env)
  const keys = state.api_keys
    .filter((k) => k.user_id === c.get('userId') && !k.revoked_at)
    .map((k) => ({ id: k.id, user_id: k.user_id, name: k.name ?? '', key_prefix: k.key_prefix ?? '', last_used_at: k.last_used_at ?? undefined, created_at: k.created_at ?? '' }))
  return c.json(keys)
})

auth.post('/auth/api-keys', async (c) => {
  try {
    const body = await c.req.json<{ name?: string }>().catch(() => ({} as { name?: string }))
    const raw = `lm_${crypto.randomUUID().replace(/-/g, '')}${crypto.randomUUID().replace(/-/g, '')}`
    const hashBuf = await crypto.subtle.digest('SHA-256', new TextEncoder().encode(raw))
    const keyHash = Array.from(new Uint8Array(hashBuf), (b) => b.toString(16).padStart(2, '0')).join('')
    const record = {
      id: crypto.randomUUID(),
      user_id: c.get('userId'),
      name: (body.name || '').trim(),
      key_hash: keyHash,
      key_prefix: raw.slice(0, 10),
      created_at: nowIso(),
      last_used_at: null,
      revoked_at: null,
    }
    await mutateState(c.env, (s) => { s.api_keys.push(record) })
    return c.json({ id: record.id, user_id: record.user_id, name: record.name, key_prefix: record.key_prefix, created_at: record.created_at, key: raw }, 201)
  } catch (err) {
    return mapError(err)
  }
})

auth.delete('/auth/api-keys/:id', async (c) => {
  const id = c.req.param('id')
  const found = await mutateState(c.env, (s) => {
    const row = s.api_keys.find((k) => k.id === id && k.user_id === c.get('userId'))
    if (!row) return false
    row.revoked_at = nowIso()
    return true
  })
  if (!found) return apiError('not found', 'NOT_FOUND', 404)
  return c.body(null, 204)
})

auth.post('/transform', async (c) => {
  try {
    const body = (await c.req.json()) as TransformRequest
    return c.json(await transform(c.env, body))
  } catch (err) {
    return mapError(err)
  }
})

auth.get('/transform/options', async (c) => {
  try {
    return c.json(await getTransformOptions(c.env))
  } catch (err) {
    return mapError(err)
  }
})

auth.get('/history', async (c) => {
  try {
    const sortBy = (c.req.query('sort_by') || 'datetime').toLowerCase()
    const sortAsc = (c.req.query('sort_order') || 'desc').toLowerCase() === 'asc'
    let limit = Number(c.req.query('limit') || 50)
    let offset = Number(c.req.query('offset') || 0)
    if (!Number.isFinite(limit) || limit <= 0) limit = 50
    if (limit > 200) limit = 200
    if (!Number.isFinite(offset) || offset < 0) offset = 0
    const types = (c.req.queries('type') || []).flatMap((t) => t.split(',')).map((t) => t.trim()).filter(Boolean)
    const from = c.req.query('from')?.trim()
    const to = c.req.query('to')?.trim()
    let toExclusive = ''
    if (to) {
      const d = new Date(`${to}T00:00:00.000Z`)
      d.setUTCDate(d.getUTCDate() + 1)
      toExclusive = d.toISOString()
    }
    const state = await loadState(c.env)
    let list = state.history.filter((row) => {
      if (types.length && !types.includes(row.type)) return false
      if (from && row.created_at < `${from}T00:00:00.000Z`) return false
      if (toExclusive && row.created_at >= toExclusive) return false
      return true
    })
    const sortKey = (row: HistoryRow): string => {
      if (sortBy === 'type') return row.type
      if (sortBy === 'mode') return row.instruction_key
      if (sortBy === 'model') return row.model
      return row.created_at || ''
    }
    list.sort((a, b) => {
      const av = sortKey(a), bv = sortKey(b)
      if (av === bv) return 0
      return (av < bv ? -1 : 1) * (sortAsc ? 1 : -1)
    })
    const total = list.length
    list = list.slice(offset, offset + limit)
    return c.json({ items: list.map((row) => enrichWithReactions(state, row, c.get('userId'))), total, limit, offset })
  } catch (err) {
    return mapError(err)
  }
})

auth.get('/history/:id', async (c) => {
  const state = await loadState(c.env)
  const row = state.history.find((x) => x.id === c.req.param('id'))
  if (!row) return apiError('not found', 'NOT_FOUND', 404)
  return c.json(enrichWithReactions(state, row, c.get('userId')))
})

auth.delete('/history/:id', async (c) => {
  const id = c.req.param('id')
  const deleted = await mutateState(c.env, (s) => {
    const before = s.history.length
    s.history = s.history.filter((x) => x.id !== id)
    s.history_reactions = s.history_reactions.filter((r) => r.history_id !== id)
    return s.history.length !== before
  })
  if (!deleted) return apiError('not found', 'NOT_FOUND', 404)
  return c.body(null, 204)
})

auth.put('/history/:id/reaction', async (c) => {
  const id = c.req.param('id')
  let body: { value?: number } = {}
  try { body = await c.req.json() } catch { return apiError('invalid body', 'VALIDATION_ERROR', 400) }
  const value = Number(body.value)
  if (value !== -1 && value !== 1) return apiError('value must be 1 or -1', 'VALIDATION_ERROR', 400)
  const uid = c.get('userId')
  const result = await mutateState(c.env, (s) => {
    if (!s.history.some((h) => h.id === id)) return null
    const existing = s.history_reactions.find((r) => r.history_id === id && r.user_id === uid)
    if (existing && Number(existing.value) === value) {
      s.history_reactions = s.history_reactions.filter((r) => !(r.history_id === id && r.user_id === uid))
    } else if (existing) {
      existing.value = value
      existing.updated_at = nowIso()
    } else {
      s.history_reactions.push({ history_id: id, user_id: uid, value, created_at: nowIso(), updated_at: nowIso() })
    }
    return reactionsFor(s, id, uid)
  })
  if (!result) return apiError('not found', 'NOT_FOUND', 404)
  return c.json(result)
})

auth.post('/quiz', async (c) => {
  try {
    const body = await c.req.json<{ count?: number }>()
    return c.json(await createQuiz(c.env, Number(body.count)))
  } catch (err) {
    return mapError(err)
  }
})

function addToBucket(b: Record<string, number>, type: HistoryType, count: number) {
  b.total += count
  switch (type) {
    case 'simplify': b.simplify += count; break
    case 'en_fa': b.en_fa += count; break
    case 'fa_en': b.fa_en += count; break
    case 'term_en': case 'term_fa': b.term += count; break
    case 'refine': b.refine += count; break
    case 'symptoms': b.symptoms += count; break
    case 'compare_en': case 'compare_fa': b.compare += count; break
    case 'grammar_en': case 'grammar_fa': b.grammar += count; break
  }
}

function startOfDayISO(d = new Date()) {
  return new Date(Date.UTC(d.getUTCFullYear(), d.getUTCMonth(), d.getUTCDate())).toISOString()
}

auth.get('/stats', async (c) => {
  try {
    const state = await loadState(c.env)
    const countByPeriod = (since?: string, until?: string) => {
      const bucket: Record<string, number> = { simplify: 0, en_fa: 0, fa_en: 0, term: 0, refine: 0, symptoms: 0, compare: 0, grammar: 0, total: 0 }
      const counts = new Map<string, number>()
      for (const row of state.history) {
        if (since && row.created_at < since) continue
        if (until && row.created_at >= until) continue
        counts.set(row.type, (counts.get(row.type) ?? 0) + 1)
      }
      for (const [type, n] of counts) addToBucket(bucket, type as HistoryType, n)
      return bucket
    }
    const now = new Date()
    const startToday = startOfDayISO(now)
    const startYesterday = new Date(startToday); startYesterday.setUTCDate(startYesterday.getUTCDate() - 1)
    const startWeek = new Date(startToday); startWeek.setUTCDate(startWeek.getUTCDate() - 6)
    const startMonth = new Date(Date.UTC(now.getUTCFullYear(), now.getUTCMonth(), 1)).toISOString()
    return c.json({
      today: countByPeriod(startToday),
      yesterday: countByPeriod(startYesterday.toISOString(), startToday),
      week: countByPeriod(startWeek.toISOString()),
      month: countByPeriod(startMonth),
      all_time: countByPeriod(),
    })
  } catch (err) {
    return mapError(err)
  }
})

auth.get('/instructions', async (c) => {
  const state = await loadState(c.env)
  const rows = [...state.instructions].sort((a, b) => a.key.localeCompare(b.key)).map((x) => ({ key: x.key, content: x.content, updated_at: x.updated_at }))
  return c.json(rows)
})

auth.post('/instructions', async (c) => {
  try {
    const body = await c.req.json<{ operation?: string; direction?: string; mode?: string; style?: string; language?: string; content?: string }>()
    const key = await buildInstructionKey(body)
    const content = (body.content || '').trim() || 'You are a careful language assistant.'
    const row: InstructionRow = { key, content, updated_at: nowIso() }
    await mutateState(c.env, (s) => {
      const existing = s.instructions.find((x) => x.key === key)
      if (existing) { existing.content = content; existing.updated_at = row.updated_at }
      else s.instructions.push(row)
    })
    return c.json(row)
  } catch (err) {
    return mapError(err)
  }
})

auth.get('/instructions/:key', async (c) => {
  const state = await loadState(c.env)
  const row = state.instructions.find((x) => x.key === c.req.param('key'))
  if (!row) return apiError('not found', 'NOT_FOUND', 404)
  return c.json({ key: row.key, content: row.content, updated_at: row.updated_at })
})

auth.put('/instructions/:key', async (c) => {
  try {
    const key = c.req.param('key')
    const body = await c.req.json<{ content?: string }>()
    const content = body.content ?? ''
    const row: InstructionRow = { key, content, updated_at: nowIso() }
    await mutateState(c.env, (s) => {
      const existing = s.instructions.find((x) => x.key === key)
      if (existing) { existing.content = content; existing.updated_at = row.updated_at }
      else s.instructions.push(row)
    })
    return c.json(row)
  } catch (err) {
    return mapError(err)
  }
})

auth.get('/settings', async (c) => {
  const state = await loadState(c.env)
  const s = state.app_settings
  return c.json({
    openrouter_api_key: s.openrouter_api_key ?? '',
    gemini_api_key: s.gemini_api_key ?? '',
    opencode_go_api_key: s.opencode_go_api_key ?? '',
    api_provider: s.api_provider ?? 'openrouter',
    model_name: s.model_name,
    updated_at: s.updated_at ?? '',
  })
})

auth.patch('/settings', async (c) => {
  try {
    const body = await c.req.json<Partial<SettingsRow>>()
    const updated = await mutateState(c.env, (s) => {
      const cur = s.app_settings
      if (body.openrouter_api_key !== undefined) cur.openrouter_api_key = body.openrouter_api_key
      if (body.gemini_api_key !== undefined) cur.gemini_api_key = body.gemini_api_key
      if (body.opencode_go_api_key !== undefined) cur.opencode_go_api_key = body.opencode_go_api_key
      if (body.api_provider !== undefined) cur.api_provider = body.api_provider
      if (body.model_name !== undefined) cur.model_name = body.model_name
      cur.updated_at = nowIso()
      return { ...cur }
    })
    return c.json({
      openrouter_api_key: updated.openrouter_api_key ?? '',
      gemini_api_key: updated.gemini_api_key ?? '',
      opencode_go_api_key: updated.opencode_go_api_key ?? '',
      api_provider: updated.api_provider ?? 'openrouter',
      model_name: updated.model_name,
      updated_at: updated.updated_at ?? '',
    })
  } catch (err) {
    return mapError(err)
  }
})

auth.delete('/settings/data', async (c) => {
  await mutateState(c.env, (s) => {
    s.history = []
    s.history_reactions = []
  })
  return c.body(null, 204)
})

auth.get('/settings/models', async (c) => {
  try {
    const state = await loadState(c.env)
    const s = state.app_settings
    if ((s.api_provider || 'openrouter') === 'openrouter') {
      if (!s.openrouter_api_key?.trim()) throw new Error('openrouter API key is not configured')
      const q = c.req.query('q') || ''
      return c.json(await openrouter.listModels(s.openrouter_api_key, q, 50))
    }
    if ((s.api_provider || '') === 'opencode_go') {
      if (!s.opencode_go_api_key?.trim()) throw new Error('opencode go API key is not configured')
      const q = (c.req.query('q') || '').toLowerCase()
      const res = await fetch('https://opencode.ai/zen/go/v1/models', { headers: { Authorization: `Bearer ${s.opencode_go_api_key}`, 'User-Agent': 'lexmora-api/1.0' } })
      if (!res.ok) throw new Error(`opencode go status ${res.status}`)
      const data = (await res.json()) as { data?: { id: string; name?: string; context_length?: number }[] }
      return c.json((data.data ?? []).filter((m) => !q || m.id.toLowerCase().includes(q)).slice(0, 500).map((m) => ({ id: m.id, name: m.name || m.id, context_length: m.context_length ?? 0 })))
    }
    throw new Error('model search is only available for OpenRouter and OpenCode Go')
  } catch (err) {
    return mapError(err)
  }
})

auth.get('/settings/credits', async (c) => {
  try {
    const state = await loadState(c.env)
    const key = state.app_settings.openrouter_api_key
    if (!key?.trim()) throw new Error('openrouter API key is not configured')
    return c.json(await openrouter.getCredits(key))
  } catch (err) {
    return mapError(err)
  }
})

auth.get('/users', async (c) => {
  const state = await loadState(c.env)
  const q = (c.req.query('q') || '').trim().toLowerCase()
  const role = c.req.query('role') || ''
  const activeParam = c.req.query('is_active')
  let rows = state.users.map((u) => u as unknown as Record<string, unknown>)
  if (q) rows = rows.filter((u) => String(u.username ?? '').toLowerCase().includes(q) || String(u.email ?? '').toLowerCase().includes(q) || String(u.first_name ?? '').toLowerCase().includes(q) || String(u.last_name ?? '').toLowerCase().includes(q))
  if (role) rows = rows.filter((u) => String(u.role ?? 'user') === role)
  if (activeParam === 'true') rows = rows.filter((u) => bool(u.is_active))
  if (activeParam === 'false') rows = rows.filter((u) => !bool(u.is_active))
  return c.json(rows.map(userDTO))
})

auth.post('/users', async (c) => {
  try {
    const body = await c.req.json<{ email?: string; first_name?: string; last_name?: string; username?: string; password?: string; role?: string; is_active?: boolean }>()
    const email = (body.email || '').trim().toLowerCase()
    const firstName = (body.first_name || '').trim()
    const lastName = (body.last_name || '').trim()
    const password = body.password || ''
    if (!email || !firstName || !lastName || !password) throw new Error('email, first_name, last_name and password are required')
    const row = newUserRow({ username: (body.username || email).trim(), email, firstName, lastName, passwordHash: await hashPassword(password), role: body.role, isActive: body.is_active })
    const state = await loadState(c.env)
    if (state.users.some((u) => String((u as unknown as Record<string, unknown>).email ?? '').toLowerCase() === email || u.username.toLowerCase() === String(row.username).toLowerCase())) throw new Error('user already exists')
    const user = row as unknown as UserRow
    await mutateState(c.env, (s) => { s.users.push(user) })
    return c.json(userDTO(row), 201)
  } catch (err) {
    return mapError(err)
  }
})

auth.patch('/users/:id', async (c) => {
  try {
    const id = c.req.param('id')
    const body = await c.req.json<{ email?: string; first_name?: string; last_name?: string; role?: string; is_active?: boolean }>()
    const result = await mutateState(c.env, (s) => {
      const row = s.users.find((u) => u.id === id) as unknown as Record<string, unknown> | undefined
      if (!row) return null
      if (body.email !== undefined) row.email = body.email.trim()
      if (body.first_name !== undefined) row.first_name = body.first_name
      if (body.last_name !== undefined) row.last_name = body.last_name
      if (body.role !== undefined) row.role = body.role
      if (body.is_active !== undefined) row.is_active = body.is_active ? 1 : 0
      row.updated_at = nowIso()
      return { ...row }
    })
    if (!result) return apiError('not found', 'NOT_FOUND', 404)
    return c.json(userDTO(result))
  } catch (err) {
    return mapError(err)
  }
})

auth.post('/users/:id/password', async (c) => {
  try {
    const id = c.req.param('id')
    const body = await c.req.json<{ password?: string }>()
    if (!body.password) throw new Error('password is required')
    const hash = await hashPassword(body.password)
    const found = await mutateState(c.env, (s) => {
      const row = s.users.find((u) => u.id === id)
      if (!row) return false
      row.password_hash = hash
      ;(row as unknown as Record<string, unknown>).updated_at = nowIso()
      return true
    })
    if (!found) return apiError('not found', 'NOT_FOUND', 404)
    return c.body(null, 204)
  } catch (err) {
    return mapError(err)
  }
})

auth.get('/users/:id/login-history', async (c) => {
  const state = await loadState(c.env)
  const limit = Math.min(Math.max(Number(c.req.query('limit') || 50), 1), 200)
  const rows = state.user_login_history
    .filter((r) => r.user_id === c.req.param('id'))
    .sort((a, b) => String(b.created_at).localeCompare(String(a.created_at)))
    .slice(0, limit)
    .map((r) => ({ id: r.id, user_id: r.user_id, ip_address: r.ip_address ?? '', user_agent: r.user_agent ?? '', auth_provider: r.auth_provider ?? '', successful: bool(r.successful), created_at: r.created_at ?? '' }))
  return c.json(rows)
})

app.route('/api/v1', auth)

app.notFound((c) => apiError('not found', 'NOT_FOUND', 404))

export default app
