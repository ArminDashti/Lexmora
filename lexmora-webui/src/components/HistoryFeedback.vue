<script setup lang="ts">
import { computed, ref } from 'vue'
import { api } from '../api/client'
import Icon from './Icon.vue'
import { useI18n } from '../i18n'
import { Badge } from './ui/badge'
import { Button } from './ui/button'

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

const likeVariant = computed(() => (myReaction.value === 1 ? 'default' : 'ghost'))
const dislikeVariant = computed(() => (myReaction.value === -1 ? 'destructive' : 'ghost'))
</script>

<template>
  <div class="border-t border-border pt-3">
    <div class="flex flex-wrap items-center gap-2">
      <Button
        size="sm"
        :variant="likeVariant"
        :aria-pressed="myReaction === 1"
        :aria-label="t('feedback.like')"
        :title="t('feedback.like')"
        :disabled="reacting"
        @click="react(1)"
      >
        <Icon name="like" />
      </Button>
      <Button
        size="sm"
        :variant="dislikeVariant"
        :aria-pressed="myReaction === -1"
        :aria-label="t('feedback.dislike')"
        :title="t('feedback.dislike')"
        :disabled="reacting"
        @click="react(-1)"
      >
        <Icon name="dislike" />
      </Button>
    </div>

    <Badge v-if="error" variant="destructive" class="mt-2 gap-1.5" role="alert">
      <Icon name="alert" />
      {{ error }}
    </Badge>
  </div>
</template>


