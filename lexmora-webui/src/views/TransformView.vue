<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import {
  api,
  isAdmin,
  type ModeOption,
  type OperationOption,
  type TransformOptions,
  type TransformResult,
} from '../api/client'
import Icon from '../components/Icon.vue'
import HistoryFeedback from '../components/HistoryFeedback.vue'
import MarkdownPreview from '../components/MarkdownPreview.vue'
import { formatLocalDateTime } from '../utils/datetime'
import { buildInstructionQuery } from '../utils/instructionKey'
import { startsWithPersian, textDir } from '../utils/textDirection'
import { t } from '../i18n'
import {
  notifyTransformFinished,
  prepareTransformFinishedNotification,
} from '../utils/transformNotification'

const options = ref<TransformOptions | null>(null)
const operation = ref('')
const text = ref('')
const text1 = ref('')
const text2 = ref('')
const direction = ref('')
const mode = ref('')
const topic = ref('')
const movieName = ref('')
const style = ref('')
const language = ref('')

const loading = ref(false)
const optionsLoading = ref(true)
const error = ref('')
const pasteError = ref('')
const result = ref<TransformResult | null>(null)
const copyFeedback = ref('')

const canPaste = typeof navigator !== 'undefined' && !!navigator.clipboard?.readText
const canCopy = typeof navigator !== 'undefined' && !!navigator.clipboard?.writeText

// Known option values get a localized label; unknown ones keep the API label.
function optionLabel(kind: string, value: string, fallback: string): string {
  return t(`${kind}.${value}`, {}, fallback)
}

function sortByLabel<T extends { label: string }>(items: T[]): T[] {
  return [...items].sort((a, b) =>
    a.label.localeCompare(b.label, undefined, { sensitivity: 'base' })
  )
}

const sortedOperations = computed(() => sortByLabel(options.value?.operations ?? []))

const currentOp = computed<OperationOption | undefined>(() =>
  options.value?.operations.find((o) => o.value === operation.value)
)

const directions = computed(() => sortByLabel(currentOp.value?.directions ?? []))

const currentDirection = computed(() =>
  directions.value.find((d) => d.value === direction.value)
)

const modes = computed(() => sortByLabel(currentDirection.value?.modes ?? []))

const currentMode = computed<ModeOption | undefined>(() =>
  modes.value.find((m) => m.value === mode.value)
)

const topics = computed(() => sortByLabel(currentMode.value?.topics ?? []))

const styles = computed(() => sortByLabel(currentOp.value?.styles ?? []))

const languages = computed(() => sortByLabel(currentOp.value?.languages ?? []))

const showMovieField = computed(
  () => operation.value === 'translate' && mode.value === 'movie'
)

const showTopicField = computed(() => mode.value === 'scientific' && topics.value.length > 0)

const instructionLink = computed(() => ({
  path: '/instructions',
  query: buildInstructionQuery({
    operation: operation.value,
    direction: direction.value || undefined,
    mode: mode.value || undefined,
    topic: showTopicField.value ? topic.value || undefined : undefined,
    style: style.value || undefined,
    language: language.value || undefined,
  }),
}))

const canSubmit = computed(() => {
  if (operation.value === 'compare') {
    return text1.value.trim().length > 0 && text2.value.trim().length > 0
  }
  return text.value.trim().length > 0 && !!operation.value
})

const inputDir = computed(() => textDir(text.value))
const text1Dir = computed(() => textDir(text1.value))
const text2Dir = computed(() => textDir(text2.value))

const resultDir = computed((): 'rtl' | 'ltr' | 'auto' => {
  if (operation.value === 'translate') {
    if (direction.value === 'english-persian') return 'rtl'
    if (direction.value === 'persian-english') return 'ltr'
  }
  if (operation.value === 'grammar' && language.value === 'fa') return 'rtl'
  if (operation.value === 'grammar' && language.value === 'en') return 'ltr'
  return 'auto'
})

const resultDate = computed(() =>
  result.value
    ? formatLocalDateTime(result.value.created_at, result.value.formatted_date)
    : ''
)

function pickModeDefault(modeList: { value: string }[]): string {
  const general = modeList.find((m) => m.value.toLowerCase() === 'general')
  return general?.value ?? modeList[0]?.value ?? ''
}

function pickTopicDefault(topicList: { value: string }[]): string {
  const general = topicList.find((t) => t.value.toLowerCase() === 'general')
  return general?.value ?? topicList[0]?.value ?? ''
}

