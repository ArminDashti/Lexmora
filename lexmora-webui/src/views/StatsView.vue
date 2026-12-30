<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api, type StatsResponse } from '../api/client'
import Icon from '../components/Icon.vue'
import { Badge } from '../components/ui/badge'
import { Card } from '../components/ui/card'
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

    <div v-if="loading" class="flex items-center gap-2 text-sm text-muted-foreground">
      <Icon name="loader" class="animate-spin" />
      {{ t('common.loading') }}
    </div>
    <div v-else-if="error" class="flex items-center gap-1.5 text-sm text-danger" role="alert">
      <Icon name="alert" />
      {{ error }}
    </div>

    <Card v-else-if="stats" class="overflow-x-auto">
      <table class="w-full text-start text-sm">
        <thead class="border-b border-border bg-muted/50 text-muted-foreground">
          <tr>
            <th class="px-4 py-3 font-medium">{{ t('stats.period') }}</th>
            <th v-for="cat in categories" :key="cat" class="px-4 py-3 font-medium">
              {{ t(`stats.cat.${cat}`) }}
            </th>
            <th class="px-4 py-3 font-semibold">{{ t('stats.total') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="period in periods" :key="period" class="border-b border-border last:border-0">
            <td class="px-4 py-3 font-medium text-foreground">{{ t(`stats.period.${period}`) }}</td>
            <td
              v-for="cat in categories"
              :key="cat"
              class="px-4 py-3 tabular-nums"
              :class="stats[period][cat] ? 'text-foreground/80' : 'text-muted-foreground/50'"
            >
              {{ stats[period][cat] }}
            </td>
            <td class="px-4 py-3">
              <Badge
                variant="outline"
                class="border-accent/40 font-semibold tabular-nums text-accent"
              >
                {{ stats[period].total }}
              </Badge>
            </td>
          </tr>
        </tbody>
      </table>
    </Card>
  </div>
</template>
