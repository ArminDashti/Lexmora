<script setup lang="ts">
import { ref } from 'vue'
import { api } from '../api/client'
import Icon from './Icon.vue'
import { useI18n } from '../i18n'

export interface FeedbackState {
  myReaction: number
}

const { t } = useI18n()
const props = defineProps<{
  historyId: string
  myReaction: number
}>()
const emit = defineEmits<{ change: [state: FeedbackState] }>()

const myReaction = ref(props.myReaction)
const reacting = ref(false)
const error = ref('')

async function react(value: number) {
  if (reacting.value) return
  reacting.value = true
  error.value = ''
  try {
    const result = await api.setReaction(props.historyId, value)
    myReaction.value = result.my_reaction
    emit('change', { myReaction: myReaction.value })
  } catch (e) {
    error.value = e instanceof Error ? e.message : t('feedback.reactionFailed')
  } finally {
    reacting.value = false
  }
}
</script>

<template>
  <div class="border-t border-surface-border pt-3">
    <div class="flex flex-wrap items-center gap-2">
      <button
        type="button"
        class="btn-ghost inline-flex items-center gap-1.5 px-2 py-1 text-sm"
        :class="{ 'text-accent': myReaction === 1 }"
        :aria-pressed="myReaction === 1"
        :aria-label="t('feedback.like')"
        :title="t('feedback.like')"
        :disabled="reacting"
        @click="react(1)"
      >
        <Icon name="like" />
      </button>
      <button
        type="button"
        class="btn-ghost inline-flex items-center gap-1.5 px-2 py-1 text-sm"
        :class="{ 'text-danger': myReaction === -1 }"
        :aria-pressed="myReaction === -1"
        :aria-label="t('feedback.dislike')"
        :title="t('feedback.dislike')"
        :disabled="reacting"
        @click="react(-1)"
      >
        <Icon name="dislike" />
      </button>
    </div>

    <p v-if="error" class="mt-2 flex items-center gap-1.5 text-sm text-danger" role="alert">
      <Icon name="alert" />
      {{ error }}
    </p>
  </div>
</template>
