<script setup lang="ts">
import { computed } from 'vue'
import { isAdmin, type HistoryRecord } from '../api/client'
import Icon from './Icon.vue'
import HistoryFeedback, { type FeedbackState } from './HistoryFeedback.vue'
import MarkdownPreview from './MarkdownPreview.vue'
import { formatLocalDateTime } from '../utils/datetime'
import { textDir } from '../utils/textDirection'
import { useI18n } from '../i18n'

const { t } = useI18n()
const props = defineProps<{ item: HistoryRecord }>()
defineEmits<{ close: []; 'feedback-changed': [state: FeedbackState] }>()

const localDate = computed(() =>
  formatLocalDateTime(props.item.created_at, props.item.formatted_date)
)
</script>

<template>
  <div class="fixed inset-0 z-50 flex items-center justify-center bg-black/70 p-4" @click.self="$emit('close')">
    <div class="card max-h-[90vh] w-full max-w-2xl overflow-y-auto">
      <div class="mb-4 flex items-start justify-between">
        <div>
          <h3 class="flex items-center gap-2 text-lg font-semibold text-ink">
            <Icon name="history" class="text-accent" />
            {{ t('modal.details') }}
          </h3>
          <p class="text-sm text-muted">{{ localDate }}</p>
        </div>
        <button class="inline-flex text-muted hover:text-ink" @click="$emit('close')">
          <Icon name="close" />
        </button>
      </div>

      <dl class="space-y-4 text-sm">
        <div>
          <dt class="text-muted">{{ t('common.type') }}</dt>
          <dd class="text-ink">{{ item.type_display }}</dd>
        </div>
        <div>
          <dt class="text-muted">Mode</dt>
          <dd class="text-ink">{{ item.mode || '—' }}</dd>
        </div>
        <div v-if="isAdmin()">
          <dt class="text-muted">{{ t('common.model') }}</dt>
          <dd class="text-ink">{{ item.model }}</dd>
        </div>
        <div v-if="isAdmin()">
          <dt class="text-muted">{{ t('modal.instruction') }}</dt>
          <dd class="text-ink">{{ item.instruction_key }}</dd>
        </div>
        <div>
          <dt class="text-muted">{{ t('common.input') }}</dt>
          <dd
            class="whitespace-pre-wrap rounded-lg border border-surface-border bg-surface p-3 text-ink"
            :dir="textDir(item.input_text)"
          >
            {{ item.input_text }}
          </dd>
        </div>
        <div>
          <dt class="text-muted">{{ t('common.result') }}</dt>
          <dd>
            <MarkdownPreview :content="item.result_text" />
          </dd>
        </div>
      </dl>
      <HistoryFeedback
        class="mt-4"
        :history-id="item.id"
        :my-reaction="item.my_reaction"
        @change="$emit('feedback-changed', $event)"
      />
    </div>
  </div>
</template>
