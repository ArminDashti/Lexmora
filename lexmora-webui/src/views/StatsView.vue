<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api, type StatsResponse } from '../api/client'
import Icon from '../components/Icon.vue'
import { useI18n } from '../i18n'

const { t } = useI18n()
const stats = ref<StatsResponse | null>(null)
const loading = ref(true)
const error = ref('')

const periods = ['today', 'yesterday', 'week', 'month', 'all_time'] as const

const categories = [
  'simplify',
  'en_fa',
  'fa_en',
  'term',
  'refine',
  'symptoms',
  'compare',
  'grammar',
] as const

onMounted(async () => {
  try {
    stats.value = await api.getStats()
  } catch (e) {
    error.value = e instanceof Error ? e.message : t('stats.loadFailed')
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <div class="space-y-6">
    <h1 class="page-title">
      <span class="page-title-icon" aria-hidden="true"><Icon name="stats" class="h-5 w-5" /></span>
      {{ t('nav.stats') }}
    </h1>

    <div v-if="loading" class="flex items-center gap-2 text-muted">
      <Icon name="loader" class="animate-spin" />
      {{ t('common.loading') }}
    </div>
    <div v-else-if="error" class="flex items-center gap-1.5 text-danger" role="alert">
      <Icon name="alert" />
      {{ error }}
    </div>

    <div v-else-if="stats" class="card overflow-x-auto p-0">
      <table class="w-full text-start text-sm">
        <thead class="border-b border-surface-border bg-surface text-muted">
          <tr>
            <th class="px-4 py-3">{{ t('stats.period') }}</th>
            <th v-for="cat in categories" :key="cat" class="px-4 py-3">
              {{ t(`stats.cat.${cat}`) }}
            </th>
            <th class="px-4 py-3 font-semibold">{{ t('stats.total') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="period in periods" :key="period" class="border-b border-surface-border">
            <td class="px-4 py-3 font-medium text-ink">{{ t(`stats.period.${period}`) }}</td>
            <td v-for="cat in categories" :key="cat" class="px-4 py-3 text-ink/80">
              {{ stats[period][cat] }}
            </td>
            <td class="px-4 py-3 font-semibold text-accent">{{ stats[period].total }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
