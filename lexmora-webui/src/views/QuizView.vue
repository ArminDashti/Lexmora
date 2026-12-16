<script setup lang="ts">
import { computed, ref } from 'vue'
import { api, type QuizQuestion } from '../api/client'
import Icon from '../components/Icon.vue'
import { useI18n } from '../i18n'

const { t } = useI18n()

type Phase = 'setup' | 'play' | 'done'

const phase = ref<Phase>('setup')
const count = ref(10)
const loading = ref(false)
const deleting = ref(false)
const error = ref('')

const questions = ref<QuizQuestion[]>([])
const index = ref(0)
const revealed = ref(false)

const current = computed(() => questions.value[index.value] ?? null)
const isLast = computed(() => index.value >= questions.value.length - 1)

async function startQuiz() {
  error.value = ''
  const n = Math.floor(Number(count.value))
  if (!Number.isFinite(n) || n < 1 || n > 50) {
    error.value = t('quiz.countRange', { min: 1, max: 50 })
    return
  }
  loading.value = true
  try {
    const result = await api.createQuiz({ count: n })
    questions.value = result.questions
    index.value = 0
    revealed.value = false
    phase.value = 'play'
  } catch (e) {
    error.value = e instanceof Error ? e.message : t('quiz.startFailed')
  } finally {
    loading.value = false
  }
}

function onPrimary() {
  if (!revealed.value) {
    revealed.value = true
    return
  }
  if (isLast.value) {
    phase.value = 'done'
    return
  }
  index.value += 1
  revealed.value = false
}

async function deleteCurrent() {
  if (!current.value || deleting.value) return
  deleting.value = true
  error.value = ''
  const id = current.value.history_id
  try {
    await api.deleteHistory(id)
    questions.value = questions.value.filter((q) => q.history_id !== id)
    if (!questions.value.length) {
      phase.value = 'done'
      return
    }
    if (index.value >= questions.value.length) {
      index.value = questions.value.length - 1
    }
    revealed.value = false
  } catch (e) {
    error.value = e instanceof Error ? e.message : t('quiz.deleteFailed')
  } finally {
    deleting.value = false
  }
}

function restart() {
  phase.value = 'setup'
  questions.value = []
  index.value = 0
  revealed.value = false
  error.value = ''
}
</script>

<template>
  <div class="space-y-6">
    <h1 class="page-title">
      <span class="page-title-icon" aria-hidden="true"><Icon name="answer" class="h-5 w-5" /></span>
      {{ t('quiz.title') }}
    </h1>

    <div v-if="error" class="flex items-center gap-1.5 text-sm text-danger" role="alert">
      <Icon name="alert" />
      {{ error }}
    </div>

    <div v-if="phase === 'setup'" class="card space-y-5">
      <div class="w-full max-w-[12rem]">
        <label class="mb-1 block text-sm text-muted">{{ t('quiz.countLabel') }}</label>
        <input
          v-model.number="count"
          type="number"
          min="1"
          max="50"
          class="input-field"
        />
      </div>

      <button type="button" class="btn-primary" :disabled="loading" @click="startQuiz">
        <Icon name="start" />
        {{ loading ? t('quiz.starting') : t('quiz.start') }}
      </button>
    </div>

    <div v-else-if="phase === 'play' && current" class="card space-y-5">
      <div class="flex flex-wrap items-center justify-between gap-2 text-sm text-muted">
        <span>{{ t('quiz.questionOf', { current: index + 1, total: questions.length }) }}</span>
        <span>{{ current.type_display }}</span>
      </div>

      <div>
        <p class="mb-1 text-xs uppercase tracking-wide text-muted">{{ t('quiz.english') }}</p>
        <div class="rounded-lg border border-surface-border bg-surface p-4 text-ink whitespace-pre-wrap">
          {{ current.prompt }}
        </div>
      </div>

      <div>
        <p class="mb-1 text-xs uppercase tracking-wide text-muted">{{ t('quiz.persian') }}</p>
        <div
          class="rounded-lg border p-4 whitespace-pre-wrap min-h-[3.5rem]"
          :class="
            revealed
              ? 'border-accent bg-surface-raised text-ink'
              : 'border-surface-border bg-surface text-muted'
          "
          dir="rtl"
        >
          {{ revealed ? current.answer : '—' }}
        </div>
      </div>

      <div class="flex flex-wrap items-center justify-center gap-3">
        <button
          type="button"
          class="inline-flex items-center gap-2 rounded-lg border border-danger/50 px-4 py-2 text-sm text-danger transition hover:border-danger hover:bg-danger/10"
          :disabled="deleting"
          @click="deleteCurrent"
        >
          <Icon name="delete" />
          {{ deleting ? t('common.deleting') : t('common.delete') }}
        </button>
        <button type="button" class="btn-primary" @click="onPrimary">
          <Icon :name="!revealed ? 'answer' : isLast ? 'finish' : 'next'" />
          {{ !revealed ? t('quiz.answer') : isLast ? t('quiz.finish') : t('quiz.next') }}
        </button>
      </div>
    </div>

    <div v-else-if="phase === 'done'" class="card space-y-5 text-center">
      <h2 class="flex items-center justify-center gap-2.5 text-xl font-semibold text-ink">
        <span class="page-title-icon" aria-hidden="true"><Icon name="finish" class="h-5 w-5" /></span>
        {{ t('quiz.complete') }}
      </h2>
      <button type="button" class="btn-primary" @click="restart">
        <Icon name="restart" />
        {{ t('quiz.restart') }}
      </button>
    </div>
  </div>
</template>
