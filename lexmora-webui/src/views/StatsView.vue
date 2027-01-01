<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api, type StatsResponse } from '../api/client'
import Icon from '../components/Icon.vue'
import { Badge } from '../components/ui/badge'
import { Card } from '../components/ui/card'
import ViewHeader from '../components/ViewHeader.vue'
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
    <ViewHeader icon="stats" :title="t('nav.stats')" />

    <div v-if="loading" class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
      <div v-for="n in 3" :key="n" class="skeleton h-24" />
    </div>
    <p
      v-else-if="error"
      class="flex items-center gap-2 rounded-lg border border-destructive/40 bg-destructive/10 px-3 py-2 text-sm text-destructive"
      role="alert"
    >
      <Icon name="alert" />
      {{ error }}
    </p>

    <Card v-else-if="stats" class="overflow-hidden p-0">
      <div class="overflow-x-auto">
        <table class="data-table text-start">
          <thead>
            <tr>
              <th>{{ t('stats.period') }}</th>
              <th v-for="cat in categories" :key="cat">{{ t(`stats.cat.${cat}`) }}</th>
              <th class="text-end">{{ t('stats.total') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="period in periods" :key="period" class="hover:bg-muted/40">
              <td class="font-medium text-foreground">{{ t(`stats.period.${period}`) }}</td>
              <td
                v-for="cat in categories"
                :key="cat"
                class="tabular-nums"
                :class="stats[period][cat] ? 'text-foreground/80' : 'text-muted-foreground/50'"
              >
                {{ stats[period][cat] }}
              </td>
              <td class="text-end">
                <Badge variant="outline" class="border-accent/40 font-semibold tabular-nums text-accent">
                  {{ stats[period].total }}
                </Badge>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </Card>
  </div>
</template>
