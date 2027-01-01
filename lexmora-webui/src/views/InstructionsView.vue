<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { api } from '../api/client'
import Icon from '../components/Icon.vue'
import { useI18n } from '../i18n'

const { t } = useI18n()
import {
  buildInstructionKey,
  instructionKeyFilename,
  type InstructionContext,
} from '../utils/instructionKey'
import { textDir } from '../utils/textDirection'
import { Badge } from '../components/ui/badge'
import { Button } from '../components/ui/button'
import { Card } from '../components/ui/card'
import ViewHeader from '../components/ViewHeader.vue'
import { Textarea } from '../components/ui/textarea'

const route = useRoute()

const content = ref('')
const loading = ref(true)
const saving = ref(false)
const error = ref('')
const saved = ref(false)

const context = computed<InstructionContext>(() => ({
  operation: String(route.query.operation ?? ''),
  direction: route.query.direction ? String(route.query.direction) : undefined,
  mode: route.query.mode ? String(route.query.mode) : undefined,
  topic: route.query.topic ? String(route.query.topic) : undefined,
  style: route.query.style ? String(route.query.style) : undefined,
  language: route.query.language ? String(route.query.language) : undefined,
}))

const instructionKey = computed(() => buildInstructionKey(context.value))

const hasContext = computed(() => !!context.value.operation && !!instructionKey.value)

async function load() {
  if (!instructionKey.value) {
    loading.value = false
    content.value = ''
    return
  }

  loading.value = true
  error.value = ''
  saved.value = false
  try {
    const item = await api.getInstruction(instructionKey.value)
    content.value = item.content
  } catch (e) {
    error.value = e instanceof Error ? e.message : t('instructions.loadFailed')
    content.value = ''
  } finally {
    loading.value = false
  }
}

async function save() {
  if (!instructionKey.value) return
  saving.value = true
  error.value = ''
  saved.value = false
  try {
    await api.updateInstruction(instructionKey.value, content.value)
    saved.value = true
  } catch (e) {
    error.value = e instanceof Error ? e.message : t('common.saveFailed')
  } finally {
    saving.value = false
  }
}

watch(instructionKey, load, { immediate: true })
</script>

<template>
  <div class="space-y-6">
    <ViewHeader icon="instruction" :title="t('transform.instruction')" />

    <Card v-if="!hasContext" class="mx-auto max-w-2xl space-y-4 p-6">
      <div class="flex items-start gap-3">
        <span class="page-title-icon h-9 w-9" aria-hidden="true">
          <Icon name="info" />
        </span>
        <p class="text-sm leading-relaxed text-ink/80">{{ t('instructions.intro') }}</p>
      </div>
      <Button as-child variant="outline" size="sm" class="w-fit">
        <RouterLink to="/transform">
          <Icon name="prev" />
          {{ t('instructions.back') }}
        </RouterLink>
      </Button>
    </Card>

    <Card v-else class="space-y-5 p-5 sm:p-6">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <h2 class="flex min-w-0 items-center gap-2 text-sm font-semibold text-foreground">
          <Icon name="instruction" class="text-accent" />
          <span class="truncate font-geek text-xs sm:text-sm">{{ instructionKeyFilename(instructionKey!) }}</span>
        </h2>
        <Button as-child variant="outline" size="sm">
          <RouterLink to="/transform">
            <Icon name="prev" />
            {{ t('instructions.back') }}
          </RouterLink>
        </Button>
      </div>

      <div v-if="loading" class="space-y-3">
        <div class="skeleton h-4 w-40" />
        <div class="skeleton h-[22rem] w-full" />
      </div>

      <template v-else>
        <Textarea
          :value="content"
          rows="20"
          class="min-h-[22rem] font-geek text-sm leading-relaxed"
          :dir="textDir(content)"
          @input="content = ($event.target as HTMLTextAreaElement).value"
        />

        <div class="flex flex-wrap items-center gap-4 border-t border-surface-border pt-4">
          <Button :disabled="saving" @click="save">
            <Icon :name="saving ? 'loader' : 'save'" :class="saving ? 'animate-spin' : ''" />
            {{ saving ? t('common.saving') : t('instructions.save') }}
          </Button>
          <Badge v-if="saved" variant="default" class="gap-1.5 text-sm font-medium" role="status">
            <Icon name="check" />
            {{ t('common.saved') }}
          </Badge>
          <span v-if="error" class="inline-flex items-center gap-1.5 text-sm text-danger" role="alert">
            <Icon name="alert" />
            {{ error }}
          </span>
        </div>
      </template>
    </Card>
  </div>
</template>
