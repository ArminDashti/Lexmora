import type { Env, HistoryRow, SettingsRow, InstructionRow, UserRow } from './types'
import defaults from './instruction-defaults.json'
import bcrypt from 'bcryptjs'

export type State = {
  users: UserRow[]
  app_settings: SettingsRow
  instructions: InstructionRow[]
  history: HistoryRow[]
  api_keys: Record<string, unknown>[]
  history_reactions: Record<string, unknown>[]
  user_instruction_access: Record<string, unknown>[]
  user_login_history: Record<string, unknown>[]
}

const STATE_KEY = 'state'
const SEED_KEY = 'seeded:v1'

const OLD_KEY_MIGRATIONS: Record<string, string> = {
  'en-to-fa-general': 'translate-english-persian-general',
  'en-to-fa-movie': 'translate-english-persian-movie',
  'en-to-fa-formal': 'translate-english-persian-formal',
  'en-to-fa-scientific': 'translate-english-persian-scientific-general',
  'en-to-fa-music': 'translate-english-persian-music',
  'fa-to-en-general': 'translate-persian-english-general',
  'fa-to-en-formal': 'translate-persian-english-formal',
  'fa-to-en-scientific': 'translate-persian-english-scientific-general',
  'simplify-en': 'simplify-english-english',
  'refine-to-everyday': 'refine-english-english-everyday',
  'refine-to-formal': 'refine-english-english-formal',
  'refine-to-slang': 'refine-english-english-slang',
  symptoms: 'symptoms-english-english',
  'term-for-everyday': 'term-english-english-everyday',
  'term-for-formal': 'term-english-english-formal',
  'term-for-slang': 'term-english-english-slang',
  'compare-en': 'compare-english-english',
  'compare-fa': 'compare-persian-persian',
  'grammar-en': 'grammar-english-english',
  'grammar-fa': 'grammar-persian-persian',
}

export function nowIso(): string {
  return new Date().toISOString()
}

export function emptyState(): State {
  return {
    users: [],
    app_settings: {
      openrouter_api_key: '',
      model_name: 'anthropic/claude-3.5-sonnet',
      updated_at: nowIso(),
    },
    instructions: [],
    history: [],
    api_keys: [],
    history_reactions: [],
    user_instruction_access: [],
    user_login_history: [],
  }
}

export async function loadState(env: Env): Promise<State> {
  const raw = await env.DATA.get(STATE_KEY)
  if (!raw) return emptyState()
  const s = JSON.parse(raw) as State
  const base = emptyState()
  if (!Array.isArray(s.users)) s.users = []
  if (!s.app_settings || typeof s.app_settings !== 'object') s.app_settings = base.app_settings
  if (!s.app_settings.model_name) s.app_settings.model_name = 'anthropic/claude-3.5-sonnet'
  if (typeof s.app_settings.openrouter_api_key !== 'string') s.app_settings.openrouter_api_key = ''
  if (!Array.isArray(s.instructions)) s.instructions = []
  if (!Array.isArray(s.history)) s.history = []
  if (!Array.isArray(s.api_keys)) s.api_keys = []
  if (!Array.isArray(s.history_reactions)) s.history_reactions = []
  if (!Array.isArray(s.user_instruction_access)) s.user_instruction_access = []
  if (!Array.isArray(s.user_login_history)) s.user_login_history = []
  return s
}

let writeQueue: Promise<unknown> = Promise.resolve()

export function mutateState<T>(env: Env, fn: (state: State) => T | Promise<T>): Promise<T> {
  const run = writeQueue.then(async () => {
    const state = await loadState(env)
    const result = await fn(state)
    await env.DATA.put(STATE_KEY, JSON.stringify(state))
    return result
  })
  writeQueue = run.catch(() => undefined)
  return run
}

let seededInIsolate = false

export async function ensureSeeded(env: Env): Promise<void> {
  if (seededInIsolate) return
  const flag = await env.DATA.get(SEED_KEY)
  if (flag) {
    seededInIsolate = true
    return
  }
  await mutateState(env, async (state) => {
    for (const [oldKey, newKey] of Object.entries(OLD_KEY_MIGRATIONS)) {
      const old = state.instructions.find((x) => x.key === oldKey)
      if (!old) continue
      if (!state.instructions.some((x) => x.key === newKey)) {
        state.instructions.push({ key: newKey, content: old.content, updated_at: nowIso() })
      }
      state.instructions = state.instructions.filter((x) => x.key !== oldKey)
    }
    for (const [key, content] of Object.entries(defaults as Record<string, string>)) {
      if (!state.instructions.some((x) => x.key === key)) {
        state.instructions.push({ key, content, updated_at: nowIso() })
      }
    }
    if (!state.users.length) {
      const username = env.DEFAULT_USERNAME || 'armin'
      const password = env.DEFAULT_PASSWORD || 'dopadopa123'
      state.users.push({
        id: crypto.randomUUID(),
        username,
        password_hash: await bcrypt.hash(password, 10),
        created_at: nowIso(),
      })
    }
  })
  await env.DATA.put(SEED_KEY, '1')
  seededInIsolate = true
}
