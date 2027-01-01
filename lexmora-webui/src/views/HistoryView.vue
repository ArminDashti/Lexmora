<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { api, isAdmin, type HistoryRecord } from '../api/client'
import HistoryModal from '../components/HistoryModal.vue'
import type { FeedbackState } from '../components/HistoryFeedback.vue'
import Icon from '../components/Icon.vue'
import { HISTORY_TYPE_VALUES } from '../constants/historyTypes'
import { formatLocalDateTime } from '../utils/datetime'
import { useI18n } from '../i18n'
import { cn } from '../lib/utils'
import { Badge } from '../components/ui/badge'
import { Button } from '../components/ui/button'
import { Card } from '../components/ui/card'
import ViewHeader from '../components/ViewHeader.vue'
import { Input } from '../components/ui/input'

const { t } = useI18n()

const PAGE_SIZE = 50

const items = ref<HistoryRecord[]>([])
const total = ref(0)
const page = ref(1)
const loading = ref(true)
const error = ref('')
const sortBy = ref('datetime')
const sortOrder = ref('desc')
const typeFilters = ref<string[]>([])
const typeMenuOpen = ref(false)
const typeMenuRoot = ref<HTMLElement | null>(null)
const fromDate = ref('')
const toDate = ref('')
const showResultColumn = ref(false)
const selected = ref<HistoryRecord | null>(null)
const checkedIds = ref<Set<string>>(new Set())
const deleting = ref(false)

const totalPages = computed(() => Math.max(1, Math.ceil(total.value / PAGE_SIZE)))

const showModelColumn = isAdmin()
const tableColspan = computed(
  () => 7 + (showResultColumn.value ? 1 : 0) + (showModelColumn ? 1 : 0)
)

const typeFilterLabel = computed(() => {
  if (!typeFilters.value.length) return t('history.allTypes')
  if (typeFilters.value.length === 1) {
    return t(`historyType.${typeFilters.value[0]}`)
  }
  return t('history.typesCount', { count: typeFilters.value.length })
})

const showFilterFields = computed(
  () =>
    items.value.length > 0 ||
    total.value > 0 ||
    typeFilters.value.length > 0 ||
    !!fromDate.value ||
    !!toDate.value
)

const allChecked = computed(
  () => items.value.length > 0 && items.value.every((item) => checkedIds.value.has(item.id))
)

const someChecked = computed(() => checkedIds.value.size > 0)

function displayDate(item: HistoryRecord) {
  return formatLocalDateTime(item.created_at, item.formatted_date)
}

function onFeedbackChanged(state: FeedbackState) {
  if (!selected.value) return
  const apply = (item: HistoryRecord) => {
    item.my_reaction = state.myReaction
  }
  apply(selected.value)
  const row = items.value.find((i) => i.id === selected.value?.id)
  if (row && row !== selected.value) apply(row)
}

async function load(resetPage = false) {
  if (resetPage) page.value = 1
  loading.value = true
  error.value = ''
  try {
    const result = await api.getHistory({
      sort_by: sortBy.value,
      sort_order: sortOrder.value,
      type: typeFilters.value.length ? typeFilters.value : undefined,
      from: fromDate.value || undefined,
      to: toDate.value || undefined,
      limit: PAGE_SIZE,
      offset: (page.value - 1) * PAGE_SIZE,
    })
    items.value = result.items
    total.value = result.total
    const visible = new Set(items.value.map((i) => i.id))
    checkedIds.value = new Set([...checkedIds.value].filter((id) => visible.has(id)))
  } catch (e) {
    error.value = e instanceof Error ? e.message : t('history.loadFailed')
  } finally {
    loading.value = false
  }
}

function toggleType(value: string) {
  const next = new Set(typeFilters.value)
  if (next.has(value)) next.delete(value)
  else next.add(value)
  typeFilters.value = [...next]
  load(true)
}

function clearTypes() {
  typeFilters.value = []
  load(true)
}

function onDocClick(event: MouseEvent) {
  if (!typeMenuOpen.value || !typeMenuRoot.value) return
  if (!typeMenuRoot.value.contains(event.target as Node)) {
    typeMenuOpen.value = false
  }
}

