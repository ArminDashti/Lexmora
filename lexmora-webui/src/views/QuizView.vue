<script setup lang="ts">
import { computed, ref } from 'vue'
import { api, type QuizQuestion } from '../api/client'
import Icon from '../components/Icon.vue'
import { useI18n } from '../i18n'
import { Badge } from '../components/ui/badge'
import { Button } from '../components/ui/button'
import { Card } from '../components/ui/card'
import ViewHeader from '../components/ViewHeader.vue'
import { Input } from '../components/ui/input'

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
    <ViewHeader icon="answer" :title="t('quiz.title')" />

    <p
      v-if="error"
      class="flex items-center gap-2 rounded-lg border border-destructive/40 bg-destructive/10 px-3 py-2 text-sm text-destructive"
      role="alert"
    >
      <Icon name="alert" />
      {{ error }}
    </p>

    <Card v-if="phase === 'setup'" class="max-w-xl space-y-5 p-6">
      <div>
        <label for="quiz-count" class="field-label">{{ t('quiz.countLabel') }}</label>
        <Input
          id="quiz-count"
          :value="count"
          type="number"
          min="1"
          max="50"
          class="w-full max-w-[12rem] tabular-nums"
          @input="count = Number(($event.target as HTMLInputElement).value)"
        />
      </div>

      <Button :disabled="loading" @click="startQuiz">
        <Icon :name="loading ? 'loader' : 'start'" :class="loading ? 'animate-spin' : ''" />
        {{ loading ? t('quiz.starting') : t('quiz.start') }}
      </Button>
    </Card>

    <Card v-else-if="phase === 'play' && current" class="mx-auto max-w-3xl space-y-6 p-5 sm:p-6">
      <div class="space-y-3">
        <div class="flex flex-wrap items-center justify-between gap-2 text-sm">
          <Badge variant="secondary" class="tabular-nums">
            {{ t('quiz.questionOf', { current: index + 1, total: questions.length }) }}
          </Badge>
          <Badge variant="outline" class="text-muted-foreground">{{ current.type_display }}</Badge>
        </div>
        <div class="h-1.5 w-full overflow-hidden rounded-full bg-muted">
          <div
            class="h-full rounded-full bg-primary transition-[width] duration-500 ease-smooth"
            :style="{ width: `${((index + 1) / questions.length) * 100}%` }"
          />
        </div>
      </div>

      <div>
        <p class="mb-2 text-xs font-semibold uppercase tracking-wide text-muted">{{ t('quiz.english') }}</p>
        <div
          class="whitespace-pre-wrap rounded-xl border border-border bg-surface-raised/70 p-4 text-base leading-relaxed text-foreground"
        >
          {{ current.prompt }}
        </div>
      </div>

      <div>
        <p class="mb-2 text-xs font-semibold uppercase tracking-wide text-muted">{{ t('quiz.persian') }}</p>
        <div
          class="min-h-[4.5rem] whitespace-pre-wrap rounded-xl border p-4 text-base leading-relaxed transition-colors duration-200"
          :class="
            revealed
              ? 'border-accent/50 bg-accent/10 text-foreground'
              : 'border-dashed border-border bg-muted/30 text-muted-foreground'
          "
          dir="rtl"
        >
          {{ revealed ? current.answer : '—' }}
        </div>
      </div>

      <div class="flex flex-wrap items-center justify-center gap-3">
        <Button
          variant="outline"
          class="border-destructive/40 text-destructive hover:border-destructive hover:bg-destructive/10 hover:text-destructive"
          :disabled="deleting"
          @click="deleteCurrent"
        >
          <Icon name="delete" />
          {{ deleting ? t('common.deleting') : t('common.delete') }}
        </Button>
        <Button @click="onPrimary">
          <Icon :name="!revealed ? 'answer' : isLast ? 'finish' : 'next'" />
          {{ !revealed ? t('quiz.answer') : isLast ? t('quiz.finish') : t('quiz.next') }}
        </Button>
      </div>
    </Card>

    <Card v-else-if="phase === 'done'" class="hx-rise mx-auto max-w-xl space-y-5 p-8 text-center">
      <span class="empty-state-icon mx-auto" aria-hidden="true">
        <Icon name="finish" class="h-6 w-6" />
      </span>
      <h2 class="text-xl font-semibold tracking-tight text-foreground">{{ t('quiz.complete') }}</h2>
      <Button class="mx-auto" @click="restart">
        <Icon name="restart" />
        {{ t('quiz.restart') }}
      </Button>
    </Card>
  </div>
</template>