function pickOperationDefault(ops: OperationOption[]): string {
  return ops.find((o) => o.value === 'translate')?.value ?? ops[0]?.value ?? ''
}

function pickDefaults(ops: OperationOption[]) {
  if (!ops.length) {
    operation.value = ''
    return
  }
  if (!ops.some((o) => o.value === operation.value)) {
    operation.value = pickOperationDefault(ops)
  }
  syncSecondaryFields()
}

function syncSecondaryFields() {
  const op = currentOp.value
  if (!op) return

  if (op.directions?.length) {
    const preferred =
      op.directions.find((d) => d.value === 'english-persian') ??
      op.directions.find((d) => d.value === 'persian-english') ??
      op.directions[0]
    if (!op.directions.some((d) => d.value === direction.value)) {
      direction.value = preferred.value
    }
    const dir = op.directions.find((d) => d.value === direction.value)
    if (dir?.modes.length) {
      if (!dir.modes.some((m) => m.value === mode.value)) {
        mode.value = pickModeDefault(dir.modes)
      }
    } else {
      mode.value = ''
    }
  } else {
    direction.value = ''
    mode.value = ''
  }

  const modeOpt = currentDirection.value?.modes.find((m) => m.value === mode.value)
  if (modeOpt?.topics?.length) {
    if (!modeOpt.topics.some((t) => t.value === topic.value)) {
      topic.value = pickTopicDefault(modeOpt.topics)
    }
  } else {
    topic.value = ''
  }

  if (op.styles?.length) {
    if (!op.styles.some((s) => s.value === style.value)) {
      style.value = op.styles[0].value
    }
  } else {
    style.value = ''
  }

  if (op.languages?.length) {
    if (!op.languages.some((l) => l.value === language.value)) {
      language.value = op.languages[0].value
    }
  } else if (operation.value === 'term') {
    if (language.value !== 'en' && language.value !== 'fa') {
      language.value = 'en'
    }
  } else {
    language.value = ''
  }
}

function syncDirectionFromText(input: string) {
  if (!input.trim()) return

  if (operation.value === 'translate' && directions.value.length) {
    const target = startsWithPersian(input) ? 'persian-english' : 'english-persian'
    if (directions.value.some((d) => d.value === target) && direction.value !== target) {
      direction.value = target
    }
    return
  }

  if (operation.value === 'term') {
    language.value = startsWithPersian(input) ? 'fa' : 'en'
  }
}

watch(operation, syncSecondaryFields)
watch(direction, syncSecondaryFields)
watch(mode, syncSecondaryFields)
watch(text, (value) => syncDirectionFromText(value))
watch(operation, () => {
  if (text.value.trim()) syncDirectionFromText(text.value)
})

async function loadOptions() {
  optionsLoading.value = true
  error.value = ''
  try {
    options.value = await api.getTransformOptions()
    pickDefaults(options.value.operations)
  } catch (e) {
    error.value = e instanceof Error ? e.message : t('transform.loadOptionsFailed')
  } finally {
    optionsLoading.value = false
  }
}

async function pasteInto(target: 'text' | 'text1' | 'text2') {
  pasteError.value = ''
  if (!canPaste) {
    pasteError.value = t('transform.clipboardNoAccess')
    return
  }
  try {
    const clip = (await navigator.clipboard.readText()).replace(/\s*\r?\n\s*/g, ' ')
    if (target === 'text') text.value = clip
    else if (target === 'text1') text1.value = clip
    else text2.value = clip
  } catch {
    pasteError.value = t('transform.clipboardReadFailed')
  }
}

async function copyResult() {
  copyFeedback.value = ''
  if (!result.value?.result_text) return
  if (!canCopy) {
    copyFeedback.value = t('transform.clipboardUnavailable')
    return
  }
  try {
    await navigator.clipboard.writeText(result.value.result_text)
    copyFeedback.value = t('transform.copied')
    setTimeout(() => {
      if (copyFeedback.value === t('transform.copied')) copyFeedback.value = ''
    }, 1500)
  } catch {
    copyFeedback.value = t('transform.copyFailed')
  }
}