function toggleSort(column: string) {
  if (sortBy.value === column) {
    sortOrder.value = sortOrder.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortBy.value = column
    sortOrder.value = column === 'datetime' ? 'desc' : 'asc'
  }
  load(true)
}

function toggleCheck(id: string, event: Event) {
  event.stopPropagation()
  const next = new Set(checkedIds.value)
  if (next.has(id)) next.delete(id)
  else next.add(id)
  checkedIds.value = next
}

function toggleSelectAll(event: Event) {
  const target = event.target as HTMLInputElement
  if (target.checked) {
    checkedIds.value = new Set(items.value.map((i) => i.id))
  } else {
    checkedIds.value = new Set()
  }
}

async function remove(id: string, event: Event) {
  event.stopPropagation()
  if (!confirm(t('history.confirmDeleteEntry'))) return
  try {
    await api.deleteHistory(id)
    await load()
    const next = new Set(checkedIds.value)
    next.delete(id)
    checkedIds.value = next
    if (selected.value?.id === id) selected.value = null
  } catch (e) {
    alert(e instanceof Error ? e.message : t('history.deleteFailed'))
  }
}

async function removeChecked() {
  if (!checkedIds.value.size) return
  const count = checkedIds.value.size
  if (!confirm(t('history.confirmDeleteMany', { count }))) return

  deleting.value = true
  error.value = ''
  const ids = [...checkedIds.value]
  const results = await Promise.allSettled(ids.map((id) => api.deleteHistory(id)))
  const failed = results.filter((r) => r.status === 'rejected').length
  const deleted = new Set(ids.filter((_, i) => results[i].status === 'fulfilled'))

  checkedIds.value = new Set([...checkedIds.value].filter((id) => !deleted.has(id)))
  if (selected.value && deleted.has(selected.value.id)) selected.value = null

  if (failed) {
    error.value = t('history.deletePartialFailed', { failed, total: ids.length })
  }
  deleting.value = false
  await load()
}

function sortIcon(column: string): 'sort' | 'arrowUp' | 'arrowDown' {
  if (sortBy.value !== column) return 'sort'
  return sortOrder.value === 'asc' ? 'arrowUp' : 'arrowDown'
}

function clearFilters() {
  typeFilters.value = []
  fromDate.value = ''
  toDate.value = ''
  load(true)
}

function goToPage(next: number) {
  if (next < 1 || next > totalPages.value || next === page.value) return
  page.value = next
  load()
}

onMounted(() => {
  document.addEventListener('click', onDocClick)
  load()
})

onUnmounted(() => {
  document.removeEventListener('click', onDocClick)
})
</script>

