<script setup lang="ts">
import { computed } from 'vue'
import { isAdmin, type HistoryRecord } from '../api/client'
import Icon from './Icon.vue'
import HistoryFeedback, { type FeedbackState } from './HistoryFeedback.vue'
import MarkdownPreview from './MarkdownPreview.vue'
import { formatLocalDateTime } from '../utils/datetime'
import { textDir } from '../utils/textDirection'
import { useI18n } from '../i18n'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogDescription,
} from './ui/dialog'

const { t } = useI18n()
const props = defineProps<{ item: HistoryRecord }>()
const emit = defineEmits<{ close: []; 'feedback-changed': [state: FeedbackState] }>()

const localDate = computed(() =>
  formatLocalDateTime(props.item.created_at, props.item.formatted_date)
)

function onOpenChange(open: boolean) {
  if (!open) emit('close')
}
</script>

<template>
  <Dialog :open="true" @update:open="onOpenChange">
    <DialogContent
      class="max-h-[90vh] max-w-2xl gap-0 overflow-y-auto sm:rounded-xl"
      @pointer-down-outside="(e: Event) => e.preventDefault()"
      @escape-key-down="(e: KeyboardEvent) => e.preventDefault()"
    >
      <DialogHeader class="mb-4">
        <div class="flex items-start justify-between">
          <div>
            <DialogTitle class="flex items-center gap-2 text-lg font-semibold leading-normal text-ink">
              <Icon name="history" class="text-accent" />
              {{ t('modal.details') }}
            </DialogTitle>
            <DialogDescription class="text-sm text-muted">{{ localDate }}</DialogDescription>
          </div>
          <button class="inline-flex text-muted hover:text-ink" @click="emit('close')">
            <Icon name="close" />
          </button>
        </div>
      </DialogHeader>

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
        @change="emit('feedback-changed', $event)"
      />
    </DialogContent>
  </Dialog>
</template>
