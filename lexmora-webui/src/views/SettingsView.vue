<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { api, clearAuth, isAdmin, type ApiKeyRecord, type CreditsInfo, type OpenRouterModel } from '../api/client'
import Icon from '../components/Icon.vue'
import LanguageSelect from '../components/LanguageSelect.vue'
import ViewHeader from '../components/ViewHeader.vue'
import { formatLocalDateTime } from '../utils/datetime'
import { readThemePreference, setThemePreference, type ThemePreference } from '../utils/theme'
import { useI18n } from '../i18n'
import {
  ensureTransformNotificationPermission,
  isTransformFinishedNotifyEnabled,
  setTransformFinishedNotifyEnabled,
  transformNotificationSupported,
} from '../utils/transformNotification'

const { t } = useI18n()

type ApiProvider = 'openrouter' | 'gemini' | 'opencode_go'

const PROVIDER_STORAGE_KEY = 'lexmora_api_provider'
const DEFAULT_GEMINI_MODEL = 'gemini-2.0-flash'

const apiProvider = ref<ApiProvider>('openrouter')
const apiKey = ref('')
const geminiApiKey = ref('')
const openCodeGoApiKey = ref('')
const modelName = ref('')
const modelQuery = ref('')
const modelResults = ref<OpenRouterModel[]>([])
const showModelResults = ref(false)
const modelsLoading = ref(false)
const credits = ref<CreditsInfo | null>(null)
const creditsError = ref('')
const loading = ref(true)
const saving = ref(false)
const clearing = ref(false)
const error = ref('')
const saved = ref(false)
const transformNotify = ref(isTransformFinishedNotifyEnabled())
const transformNotifyHint = ref('')
const themePreference = ref<ThemePreference>(readThemePreference())

function onThemeChange() {
  setThemePreference(themePreference.value)
}

type SettingsSection = 'general' | 'api' | 'apikeys' | 'danger'

const activeSection = ref<SettingsSection>('general')
const settingsSections = computed(() => {
  const sections = [
    { id: 'general' as const, label: t('settings.generalTitle'), icon: 'settings' as const },
    { id: 'api' as const, label: t('settings.apiTitle'), icon: 'key' as const },
    { id: 'apikeys' as const, label: t('settings.apiKeysTitle'), icon: 'key' as const },
    { id: 'danger' as const, label: t('settings.dangerTitle'), icon: 'clear' as const },
  ]
  // Personal API keys belong to every user; provider settings/danger zone are admin-only.
  return isAdmin() ? sections : sections.filter((s) => s.id === 'general' || s.id === 'apikeys')
})

// --- Personal API keys (every user) ---
const apiKeys = ref<ApiKeyRecord[]>([])
const newApiKeyName = ref('')
const createdApiKey = ref('')
const keysLoading = ref(true)
const keysCreating = ref(false)
const keysError = ref('')
const createdKeyCopied = ref(false)

const apiBase = `${window.location.origin}${(import.meta.env.BASE_URL || '/').replace(/\/$/, '')}/api/v1`
const curlExample = computed(
  () =>
    `curl ${apiBase}/transform \\\n` +
    `  -H "Authorization: Bearer YOUR_API_KEY" \\\n` +
    `  -H "Content-Type: application/json" \\\n` +
    `  -d '{"operation":"simplify","text":"Hello world"}'`,
)

async function loadApiKeys() {
  keysLoading.value = true
  keysError.value = ''
  try {
    apiKeys.value = await api.listApiKeys()
  } catch (e) {
    keysError.value = e instanceof Error ? e.message : t('settings.apiKeysLoadFailed')
  } finally {
    keysLoading.value = false
  }
}

async function createApiKey() {
  keysCreating.value = true
  keysError.value = ''
  createdKeyCopied.value = false
  try {
    const created = await api.createApiKey(newApiKeyName.value.trim())
    createdApiKey.value = created.key
    newApiKeyName.value = ''
    await loadApiKeys()
  } catch (e) {
    keysError.value = e instanceof Error ? e.message : t('settings.apiKeyCreateFailed')
  } finally {
    keysCreating.value = false
  }
}