<template>
  <div class="space-y-6">
    <ViewHeader icon="history" :title="t('nav.history')" />

    <p
      v-if="error"
      class="flex items-center gap-2 rounded-lg border border-destructive/40 bg-destructive/10 px-3 py-2 text-sm text-destructive"
      role="alert"
    >
      <Icon name="alert" />
      {{ error }}
    </p>

    <Card v-if="showFilterFields" class="p-3 sm:p-4">
      <div class="flex flex-wrap items-end gap-3">
        <div class="relative min-w-[12rem] flex-1 sm:flex-none sm:w-52">
          <label class="field-label mb-1 flex items-center gap-1.5">{{ t('history.type') }}</label>
          <Button
            variant="outline"
            class="w-full justify-between font-normal"
            @click="typeMenuOpen = !typeMenuOpen"
          >
            <span class="truncate">{{ typeFilterLabel }}</span>
            <Icon name="chevronDown" :class="cn('text-muted-foreground transition-transform duration-200', { 'rotate-180': typeMenuOpen })" />
          </Button>
          <div
            v-if="typeMenuOpen"
            class="absolute z-30 mt-2 max-h-64 w-full min-w-[13rem] overflow-y-auto rounded-xl border border-border bg-popover p-1.5 text-popover-foreground shadow-pop"
          >
            <button
              type="button"
              class="mb-1 w-full rounded-lg px-2.5 py-2 text-start text-sm text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground"
              @click="clearTypes"
            >
              {{ t('history.allTypes') }}
            </button>
            <label
              v-for="typeValue in HISTORY_TYPE_VALUES"
              :key="typeValue"
              class="flex cursor-pointer items-center justify-between gap-2 rounded-lg px-2.5 py-2 text-sm text-foreground transition-colors hover:bg-secondary"
            >
              {{ t(`historyType.${typeValue}`) }}
              <input
                type="checkbox"
                role="switch"
                class="toggle-switch"
                :checked="typeFilters.includes(typeValue)"
                @change="toggleType(typeValue)"
              />
            </label>
          </div>
        </div>

        <div class="min-w-[9rem] flex-1 sm:flex-none sm:w-40">
          <label class="field-label mb-1 flex items-center gap-1.5">
            <Icon name="calendar" class="h-3.5 w-3.5 text-muted" />
            {{ t('history.from') }}
          </label>
          <Input
            type="date"
            class="min-w-0"
            :value="fromDate"
            @change="fromDate = ($event.target as HTMLInputElement).value; load(true)"
          />
        </div>

        <div class="min-w-[9rem] flex-1 sm:flex-none sm:w-40">
          <label class="field-label mb-1 flex items-center gap-1.5">
            <Icon name="calendar" class="h-3.5 w-3.5 text-muted" />
            {{ t('history.to') }}
          </label>
          <Input
            type="date"
            class="min-w-0"
            :value="toDate"
            @change="toDate = ($event.target as HTMLInputElement).value; load(true)"
          />
        </div>

        <div class="flex flex-wrap items-center gap-2 sm:ms-auto">
          <Button
            v-if="fromDate || toDate || typeFilters.length"
            variant="ghost"
            @click="clearFilters"
          >
            <Icon name="clear" />
            {{ t('history.clearFilters') }}
          </Button>
          <Button variant="ghost" @click="showResultColumn = !showResultColumn">
            <Icon name="filter" />
            {{ showResultColumn ? t('history.hideResult') : t('history.showResult') }}
          </Button>
          <Button
            variant="destructive"
            :disabled="!someChecked || deleting"
            @click="removeChecked"
          >
            <Icon name="delete" />
            {{ deleting ? t('common.deleting') : t('common.delete') }}
            <span
              v-if="someChecked"
              class="ms-1 rounded-full bg-white/20 px-1.5 text-[0.7rem] font-semibold tabular-nums"
            >
              {{ checkedIds.size }}
            </span>
          </Button>
        </div>
      </div>
    </Card>

    <Card class="overflow-hidden p-0">
      <div class="overflow-x-auto">
        <table class="data-table text-center">
          <thead>
            <tr>
              <th class="w-10 px-4 py-3">
                <input
                  type="checkbox"
                  class="accent-accent"
                  :checked="allChecked"
                  :disabled="items.length === 0"
                  @click.stop
                  @change="toggleSelectAll"
                />
              </th>
              <th class="cursor-pointer transition-colors hover:text-foreground" @click="toggleSort('type')">
                <span class="inline-flex items-center gap-1">
                  {{ t('common.type') }}
                  <Icon :name="sortIcon('type')" class="h-3.5 w-3.5" />
                </span>
              </th>
              <th class="cursor-pointer transition-colors hover:text-foreground" @click="toggleSort('mode')">
                <span class="inline-flex items-center gap-1">
                  {{ t('transform.mode') }}
                  <Icon :name="sortIcon('mode')" class="h-3.5 w-3.5" />
                </span>
              </th>
              <th>{{ t('common.input') }}</th>
              <th v-if="showResultColumn">{{ t('common.result') }}</th>
              <th
                v-if="showModelColumn"
                class="cursor-pointer transition-colors hover:text-foreground"
                @click="toggleSort('model')"
              >
                <span class="inline-flex items-center gap-1">
                  {{ t('common.model') }}
                  <Icon :name="sortIcon('model')" class="h-3.5 w-3.5" />
                </span>
              </th>
              <th class="cursor-pointer transition-colors hover:text-foreground" @click="toggleSort('datetime')">
                <span class="inline-flex items-center gap-1">
                  {{ t('history.datetime') }}
                  <Icon :name="sortIcon('datetime')" class="h-3.5 w-3.5" />
                </span>
              </th>
              <th>{{ t('feedback.title') }}</th>
              <th class="w-12"></th>
            </tr>
          </thead>
          <tbody>
            <tr v-if="loading">
              <td :colspan="tableColspan" class="px-4 py-12">
                <span class="inline-flex items-center gap-2 text-sm text-muted-foreground">
                  <Icon name="loader" class="animate-spin" />
                  {{ t('common.loading') }}
                </span>
              </td>
            </tr>
            <tr v-else-if="items.length === 0">
              <td :colspan="tableColspan" class="px-4 py-0">
                <div class="empty-state">
                  <span class="empty-state-icon" aria-hidden="true">
                    <Icon name="history" class="h-6 w-6" />
                  </span>
                  <span class="empty-state-title">{{ t('history.noHistory') }}</span>
                </div>
              </td>
            </tr>
            <tr
              v-for="item in items"
              :key="item.id"
              class="cursor-pointer hover:bg-accent/[0.06]"
              :class="{ 'bg-accent/[0.08]': checkedIds.has(item.id) }"
              @click="selected = item"
            >
              <td class="px-4 py-3" @click.stop>
                <input
                  type="checkbox"
                  class="accent-accent"
                  :checked="checkedIds.has(item.id)"
                  @change="toggleCheck(item.id, $event)"
                />
              </td>
              <td class="px-4 py-3">
                <Badge variant="secondary" class="font-medium">
                  <span class="table-cell-truncate block max-w-40">{{ item.type_display }}</span>
                </Badge>
              </td>
              <td class="px-4 py-3">
                <span class="table-cell-truncate block" :title="item.mode">{{ item.mode || '—' }}</span>
              </td>
              <td class="px-4 py-3">
                <span class="table-cell-truncate block" :title="item.input_text">{{
                  item.input_text
                }}</span>
              </td>
              <td v-if="showResultColumn" class="px-4 py-3">
                <span class="table-cell-truncate block" :title="item.result_text">{{
                  item.result_text
                }}</span>
              </td>
              <td v-if="showModelColumn" class="px-4 py-3">
                <span class="table-cell-truncate block text-xs text-muted">{{ item.model }}</span>
              </td>
              <td class="whitespace-nowrap px-4 py-3 text-xs text-muted">{{ displayDate(item) }}</td>
              <td class="px-4 py-3">
                <span class="inline-flex items-center gap-2 text-muted-foreground">
                  <span
                    class="inline-flex items-center"
                    :class="{ 'text-accent': item.my_reaction === 1 }"
                  >
                    <Icon name="like" />
                  </span>
                  <span
                    class="inline-flex items-center"
                    :class="{ 'text-danger': item.my_reaction === -1 }"
                  >
                    <Icon name="dislike" />
                  </span>
                </span>
              </td>
              <td class="px-4 py-3">
                <Button
                  variant="ghost"
                  size="icon"
                  class="h-8 w-8 text-muted hover:bg-destructive/10 hover:text-destructive"
                  :title="t('common.delete')"
                  @click="remove(item.id, $event)"
                >
                  <Icon name="delete" />
                </Button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </Card>

    <div
      v-if="total > PAGE_SIZE"
      class="flex flex-wrap items-center justify-between gap-3 text-sm text-muted-foreground"
    >
      <span>
        {{ t('history.pageInfo', { page, totalPages, total }) }}
      </span>
      <div class="flex gap-2">
        <Button
          variant="ghost"
          size="sm"
          :disabled="page <= 1 || loading"
          @click="goToPage(page - 1)"
        >
          <Icon name="prev" />
          {{ t('history.previous') }}
        </Button>
        <Button
          variant="ghost"
          size="sm"
          :disabled="page >= totalPages || loading"
          @click="goToPage(page + 1)"
        >
          {{ t('history.next') }}
          <Icon name="next" />
        </Button>
      </div>
    </div>

    <HistoryModal
      v-if="selected"
      :item="selected"
      @close="selected = null"
      @feedback-changed="onFeedbackChanged"
    />
  </div>
</template>