async function submit() {
  if (!canSubmit.value || loading.value) return
  error.value = ''
  result.value = null
  loading.value = true

  const payload: Record<string, unknown> = {
    operation: operation.value,
  }

  if (operation.value === 'compare') {
    payload.text1 = text1.value
    payload.text2 = text2.value
    if (language.value) payload.language = language.value
  } else {
    payload.text = text.value

    if (operation.value === 'translate') {
      payload.direction = direction.value
      payload.mode = mode.value
      if (showTopicField.value) payload.topic = topic.value
      if (showMovieField.value) payload.movie_name = movieName.value
    } else if (operation.value === 'term') {
      payload.style = style.value
      if (language.value) payload.language = language.value
    } else if (operation.value === 'refine') {
      payload.style = style.value
    } else if (operation.value === 'grammar') {
      if (language.value) payload.language = language.value
    }
  }

  await prepareTransformFinishedNotification()

  try {
    result.value = await api.transform(payload)
    notifyTransformFinished(
      optionLabel('operation', operation.value, currentOp.value?.label ?? operation.value)
    )
  } catch (e) {
    error.value = e instanceof Error ? e.message : t('transform.failed')
  } finally {
    loading.value = false
  }
}

function onSubmitKeydown(event: KeyboardEvent) {
  if (event.key === 'Enter' && !event.shiftKey) {
    event.preventDefault()
    submit()
  }
}

onMounted(loadOptions)
</script>