async function revokeApiKey(key: ApiKeyRecord) {
  if (!confirm(t('settings.apiKeyConfirmRevoke'))) return
  keysError.value = ''
  try {
    await api.revokeApiKey(key.id)
    if (createdApiKey.value && key.key_prefix && createdApiKey.value.startsWith(key.key_prefix)) {
      createdApiKey.value = ''
    }
    await loadApiKeys()
  } catch (e) {
    keysError.value = e instanceof Error ? e.message : t('settings.apiKeyRevokeFailed')
  }
}

async function copyCreatedKey() {
  try {
    await navigator.clipboard.writeText(createdApiKey.value)
    createdKeyCopied.value = true
  } catch {
    keysError.value = t('transform.copyFailed')
  }
}

function sectionClass(id: SettingsSection) {
  if (activeSection.value === id) {
    return id === 'danger'
      ? 'bg-danger/15 text-danger shadow-[inset_0_0_0_1px_rgb(var(--destructive)/0.35)]'
      : 'bg-accent/15 text-accent shadow-[inset_0_0_0_1px_rgb(var(--color-moss)/0.3)]'
  }
  return id === 'danger'
    ? 'text-danger/80 hover:bg-danger/10 hover:text-danger'
    : 'text-muted hover:bg-secondary/60 hover:text-ink'
}

const isOpenRouter = computed(() => apiProvider.value === 'openrouter')
const isGemini = computed(() => apiProvider.value === 'gemini')
const isOpenCodeGo = computed(() => apiProvider.value === 'opencode_go')
const hasModelSearch = computed(() => isOpenRouter.value || isOpenCodeGo.value)
const modelPlaceholder = computed(() =>
  isGemini.value
    ? DEFAULT_GEMINI_MODEL
    : isOpenCodeGo.value
      ? t('settings.searchOpenCodeGo')
      : t('settings.searchOpenRouter'),
)
const selectedModelLabel = computed(() =>
  hasModelSearch.value
    ? modelName.value || t('settings.none')
    : modelQuery.value || modelName.value || t('settings.none'),
)

let searchTimer: ReturnType<typeof setTimeout> | null = null

function readStoredProvider(): ApiProvider {
  const stored = localStorage.getItem(PROVIDER_STORAGE_KEY)
  return stored === 'gemini' || stored === 'opencode_go' ? stored : 'openrouter'
}

function persistProvider(provider: ApiProvider) {
  localStorage.setItem(PROVIDER_STORAGE_KEY, provider)
}

async function onTransformNotifyChange() {
  transformNotifyHint.value = ''
  setTransformFinishedNotifyEnabled(transformNotify.value)
  if (!transformNotify.value) return
  const permission = await ensureTransformNotificationPermission()
  if (permission === 'denied') {
    transformNotifyHint.value = t('settings.notifyBlocked')
  } else if (permission === 'unsupported') {
    transformNotifyHint.value = t('settings.notifyUnsupported')
  }
}

async function load() {
  if (!isAdmin()) {
    loading.value = false
    return
  }
  loading.value = true
  error.value = ''
  try {
    const settings = await api.getSettings()
    apiProvider.value =
      settings.api_provider === 'gemini' ||
      settings.api_provider === 'openrouter' ||
      settings.api_provider === 'opencode_go'
        ? settings.api_provider
        : readStoredProvider()
    persistProvider(apiProvider.value)
    apiKey.value = settings.openrouter_api_key
    geminiApiKey.value = settings.gemini_api_key ?? ''
    openCodeGoApiKey.value = settings.opencode_go_api_key ?? ''
    modelName.value = settings.model_name
    modelQuery.value = settings.model_name
    if (isOpenRouter.value) {
      await Promise.all([loadCredits(), searchModels('')])
    } else if (isOpenCodeGo.value) {
      await searchModels('')
    }
  } catch (e) {
    error.value = e instanceof Error ? e.message : t('settings.loadFailed')
  } finally {
    loading.value = false
  }
}

async function loadCredits() {
  creditsError.value = ''
  try {
    credits.value = await api.getCredits()
  } catch (e) {
    credits.value = null
    creditsError.value = e instanceof Error ? e.message : t('settings.loadCreditsFailed')
  }
}

async function searchModels(q: string) {
  modelsLoading.value = true
  try {
    modelResults.value = await api.searchModels(q)
  } catch {
    modelResults.value = []
  } finally {
    modelsLoading.value = false
  }
}

function scheduleModelSearch(q: string) {
  if (searchTimer) clearTimeout(searchTimer)
  searchTimer = setTimeout(() => searchModels(q), 300)
}

