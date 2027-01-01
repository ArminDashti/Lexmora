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
      class="max-h-[90vh] max-w-2xl gap-0"
      @pointer-down-outside="(e: Event) => e.preventDefault()"
      @escape-key-down="(e: KeyboardEvent) => e.preventDefault()"
    >
      <DialogHeader class="mb-5 space-y-1.5">
        <div class="flex items-start justify-between gap-4">
          <div class="min-w-0">
            <DialogTitle class="flex items-center gap-2 text-base font-semibold leading-normal text-ink">
              <span class="page-title-icon h-8 w-8" aria-hidden="true">
                <Icon name="history" class="h-4 w-4" />
              </span>
              {{ t('modal.details') }}
            </DialogTitle>
            <DialogDescription class="mt-1 text-xs text-muted">{{ localDate }}</DialogDescription>
          </div>
          <button
            class="btn-ghost h-8 w-8 shrink-0 rounded-lg px-0 py-0"
            :aria-label="t('users.cancel')"
            @click="emit('close')"
          >
            <Icon name="close" />
          </button>
        </div>
      </DialogHeader>

      <dl class="space-y-4 text-sm">
        <div class="grid gap-4 sm:grid-cols-2">
          <div>
            <dt class="text-xs font-medium uppercase tracking-wide text-muted">{{ t('common.type') }}</dt>
            <dd class="mt-1 text-ink">{{ item.type_display }}</dd>
          </div>
          <div>
            <dt class="text-xs font-medium uppercase tracking-wide text-muted">Mode</dt>
            <dd class="mt-1 text-ink">{{ item.mode || '—' }}</dd>
          </div>
          <div v-if="isAdmin()">
            <dt class="text-xs font-medium uppercase tracking-wide text-muted">{{ t('common.model') }}</dt>
            <dd class="mt-1 truncate font-geek text-xs text-ink">{{ item.model }}</dd>
          </div>
          <div v-if="isAdmin()">
            <dt class="text-xs font-medium uppercase tracking-wide text-muted">
              {{ t('modal.instruction') }}
            </dt>
            <dd class="mt-1 truncate font-geek text-xs text-ink">{{ item.instruction_key }}</dd>
          </div>
        </div>
        <div>
          <dt class="text-xs font-medium uppercase tracking-wide text-muted">{{ t('common.input') }}</dt>
          <dd
            class="mt-1.5 whitespace-pre-wrap rounded-xl border border-surface-border bg-surface-raised/60 p-3.5 leading-relaxed text-ink"
            :dir="textDir(item.input_text)"
          >
            {{ item.input_text }}
          </dd>
        </div>
        <div>
          <dt class="text-xs font-medium uppercase tracking-wide text-muted">{{ t('common.result') }}</dt>
          <dd class="mt-1.5">
            <MarkdownPreview :content="item.result_text" />
          </dd>
        </div>
      </dl>
      <HistoryFeedback
        class="mt-5"
        :history-id="item.id"
        :my-reaction="item.my_reaction"
        @change="emit('feedback-changed', $event)"
      />
    </DialogContent>
  </Dialog>
</template>
