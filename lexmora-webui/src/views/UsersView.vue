<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { api, getUserId, type ManagedUser, type UserLoginRecord, type UserRole } from '../api/client'
import Icon from '../components/Icon.vue'
import ViewHeader from '../components/ViewHeader.vue'
import { Badge } from '../components/ui/badge'
import { Card } from '../components/ui/card'
import { useI18n } from '../i18n'

const { t, locale } = useI18n()
const currentUserId = getUserId()

const users = ref<ManagedUser[]>([])
const loading = ref(true)
const error = ref('')
const search = ref('')
const roleFilter = ref<'' | UserRole>('')
const statusFilter = ref<'' | 'active' | 'inactive'>('')

const historyUser = ref<ManagedUser | null>(null)
const historyRecords = ref<UserLoginRecord[]>([])
const historyLoading = ref(false)
const historyError = ref('')

const showForm = ref(false)
const editing = ref<ManagedUser | null>(null)
const saving = ref(false)
const formError = ref('')
const form = ref({
  email: '',
  first_name: '',
  last_name: '',
  password: '',
  role: 'user' as UserRole,
  is_active: true,
})

let searchTimer: ReturnType<typeof setTimeout> | null = null

async function load() {
  loading.value = true
  error.value = ''
  try {
    users.value = await api.listUsers({
      q: search.value.trim() || undefined,
      role: roleFilter.value || undefined,
      is_active: statusFilter.value ? statusFilter.value === 'active' : undefined,
    })
  } catch (e) {
    error.value = e instanceof Error ? e.message : t('users.loadFailed')
  } finally {
    loading.value = false
  }
}

watch(search, () => {
  if (searchTimer) clearTimeout(searchTimer)
  searchTimer = setTimeout(load, 300)
})
watch([roleFilter, statusFilter], load)

function resetForm() {
  form.value = { email: '', first_name: '', last_name: '', password: '', role: 'user', is_active: true }
  formError.value = ''
}

function openCreate() {
  editing.value = null
  resetForm()
  showForm.value = true
}

function openEdit(user: ManagedUser) {
  editing.value = user
  formError.value = ''
  form.value = {
    email: user.email,
    first_name: user.first_name,
    last_name: user.last_name,
    password: '',
    role: user.role,
    is_active: user.is_active,
  }
  showForm.value = true
}

function closeForm() {
  showForm.value = false
  editing.value = null
}

async function openLoginHistory(user: ManagedUser) {
  historyUser.value = user
  historyRecords.value = []
  historyError.value = ''
  historyLoading.value = true
  try {
    historyRecords.value = await api.listUserLoginHistory(user.id)
  } catch (e) {
    historyError.value = e instanceof Error ? e.message : t('users.actionFailed')
  } finally {
    historyLoading.value = false
  }
}

function closeLoginHistory() {
  historyUser.value = null
  historyRecords.value = []
}

function isSelf(user: ManagedUser) {
  return user.id === currentUserId
}

async function submitForm() {
  formError.value = ''
  const email = form.value.email.trim()
  if (!email.includes('@')) {
    formError.value = t('users.saveFailed') + ': ' + t('users.email') + ' @'
    return
  }
  if (!form.value.first_name.trim() || !form.value.last_name.trim()) {
    formError.value = t('users.saveFailed')
    return
  }
  const needsPassword = !editing.value || form.value.password !== ''
  if (needsPassword && form.value.password.length < 8) {
    formError.value = t('users.saveFailed') + ': ' + t('users.password') + ' (8+)'
    return
  }

  saving.value = true
  try {
    if (!editing.value) {
      await api.createUser({
        email,
        first_name: form.value.first_name.trim(),
        last_name: form.value.last_name.trim(),
        password: form.value.password,
        role: form.value.role,
        is_active: form.value.is_active,
      })
    } else {
      await api.updateUser(editing.value.id, {
        email,
        first_name: form.value.first_name.trim(),
        last_name: form.value.last_name.trim(),
        role: form.value.role,
        is_active: form.value.is_active,
      })
      if (form.value.password !== '') {
        await api.resetUserPassword(editing.value.id, form.value.password)
      }
    }
    closeForm()
    await load()
  } catch (e) {
    formError.value = e instanceof Error ? e.message : t('users.saveFailed')
  } finally {
    saving.value = false
  }
}