watch(modelQuery, (q) => {
  if (!hasModelSearch.value) return
  if (q !== modelName.value) {
    scheduleModelSearch(q)
    showModelResults.value = true
  }
})

watch(apiProvider, (provider, prev) => {
  persistProvider(provider)
  if (provider === 'gemini' && prev === 'openrouter' && !loading.value) {
    if (!modelQuery.value.trim() || modelQuery.value.includes('/')) {
      modelQuery.value = DEFAULT_GEMINI_MODEL
    }
  }
  if (provider === 'openrouter' && !loading.value) {
    loadCredits()
    searchModels(modelQuery.value)
  }
  if (provider === 'opencode_go' && !loading.value) {
    modelResults.value = []
  }
})

function selectModel(model: OpenRouterModel) {
  modelName.value = model.id
  modelQuery.value = model.id
  showModelResults.value = false
}

function formatCredits(n: number | null | undefined) {
  if (n == null || Number.isNaN(n)) return '—'
  return n.toFixed(4).replace(/\.?0+$/, '')
}

async function save() {
  saving.value = true
  error.value = ''
  saved.value = false
  try {
    const selectedModel = modelQuery.value.trim() || modelName.value.trim()
    persistProvider(apiProvider.value)
    await api.updateSettings({
      openrouter_api_key: apiKey.value,
      gemini_api_key: geminiApiKey.value,
      opencode_go_api_key: openCodeGoApiKey.value,
      model_name: selectedModel,
      api_provider: apiProvider.value,
    })
    modelName.value = selectedModel
    modelQuery.value = selectedModel
    saved.value = true
    if (isOpenRouter.value) await loadCredits()
    if (isOpenCodeGo.value) await searchModels('')
  } catch (e) {
    error.value = e instanceof Error ? e.message : t('common.saveFailed')
  } finally {
    saving.value = false
  }
}

function logout() {
  clearAuth()
  window.location.href = '/login'
}

async function clearAll() {
  if (!confirm(t('settings.confirmClearAll'))) return
  clearing.value = true
  error.value = ''
  try {
    await api.clearData()
    alert(t('settings.clearedAll'))
  } catch (e) {
    error.value = e instanceof Error ? e.message : t('settings.clearFailed')
  } finally {
    clearing.value = false
  }
}

function onModelFocus() {
  if (!hasModelSearch.value) return
  showModelResults.value = true
  // Input still shows the selected model: list every model instead of filtering by its id.
  if (modelQuery.value.trim() === modelName.value.trim()) searchModels('')
}

function onModelBlur() {
  setTimeout(() => {
    showModelResults.value = false
  }, 150)
}

onMounted(() => {
  void load()
  void loadApiKeys()
})
onUnmounted(() => {
  if (searchTimer) clearTimeout(searchTimer)
})
</script>

