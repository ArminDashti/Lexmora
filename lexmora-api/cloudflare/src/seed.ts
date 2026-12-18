import type { Env } from './types'
import { ensureSeeded } from './store'

export async function ensureSettingsRow(env: Env): Promise<void> {
  await ensureSeeded(env)
}

export async function ensureDefaultInstructions(env: Env): Promise<void> {
  await ensureSeeded(env)
}
