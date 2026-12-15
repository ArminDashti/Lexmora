// Helix-style theme preference (helix-webui/src/main.jsx + Layout.jsx):
// stored preference light|dark|system, resolved to data-theme before paint
// by the inline script in index.html; this module owns later changes.
export type ThemePreference = 'light' | 'dark' | 'system'
export type ResolvedTheme = 'light' | 'dark'

export const THEME_STORAGE_KEY = 'lexmora-theme'

function systemPrefersDark(): boolean {
  return typeof window !== 'undefined' && window.matchMedia('(prefers-color-scheme: dark)').matches
}

export function resolveTheme(preference: ThemePreference): ResolvedTheme {
  if (preference === 'light') return 'light'
  if (preference === 'system') return systemPrefersDark() ? 'dark' : 'light'
  return 'dark'
}

export function readThemePreference(): ThemePreference {
  try {
    const saved = localStorage.getItem(THEME_STORAGE_KEY)
    if (saved === 'light' || saved === 'dark' || saved === 'system') return saved
  } catch {
    // storage unavailable — fall through to the Helix default
  }
  return 'dark'
}

let currentPreference: ThemePreference = readThemePreference()

export function applyTheme(preference: ThemePreference): void {
  const resolved = resolveTheme(preference)
  document.documentElement.setAttribute('data-theme', resolved)
  document.documentElement.classList.toggle('dark', resolved === 'dark')
}

export function setThemePreference(preference: ThemePreference): void {
  currentPreference = preference
  try {
    localStorage.setItem(THEME_STORAGE_KEY, preference)
  } catch {
    // storage unavailable — preference applies for this session only
  }
  applyTheme(preference)
}

/** Applies the saved theme at boot and follows OS changes while on `system`. */
export function initTheme(): void {
  applyTheme(currentPreference)
  if (typeof window === 'undefined') return
  const media = window.matchMedia('(prefers-color-scheme: dark)')
  media.addEventListener?.('change', () => {
    if (currentPreference === 'system') applyTheme('system')
  })
}