<template>
  <div class="space-y-6">
    <ViewHeader icon="settings" :title="t('settings.title')" :subtitle="t('settings.subtitle')" />

    <div v-if="loading" class="flex flex-col gap-6 md:flex-row md:items-start">
      <div class="skeleton h-11 w-full md:h-56 md:w-52 md:shrink-0" />
      <div class="skeleton h-72 min-w-0 flex-1" />
    </div>

    <template v-else>
      <p
        v-if="error"
        role="alert"
        class="flex items-center gap-2 rounded-lg border border-destructive/40 bg-destructive/10 px-3 py-2 text-sm text-destructive"
      >
        <Icon name="alert" />
        {{ error }}
      </p>

      <div class="flex flex-col gap-6 md:flex-row md:items-start">
        <nav
          :aria-label="t('settings.sectionsLabel')"
          class="flex gap-1 overflow-x-auto rounded-xl border border-surface-border bg-surface/80 p-1.5 md:sticky md:top-8 md:w-56 md:shrink-0 md:flex-col md:overflow-visible"
        >
          <button
            v-for="section in settingsSections"
            :key="section.id"
            type="button"
            class="relative flex items-center gap-2.5 whitespace-nowrap rounded-lg px-3 py-2.5 text-sm font-medium transition-all duration-150 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50"
            :class="sectionClass(section.id)"
            :aria-current="activeSection === section.id || undefined"
            @click="activeSection = section.id"
          >
            <Icon :name="section.icon" />
            {{ section.label }}
          </button>
          <button
            type="button"
            class="flex items-center gap-2.5 whitespace-nowrap rounded-lg px-3 py-2.5 text-sm text-muted transition-all duration-150 hover:bg-destructive/10 hover:text-destructive focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50"
            @click="logout"
          >
            <Icon name="logout" />
            {{ t('nav.logout') }}
          </button>
        </nav>

        <div class="min-w-0 flex-1 space-y-6">
          <section v-show="activeSection === 'general'" class="card hx-rise space-y-5">
            <div>
              <h2 class="section-title flex items-center gap-2">
                <Icon name="settings" class="text-accent" />
                {{ t('settings.generalTitle') }}
              </h2>
              <p class="section-desc">{{ t('settings.generalDesc') }}</p>
            </div>

            <div class="grid gap-5 sm:grid-cols-2">
              <div>
                <span class="field-label flex items-center gap-1.5">
                  <Icon name="globe" class="h-3.5 w-3.5 text-muted" />
                  {{ t('language.label') }}
                </span>
                <div class="[&_button]:h-10 [&_button]:w-full">
                  <LanguageSelect />
                </div>
              </div>

              <div>
                <label class="field-label flex items-center gap-1.5" for="settings-theme">
                  <Icon name="sun" class="h-3.5 w-3.5 text-muted" />
                  {{ t('settings.theme') }}
                </label>
                <select
                  id="settings-theme"
                  v-model="themePreference"
                  class="select-field"
                  :aria-label="t('settings.theme')"
                  @change="onThemeChange"
                >
                  <option value="light">{{ t('theme.light') }}</option>
                  <option value="dark">{{ t('theme.dark') }}</option>
                  <option value="system">{{ t('theme.system') }}</option>
                </select>
              </div>
            </div>

            <div
              v-if="transformNotificationSupported()"
              class="space-y-3 border-t border-surface-border pt-5"
            >
              <div>
                <h3 class="flex items-center gap-2 text-sm font-semibold text-ink">
                  <Icon name="bell" class="text-accent" />
                  {{ t('settings.notificationsTitle') }}
                </h3>
                <p class="section-desc">{{ t('settings.notifyDesc') }}</p>
              </div>
              <label
                class="flex cursor-pointer items-center justify-between gap-3 rounded-lg border border-surface-border bg-surface-raised/50 px-4 py-3 text-sm text-ink/85"
              >
                <span>{{ t('settings.notifyLabel') }}</span>
                <input
                  v-model="transformNotify"
                  type="checkbox"
                  role="switch"
                  class="toggle-switch"
                  @change="onTransformNotifyChange"
                />
              </label>
              <p v-if="transformNotifyHint" class="text-xs text-muted">{{ transformNotifyHint }}</p>
            </div>
          </section>

          <form
            v-show="activeSection === 'api'"
            class="card hx-rise space-y-5"
            @submit.prevent="save"
          >
            <div>
              <h2 class="section-title flex items-center gap-2">
                <Icon name="key" class="text-accent" />
                {{ t('settings.apiTitle') }}
              </h2>
              <p class="section-desc">{{ t('settings.apiDesc') }}</p>
            </div>

            <div class="max-w-sm">
              <label class="field-label" for="settings-provider">{{ t('settings.provider') }}</label>
              <select id="settings-provider" v-model="apiProvider" class="select-field">
                <option value="openrouter">OpenRouter</option>
                <option value="gemini">Google Gemini</option>
                <option value="opencode_go">OpenCode Go</option>
              </select>
            </div>

            <div v-if="isOpenRouter" class="max-w-xl">
              <label class="field-label" for="settings-api-key">{{ t('settings.openrouterToken') }}</label>
              <input
                id="settings-api-key"
                v-model="apiKey"
                type="password"
                class="input-field"
                placeholder="sk-or-..."
                autocomplete="off"
              />
            </div>
            <div v-else-if="isGemini" class="max-w-xl">
              <label class="field-label" for="settings-api-key">{{ t('settings.geminiKey') }}</label>
              <input
                id="settings-api-key"
                v-model="geminiApiKey"
                type="password"
                class="input-field"
                placeholder="AIza..."
                autocomplete="off"
              />
            </div>
            <div v-else-if="isOpenCodeGo" class="max-w-xl">
              <label class="field-label" for="settings-api-key">{{ t('settings.openCodeGoKey') }}</label>
              <input
                id="settings-api-key"
                v-model="openCodeGoApiKey"
                type="password"
                class="input-field"
                placeholder="oc_sk_..."
                autocomplete="off"
              />
            </div>

            <div class="relative max-w-xl">
              <label class="field-label" for="settings-model">{{ t('settings.model') }}</label>
              <input
                id="settings-model"
                v-model="modelQuery"
                class="input-field"
                :placeholder="modelPlaceholder"
                autocomplete="off"
                @focus="onModelFocus"
                @blur="onModelBlur"
              />
              <p class="field-hint">
                {{ t('settings.selected') }}
                <span class="font-medium text-ink/80">{{ selectedModelLabel }}</span>
              </p>
              <p v-if="isOpenCodeGo" class="field-hint">{{ t('settings.saveKeyForModels') }}</p>
              <div
                v-if="hasModelSearch && showModelResults && (modelsLoading || modelResults.length)"
                class="absolute z-30 mt-2 max-h-60 w-full overflow-y-auto rounded-xl border border-border bg-popover p-1.5 shadow-pop"
              >
                <div v-if="modelsLoading" class="flex items-center gap-2 px-3 py-2 text-sm text-muted">
                  <Icon name="loader" class="animate-spin" />
                  {{ t('settings.searching') }}
                </div>
                <button
                  v-for="m in modelResults"
                  :key="m.id"
                  type="button"
                  class="block w-full rounded-lg px-3 py-2 text-start text-sm transition-colors hover:bg-secondary"
                  @mousedown.prevent="selectModel(m)"
                >
                  <span class="text-ink">{{ m.name }}</span>
                  <span class="mt-0.5 block truncate text-xs text-muted">{{ m.id }}</span>
                </button>
              </div>
            </div>

            <div
              v-if="isOpenRouter"
              class="max-w-xl space-y-2 rounded-xl border border-surface-border bg-surface-raised/50 p-4"
            >
              <h3 class="flex items-center gap-2 text-sm font-semibold text-ink">
                <Icon name="info" class="text-accent" />
                {{ t('settings.creditsTitle') }}
              </h3>
              <p v-if="creditsError" class="flex items-center gap-2 text-sm text-danger" role="alert">
                <Icon name="alert" />
                {{ creditsError }}
              </p>
              <template v-else-if="credits">
                <p v-if="credits.remaining != null" class="text-sm text-ink">
                  {{ t('settings.creditsRemaining') }}
                  <span class="font-semibold tabular-nums text-accent">{{ formatCredits(credits.remaining) }}</span>
                </p>
                <p v-if="credits.source === 'credits'" class="text-xs text-muted">
                  {{
                    t('settings.creditsPurchasedUsed', {
                      total: formatCredits(credits.total_credits),
                      used: formatCredits(credits.total_usage),
                    })
                  }}
                </p>
                <p v-else class="text-xs text-muted">
                  {{ t('settings.keyUsage', { used: formatCredits(credits.usage) }) }}
                  <span v-if="credits.limit_remaining != null">
                    {{
                      t('settings.keyLimitRemaining', {
                        remaining: formatCredits(credits.limit_remaining),
                      })
                    }}
                  </span>
                  <span v-else>{{ t('settings.keyBalanceHint') }}</span>
                </p>
              </template>
              <p v-else class="text-sm text-muted">{{ t('settings.saveTokenForCredits') }}</p>
            </div>

            <div class="flex flex-wrap items-center gap-4 border-t border-surface-border pt-5">
              <button type="submit" class="btn-primary" :disabled="saving">
                <Icon name="save" />
                {{ saving ? t('common.saving') : t('settings.saveSettings') }}
              </button>
              <span v-if="saved" role="status" class="inline-flex items-center gap-1.5 text-sm text-ink">
                <Icon name="check" class="text-accent" />
                {{ t('common.saved') }}
              </span>
            </div>
          </form>

          <section v-show="activeSection === 'apikeys'" class="card hx-rise space-y-5">
            <div>
              <h2 class="section-title flex items-center gap-2">
                <Icon name="key" class="text-accent" />
                {{ t('settings.apiKeysTitle') }}
              </h2>
              <p class="section-desc">{{ t('settings.apiKeysDesc') }}</p>
            </div>

            <p v-if="keysError" role="alert" class="flex items-center gap-2 text-sm text-danger">
              <Icon name="alert" />
              {{ keysError }}
            </p>

            <div v-if="createdApiKey" class="space-y-3 rounded-xl border border-accent/40 bg-accent/10 p-4">
              <p class="text-sm font-medium text-ink">{{ t('settings.apiKeyCreatedOnce') }}</p>
              <div class="flex flex-wrap items-center gap-2">
                <code class="min-w-0 flex-1 break-all rounded-lg border border-surface-border bg-surface px-3 py-2 font-geek text-sm text-ink">{{ createdApiKey }}</code>
                <button type="button" class="btn-primary" @click="copyCreatedKey">
                  <Icon :name="createdKeyCopied ? 'check' : 'copy'" />
                  {{ createdKeyCopied ? t('transform.copied') : t('transform.copy') }}
                </button>
              </div>
            </div>

            <form class="flex flex-wrap items-end gap-3" @submit.prevent="createApiKey">
              <div class="min-w-48 flex-1">
                <label class="field-label" for="settings-api-key-name">{{ t('settings.apiKeyName') }}</label>
                <input
                  id="settings-api-key-name"
                  v-model="newApiKeyName"
                  class="input-field"
                  :placeholder="t('settings.apiKeyNamePlaceholder')"
                  maxlength="100"
                  autocomplete="off"
                />
              </div>
              <button type="submit" class="btn-primary" :disabled="keysCreating">
                <Icon :name="keysCreating ? 'loader' : 'plus'" :class="keysCreating ? 'animate-spin' : ''" />
                {{ keysCreating ? t('settings.apiKeyCreating') : t('settings.createApiKey') }}
              </button>
            </form>

            <div class="space-y-2 rounded-xl border border-surface-border bg-surface-raised/50 p-4">
              <span class="field-label">{{ t('settings.apiKeyBaseUrl') }}</span>
              <code class="block break-all rounded-lg border border-surface-border bg-surface px-3 py-2 font-geek text-sm text-ink">{{ apiBase }}</code>
              <span class="field-label pt-2">{{ t('settings.apiKeyExample') }}</span>
              <pre class="overflow-x-auto rounded-lg border border-surface-border bg-surface px-3 py-2 font-geek text-xs leading-relaxed text-ink">{{ curlExample }}</pre>
            </div>

            <div v-if="keysLoading" class="flex items-center gap-2 text-sm text-muted">
              <Icon name="loader" class="animate-spin" />
              {{ t('common.loading') }}
            </div>
            <p v-else-if="!apiKeys.length" class="flex items-center gap-1.5 rounded-lg border border-dashed border-surface-border px-4 py-3 text-sm text-muted">
              <Icon name="key" />
              {{ t('settings.apiKeysEmpty') }}
            </p>
            <ul v-else class="divide-y divide-surface-border overflow-hidden rounded-xl border border-surface-border">
              <li
                v-for="key in apiKeys"
                :key="key.id"
                class="flex flex-wrap items-center gap-3 px-4 py-3 transition-colors hover:bg-secondary/40"
              >
                <div class="min-w-0 flex-1">
                  <span class="block truncate text-sm font-medium text-ink">{{ key.name || key.key_prefix }}</span>
                  <span class="mt-0.5 block text-xs text-muted">
                    <code class="font-geek">{{ key.key_prefix }}…</code>
                    · {{ t('settings.apiKeyCreated') }} {{ formatLocalDateTime(key.created_at) }}
                    · {{ t('settings.apiKeyLastUsed') }}
                    {{ key.last_used_at ? formatLocalDateTime(key.last_used_at) : t('users.never') }}
                  </span>
                </div>
                <button type="button" class="btn-danger px-3 py-2 text-xs" @click="revokeApiKey(key)">
                  <Icon name="delete" />
                  {{ t('settings.revokeApiKey') }}
                </button>
              </li>
            </ul>
          </section>

          <section v-show="activeSection === 'danger'" class="card hx-rise space-y-4 border-danger/40">
            <div>
              <h2 class="flex items-center gap-2 text-base font-semibold text-danger">
                <Icon name="alert" />
                {{ t('settings.dangerTitle') }}
              </h2>
              <p class="section-desc">{{ t('settings.dangerDesc') }}</p>
            </div>
            <div class="flex flex-wrap items-center gap-3">
              <button type="button" class="btn-danger" :disabled="clearing" @click="clearAll">
                <Icon name="clear" />
                {{ clearing ? t('settings.clearing') : t('settings.clearAll') }}
              </button>
            </div>
          </section>
        </div>
      </div>
    </template>
  </div>
</template>