<template>
  <div class="space-y-6">
    <h1 class="page-title">
      <span class="page-title-icon" aria-hidden="true"><Icon name="transform" class="h-5 w-5" /></span>
      {{ t('nav.transform') }}
    </h1>

    <form class="card space-y-4" @submit.prevent="submit">
      <div v-if="optionsLoading" class="flex items-center gap-2 text-sm text-muted">
        <Icon name="loader" class="animate-spin" />
        {{ t('transform.loadingOptions') }}
      </div>

      <div v-else class="flex flex-wrap items-end gap-3">
        <div class="w-full max-w-[11rem]">
          <label class="mb-1 block text-sm text-muted">{{ t('transform.operation') }}</label>
          <select v-model="operation" class="select-field select-compact">
            <option v-for="op in sortedOperations" :key="op.value" :value="op.value">
              {{ optionLabel('operation', op.value, op.label) }}
            </option>
          </select>
        </div>

        <template v-if="directions.length">
          <div class="w-full max-w-[14rem]">
            <label class="mb-1 block text-sm text-muted">{{ t('transform.direction') }}</label>
            <select v-model="direction" class="select-field select-compact">
              <option v-for="d in directions" :key="d.value" :value="d.value">
                {{ optionLabel('direction', d.value, d.label) }}
              </option>
            </select>
          </div>
          <div v-if="modes.length" class="w-full max-w-[11rem]">
            <label class="mb-1 block text-sm text-muted">{{ t('transform.mode') }}</label>
            <select v-model="mode" class="select-field select-compact">
              <option v-for="m in modes" :key="m.value" :value="m.value">
                {{ optionLabel('mode', m.value, m.label) }}
              </option>
            </select>
          </div>
          <div v-if="showTopicField" class="w-full max-w-[12rem]">
            <label class="mb-1 block text-sm text-muted">{{ t('transform.topic') }}</label>
            <select v-model="topic" class="select-field select-compact">
              <option v-for="t in topics" :key="t.value" :value="t.value">
                {{ t.label }}
              </option>
            </select>
          </div>
        </template>

        <template v-if="styles.length">
          <div class="w-full max-w-[11rem]">
            <label class="mb-1 block text-sm text-muted">{{ t('transform.style') }}</label>
            <select v-model="style" class="select-field select-compact">
              <option v-for="s in styles" :key="s.value" :value="s.value">
                {{ s.label }}
              </option>
            </select>
          </div>
        </template>

        <template v-if="languages.length && operation !== 'term'">
          <div class="w-full max-w-[11rem]">
            <label class="mb-1 block text-sm text-muted">{{ t('transform.language') }}</label>
            <select v-model="language" class="select-field select-compact">
              <option v-for="l in languages" :key="l.value" :value="l.value">
                {{ optionLabel('language', l.value, l.label) }}
              </option>
            </select>
          </div>
        </template>

        <div v-if="isAdmin()" class="ms-auto">
          <RouterLink :to="instructionLink" class="btn-ghost inline-flex items-center gap-2 text-sm">
            <Icon name="instruction" />
            {{ t('transform.instruction') }}
          </RouterLink>
        </div>
      </div>

      <div v-if="showMovieField" class="max-w-md">
        <label class="mb-1 block text-sm text-muted">{{ t('transform.movieName') }}</label>
        <input
          v-model="movieName"
          class="input-field"
          :placeholder="t('transform.moviePlaceholder')"
        />
      </div>

      <template v-if="operation === 'compare'">
        <div class="grid gap-4 sm:grid-cols-2">
          <div>
            <div class="mb-1 flex items-center justify-between gap-2">
              <label class="text-sm text-muted">{{ t('transform.firstWord') }}</label>
              <button
                type="button"
                class="btn-ghost px-2 py-1 text-xs"
                :disabled="!canPaste"
                @click="pasteInto('text1')"
              >
                <Icon name="paste" />
                {{ t('transform.paste') }}
              </button>
            </div>
            <input
              v-model="text1"
              class="input-field"
              :dir="text1Dir"
              :placeholder="t('transform.firstPlaceholder')"
              @keydown="onSubmitKeydown"
            />
          </div>
          <div>
            <div class="mb-1 flex items-center justify-between gap-2">
              <label class="text-sm text-muted">{{ t('transform.secondWord') }}</label>
              <button
                type="button"
                class="btn-ghost px-2 py-1 text-xs"
                :disabled="!canPaste"
                @click="pasteInto('text2')"
              >
                <Icon name="paste" />
                {{ t('transform.paste') }}
              </button>
            </div>
            <input
              v-model="text2"
              class="input-field"
              :dir="text2Dir"
              :placeholder="t('transform.secondPlaceholder')"
              @keydown="onSubmitKeydown"
            />
          </div>
        </div>
      </template>

      <div v-else>
        <div class="mb-1 flex items-center justify-between gap-2">
          <label class="text-sm text-muted">{{ t('transform.inputText') }}</label>
          <button
            type="button"
            class="btn-ghost px-2 py-1 text-xs"
            :disabled="!canPaste"
            @click="pasteInto('text')"
          >
            <Icon name="paste" />
            {{ t('transform.paste') }}
          </button>
        </div>
        <input
          v-model="text"
          class="input-field"
          :dir="inputDir"
          :placeholder="t('transform.inputPlaceholder')"
          @keydown="onSubmitKeydown"
        />
      </div>

      <p v-if="pasteError" class="flex items-center gap-1.5 text-sm text-ink" role="alert">
        <Icon name="alert" />
        {{ pasteError }}
      </p>
      <p v-if="error" class="flex items-center gap-1.5 text-sm text-danger" role="alert">
        <Icon name="alert" />
        {{ error }}
      </p>

      <button class="btn-primary" type="submit" :disabled="loading || !canSubmit">
        <Icon name="transform" />
        {{ loading ? t('transform.processing') : t('transform.submit') }}
      </button>
    </form>

    <section
      v-if="result"
      :aria-label="t('transform.result')"
      class="overflow-hidden rounded-lg border border-surface-border border-s-4 border-s-accent bg-surface-raised"
    >
      <header
        class="flex flex-wrap items-center gap-3 border-b border-surface-border px-5 py-4 sm:px-6"
      >
        <span
          class="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-accent/15 text-accent"
          aria-hidden="true"
        >
          <Icon name="transform" />
        </span>
        <div class="min-w-0">
          <p class="truncate font-semibold text-ink">{{ result.type_display }}</p>
          <p class="truncate text-sm text-muted">
            <template v-if="isAdmin()"
              >{{ result.model }}<template v-if="resultDate"> · </template></template
            ><template v-if="resultDate">{{ resultDate }}</template>
          </p>
        </div>
        <button
          type="button"
          class="btn-ghost ms-auto px-3 py-2 text-sm"
          :class="
            copyFeedback === t('transform.copied')
              ? 'border-accent text-accent hover:text-accent'
              : ''
          "
          :disabled="!canCopy"
          @click="copyResult"
        >
          <Icon :name="copyFeedback === t('transform.copied') ? 'check' : 'copy'" />
          {{ copyFeedback || t('transform.copy') }}
        </button>
      </header>
      <div class="px-5 py-5 sm:px-6 sm:py-6">
        <MarkdownPreview
          :content="result.result_text"
          :dir="resultDir"
          class="!border-0 !bg-transparent !p-0"
        />
      </div>
      <div class="px-5 pb-5 sm:px-6">
        <HistoryFeedback
          :key="result.id"
          :history-id="result.id"
          :my-reaction="result.my_reaction"
        />
      </div>
    </section>
  </div>
</template>
