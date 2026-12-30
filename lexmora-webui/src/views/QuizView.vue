<script setup lang="ts">
import { computed, ref } from 'vue'
import { api, type QuizQuestion } from '../api/client'
import Icon from '../components/Icon.vue'
import { useI18n } from '../i18n'
import { Badge } from '../components/ui/badge'
import { Button } from '../components/ui/button'
import { Card } from '../components/ui/card'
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
    <h1 class="page-title">
      <span class="page-title-icon" aria-hidden="true"><Icon name="answer" class="h-5 w-5" /></span>
      {{ t('quiz.title') }}
    </h1>

    <div v-if="error" class="flex items-center gap-1.5 text-sm text-danger" role="alert">
      <Icon name="alert" />
      {{ error }}
    </div>

    <Card v-if="phase === 'setup'" class="space-y-5 p-6">
      <div class="w-full max-w-[12rem]">
        <label for="quiz-count" class="mb-1.5 block text-sm text-muted-foreground">
          {{ t('quiz.countLabel') }}
        </label>
        <Input
          id="quiz-count"
          :value="count"
          type="number"
          min="1"
          max="50"
          class="tabular-nums"
          @input="count = Number(($event.target as HTMLInputElement).value)"
        />
      </div>

      <Button :disabled="loading" @click="startQuiz">
        <Icon name="start" />
        {{ loading ? t('quiz.starting') : t('quiz.start') }}
      </Button>
    </Card>

    <Card v-else-if="phase === 'play' && current" class="space-y-5 p-6">
      <div class="space-y-3">
        <div class="flex flex-wrap items-center justify-between gap-2 text-sm">
          <Badge variant="secondary" class="tabular-nums">
            {{ t('quiz.questionOf', { current: index + 1, total: questions.length }) }}
          </Badge>
          <Badge variant="outline" class="text-muted-foreground">{{ current.type_display }}</Badge>
        </div>
        <div class="h-1.5 w-full overflow-hidden rounded-full bg-muted">
          <div
            class="h-full rounded-full bg-primary transition-all"
            :style="{ width: `${((index + 1) / questions.length) * 100}%` }"
          />
        </div>
      </div>

      <div>
        <p class="mb-1.5 text-xs uppercase tracking-wide text-muted-foreground">{{ t('quiz.english') }}</p>
        <div class="whitespace-pre-wrap rounded-md border border-border bg-muted/40 p-4 text-foreground">
          {{ current.prompt }}
        </div>
      </div>

      <div>
        <p class="mb-1.5 text-xs uppercase tracking-wide text-muted-foreground">{{ t('quiz.persian') }}</p>
        <div
          class="min-h-[3.5rem] whitespace-pre-wrap rounded-md border p-4 transition-colors"
          :class="
            revealed
              ? 'border-accent bg-accent/10 text-foreground'
              : 'border-border bg-muted/30 text-muted-foreground'
          "
          dir="rtl"
        >
          {{ revealed ? current.answer : '—' }}
        </div>
      </div>

      <div class="flex flex-wrap items-center justify-center gap-3">
        <Button
          variant="outline"
          class="border-destructive/50 text-destructive hover:border-destructive hover:bg-destructive/10 hover:text-destructive"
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

    <Card v-else-if="phase === 'done'" class="space-y-5 p-6 text-center">
      <h2 class="flex items-center justify-center gap-2.5 text-xl font-semibold text-foreground">
        <span class="page-title-icon" aria-hidden="true"><Icon name="finish" class="h-5 w-5" /></span>
        {{ t('quiz.complete') }}
      </h2>
      <Button @click="restart">
        <Icon name="restart" />
        {{ t('quiz.restart') }}
      </Button>
    </Card>
  </div>
</template>