async function toggleActive(user: ManagedUser) {
  const activate = !user.is_active
  if (!confirm(activate ? t('users.confirmActivate') : t('users.confirmDeactivate'))) return
  error.value = ''
  try {
    await api.updateUser(user.id, { is_active: activate })
    await load()
  } catch (e) {
    error.value = e instanceof Error ? e.message : t('users.actionFailed')
  }
}

function fullName(user: ManagedUser): string {
  const name = `${user.first_name} ${user.last_name}`.trim()
  return name || user.email || user.username
}

function initials(user: ManagedUser): string {
  const first = user.first_name.trim().charAt(0)
  const last = user.last_name.trim().charAt(0)
  const letters = `${first}${last}`.trim()
  return (letters || user.email || user.username || '?').charAt(0).toUpperCase()
}

function formatDate(value?: string): string {
  if (!value) return t('users.never')
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return new Intl.DateTimeFormat(locale.value === 'fa' ? 'fa-IR' : 'en-US', {
    dateStyle: 'medium',
    timeStyle: 'short',
  }).format(date)
}

onMounted(load)
</script>

<template>
  <div class="space-y-6">
    <ViewHeader icon="users" :title="t('users.title')" :subtitle="t('users.subtitle')">
      <template #actions>
        <button class="btn-primary" @click="openCreate">
          <Icon name="plus" />
          {{ t('users.new') }}
        </button>
      </template>
    </ViewHeader>

    <Card class="p-3 sm:p-4">
      <div class="flex flex-col gap-3 md:flex-row">
        <div class="relative flex-1">
          <span class="pointer-events-none absolute inset-y-0 start-3 flex items-center text-muted">
            <Icon name="search" />
          </span>
          <input
            v-model="search"
            class="input-field ps-10"
            :placeholder="t('users.searchPlaceholder')"
            type="search"
          />
        </div>
        <select v-model="roleFilter" class="select-field md:w-48" :aria-label="t('users.colRole')">
          <option value="">{{ t('users.allRoles') }}</option>
          <option value="admin">{{ t('users.roleAdmin') }}</option>
          <option value="user">{{ t('users.roleUser') }}</option>
        </select>
        <select v-model="statusFilter" class="select-field md:w-48" :aria-label="t('users.colStatus')">
          <option value="">{{ t('users.allStatuses') }}</option>
          <option value="active">{{ t('users.active') }}</option>
          <option value="inactive">{{ t('users.inactive') }}</option>
        </select>
      </div>
    </Card>

    <p
      v-if="error"
      class="flex items-center gap-2 rounded-lg border border-destructive/40 bg-destructive/10 px-3 py-2 text-sm text-destructive"
      role="alert"
    >
      <Icon name="alert" />
      {{ error }}
    </p>

    <Card class="overflow-hidden p-0">
      <div class="overflow-x-auto">
        <table class="data-table min-w-[860px] text-start">
          <thead>
            <tr>
              <th>{{ t('users.colUser') }}</th>
              <th>{{ t('users.colRole') }}</th>
              <th>{{ t('users.colStatus') }}</th>
              <th>{{ t('users.colCreated') }}</th>
              <th>{{ t('users.colLastLogin') }}</th>
              <th class="text-end">{{ t('users.colActions') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-if="loading">
              <td colspan="6" class="px-4 py-12">
                <span class="inline-flex items-center gap-2 text-sm text-muted">
                  <Icon name="loader" class="animate-spin" />
                  {{ t('common.loading') }}
                </span>
              </td>
            </tr>
            <tr v-else-if="users.length === 0">
              <td colspan="6" class="px-4 py-0">
                <div class="empty-state">
                  <span class="empty-state-icon" aria-hidden="true">
                    <Icon name="users" class="h-6 w-6" />
                  </span>
                  <span class="empty-state-title">{{ t('users.empty') }}</span>
                </div>
              </td>
            </tr>
            <tr v-for="user in users" :key="user.id" class="hover:bg-secondary/40">
              <td class="px-4 py-3">
                <div class="flex items-center gap-3">
                  <span
                    class="flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-accent/15 text-sm font-semibold text-accent ring-1 ring-inset ring-accent/25"
                    aria-hidden="true"
                  >
                    {{ initials(user) }}
                  </span>
                  <span class="min-w-0">
                    <span class="flex items-center gap-2 font-medium text-ink">
                      {{ fullName(user) }}
                      <Badge v-if="isSelf(user)" variant="default">{{ t('users.you') }}</Badge>
                    </span>
                    <span class="block truncate text-xs text-muted">{{ user.email || user.username }}</span>
                  </span>
                </div>
              </td>
              <td class="px-4 py-3">
                <Badge :variant="user.role === 'admin' ? 'default' : 'secondary'">
                  <Icon :name="user.role === 'admin' ? 'shield' : 'user'" />
                  {{ user.role === 'admin' ? t('users.roleAdmin') : t('users.roleUser') }}
                </Badge>
              </td>
              <td class="px-4 py-3">
                <span
                  class="inline-flex items-center gap-1.5 text-sm"
                  :class="user.is_active ? 'text-ink/85' : 'text-danger'"
                >
                  <span
                    class="h-1.5 w-1.5 rounded-full"
                    :class="user.is_active ? 'bg-accent' : 'bg-danger'"
                    aria-hidden="true"
                  />
                  {{ user.is_active ? t('users.active') : t('users.inactive') }}
                </span>
              </td>
              <td class="whitespace-nowrap px-4 py-3 text-xs text-muted">{{ formatDate(user.created_at) }}</td>
              <td class="px-4 py-3 text-muted">
                <span class="block whitespace-nowrap text-xs">{{ formatDate(user.last_login_at) }}</span>
                <span v-if="user.last_login_ip" dir="ltr" class="block font-geek text-xs text-muted">{{ user.last_login_ip }}</span>
                <span
                  v-if="user.last_login_user_agent"
                  :title="user.last_login_user_agent"
                  class="block max-w-[220px] truncate text-xs text-muted"
                >
                  {{ user.last_login_user_agent }}
                </span>
              </td>
              <td class="px-4 py-3">
                <div class="flex flex-wrap items-center justify-end gap-1.5">
                  <button class="btn-ghost px-2.5 py-1.5 text-xs" @click="openEdit(user)">
                    <Icon name="edit" />
                    {{ t('users.editAction') }}
                  </button>
                  <button class="btn-ghost px-2.5 py-1.5 text-xs" @click="openLoginHistory(user)">
                    <Icon name="history" />
                    {{ t('users.loginHistory') }}
                  </button>
                  <button
                    class="btn-ghost px-2.5 py-1.5 text-xs"
                    :disabled="isSelf(user)"
                    :title="isSelf(user) ? t('users.you') : undefined"
                    @click="toggleActive(user)"
                  >
                    <Icon name="power" />
                    {{ user.is_active ? t('users.deactivate') : t('users.activate') }}
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </Card>

    <div
      v-if="showForm"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4 backdrop-blur-sm"
      @click.self="closeForm"
    >
      <div class="card hx-rise max-h-[90vh] w-full max-w-lg overflow-y-auto p-5 shadow-pop sm:p-6">
        <div class="mb-5 flex items-start justify-between gap-3">
          <h3 class="flex items-center gap-2 text-lg font-semibold tracking-tight text-ink">
            <Icon :name="editing ? 'edit' : 'plus'" class="text-accent" />
            {{ editing ? t('users.edit') : t('users.create') }}
          </h3>
          <button
            class="btn-ghost h-8 w-8 rounded-lg px-0 py-0"
            :aria-label="t('users.cancel')"
            @click="closeForm"
          >
            <Icon name="close" />
          </button>
        </div>

        <form class="space-y-4" @submit.prevent="submitForm">
          <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <div>
              <label class="field-label">{{ t('users.firstName') }} *</label>
              <input v-model="form.first_name" class="input-field" autocomplete="given-name" required />
            </div>
            <div>
              <label class="field-label">{{ t('users.lastName') }} *</label>
              <input v-model="form.last_name" class="input-field" autocomplete="family-name" required />
            </div>
          </div>

          <div>
            <label class="field-label">{{ t('users.email') }} *</label>
            <input
              v-model="form.email"
              class="input-field"
              type="email"
              autocomplete="email"
              placeholder="name@example.com"
              required
            />
          </div>

          <div>
            <label class="field-label">
              {{ editing ? t('users.newPassword') : t('users.password') }} *
            </label>
            <input
              v-model="form.password"
              class="input-field"
              type="password"
              autocomplete="new-password"
              minlength="8"
              :required="!editing"
            />
            <p v-if="editing" class="field-hint">{{ t('users.newPasswordHint') }}</p>
          </div>

          <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <div>
              <label class="field-label">{{ t('users.role') }}</label>
              <select
                v-model="form.role"
                class="select-field"
                :disabled="editing !== null && isSelf(editing)"
              >
                <option value="user">{{ t('users.roleUser') }}</option>
                <option value="admin">{{ t('users.roleAdmin') }}</option>
              </select>
            </div>
            <label
              class="flex items-center justify-between gap-3 self-end rounded-lg border border-surface-border bg-surface-raised/50 px-3 py-2.5 text-sm text-ink/85"
            >
              {{ t('users.isActive') }}
              <input
                v-model="form.is_active"
                type="checkbox"
                role="switch"
                class="toggle-switch"
                :disabled="editing !== null && isSelf(editing)"
              />
            </label>
          </div>

          <p
            v-if="formError"
            class="flex items-center gap-2 rounded-lg border border-destructive/40 bg-destructive/10 px-3 py-2 text-sm text-destructive"
            role="alert"
          >
            <Icon name="alert" />
            {{ formError }}
          </p>

          <div class="flex items-center justify-end gap-2 border-t border-surface-border pt-4">
            <button type="button" class="btn-ghost" :disabled="saving" @click="closeForm">
              <Icon name="close" />
              {{ t('users.cancel') }}
            </button>
            <button type="submit" class="btn-primary" :disabled="saving">
              <Icon name="save" />
              {{
                saving
                  ? editing
                    ? t('common.saving')
                    : t('users.creating')
                  : editing
                    ? t('users.saveChanges')
                    : t('users.createUser')
              }}
            </button>
          </div>
        </form>
      </div>
    </div>

    <div
      v-if="historyUser"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4 backdrop-blur-sm"
      @click.self="closeLoginHistory"
    >
      <div class="card hx-rise max-h-[90vh] w-full max-w-2xl overflow-y-auto p-5 shadow-pop sm:p-6">
        <div class="mb-5 flex items-start justify-between gap-4">
          <div class="min-w-0">
            <h3 class="flex items-center gap-2 text-lg font-semibold tracking-tight text-ink">
              <Icon name="history" class="text-accent" />
              {{ t('users.loginHistory') }}
            </h3>
            <p class="mt-1 truncate text-sm text-muted">
              {{ fullName(historyUser) }}
              <span v-if="historyUser.login_count != null">
                · {{ t('users.loginsCount', { count: historyUser.login_count }) }}
              </span>
            </p>
          </div>
          <button class="btn-ghost px-2.5 py-1.5 text-xs" @click="closeLoginHistory">
            <Icon name="close" />
            {{ t('users.cancel') }}
          </button>
        </div>

        <p v-if="historyLoading" class="flex items-center justify-center gap-2 py-10 text-sm text-muted">
          <Icon name="loader" class="animate-spin" />
          {{ t('common.loading') }}
        </p>
        <p
          v-else-if="historyError"
          class="flex items-center gap-2 text-sm text-danger"
          role="alert"
        >
          <Icon name="alert" />
          {{ historyError }}
        </p>
        <div v-else-if="historyRecords.length === 0" class="empty-state">
          <span class="empty-state-icon" aria-hidden="true">
            <Icon name="history" class="h-6 w-6" />
          </span>
          <span class="empty-state-title">{{ t('users.noLogins') }}</span>
        </div>
        <ul v-else class="divide-y divide-surface-border">
          <li v-for="record in historyRecords" :key="record.id" class="py-3">
            <div class="flex flex-wrap items-center gap-2">
              <span class="text-sm text-ink">{{ formatDate(record.created_at) }}</span>
              <span dir="ltr" class="font-geek text-xs text-ink/80">{{ record.ip_address || '—' }}</span>
              <Badge variant="secondary">{{ record.auth_provider }}</Badge>
              <Badge :variant="record.successful ? 'default' : 'destructive'">
                <Icon :name="record.successful ? 'check' : 'alert'" />
                {{ record.successful ? t('users.successful') : t('users.failed') }}
              </Badge>
            </div>
            <p v-if="record.user_agent" :title="record.user_agent" class="mt-1 truncate text-xs text-muted">
              {{ record.user_agent }}
            </p>
          </li>
        </ul>
      </div>
    </div>
  </div>
</template>
