export type Env = {
  DATA: KVNamespace
  JWT_SECRET: string
  DEFAULT_USERNAME?: string
  DEFAULT_PASSWORD?: string
  CORS_ORIGINS?: string
}

export type HistoryType =
  | 'simplify'
  | 'en_fa'
  | 'fa_en'
  | 'term_en'
  | 'term_fa'
  | 'refine'
  | 'symptoms'
  | 'compare_en'
  | 'compare_fa'
  | 'grammar_en'
  | 'grammar_fa'

export const HISTORY_TYPE_DISPLAY: Record<HistoryType, string> = {
  simplify: 'Simplify',
  en_fa: 'English-Persian',
  fa_en: 'Persian-English',
  term_en: 'Term English',
  term_fa: 'Term Persian',
  refine: 'Refine',
  symptoms: 'Symptoms',
  compare_en: 'Compare English',
  compare_fa: 'Compare Persian',
  grammar_en: 'Grammar English',
  grammar_fa: 'Grammar Persian',
}

export type UserRow = {
  id: string
  username: string
  password_hash: string
  created_at: string
}

export type SettingsRow = {
  openrouter_api_key: string
  model_name: string
  updated_at: string
  gemini_api_key?: string
  opencode_go_api_key?: string
  api_provider?: string
}

export type InstructionRow = {
  key: string
  content: string
  updated_at: string
}

export type HistoryRow = {
  id: string
  type: HistoryType
  input_text: string
  result_text: string
  model: string
  instruction_key: string
  metadata: string | null
  created_at: string
  quiz_shown_count?: number
}

export function formatDateTime(iso: string): string {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getUTCFullYear()}:${pad(d.getUTCMonth() + 1)}:${pad(d.getUTCDate())} ${pad(d.getUTCHours())}:${pad(d.getUTCMinutes())}`
}

// historyMode derives the display mode from the instruction key, e.g.
// translate-english-persian-scientific-aerospace -> "Scientific · Aerospace",
// refine-english-english-formal -> "Formal". Empty when the key has no mode segment.
export function historyMode(key: string): string {
  const parts = (key ?? '').trim().split('-')
  let segment = ''
  let topic = ''
  switch (parts[0]) {
    case 'translate':
      if (parts.length >= 4) {
        segment = parts[3]
        if (segment === 'scientific' && parts.length > 4) topic = parts.slice(4).join('-')
      }
      break
    case 'en':
    case 'fa': // legacy en-to-fa-<mode>
      if (parts.length >= 4 && parts[1] === 'to') segment = parts[3]
      break
    case 'refine':
    case 'term':
      if (parts.length >= 4) segment = parts[3]
      else if (parts.length === 3) segment = parts[2] // legacy refine-to-<style>
      break
  }
  if (!segment) return ''
  const title = (slug: string) =>
    slug
      .split('-')
      .map((w: string) => (w ? w[0].toUpperCase() + w.slice(1) : w))
      .join(' ')
  return topic ? `${title(segment)} · ${title(topic)}` : title(segment)
}

export function enrichHistory(row: HistoryRow) {
  let metadata: unknown
  if (row.metadata) {
    try {
      metadata = JSON.parse(row.metadata)
    } catch {
      metadata = row.metadata
    }
  }
  return {
    id: row.id,
    type: row.type,
    type_display: HISTORY_TYPE_DISPLAY[row.type] ?? row.type,
    mode: historyMode(row.instruction_key),
    input_text: row.input_text,
    result_text: row.result_text,
    model: row.model,
    instruction_key: row.instruction_key,
    metadata,
    created_at: row.created_at,
    formatted_date: formatDateTime(row.created_at),
  }
}
