<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { api, setAuth, type AuthProviders } from '../api/client'
import Icon from '../components/Icon.vue'
import OAuthButtons from '../components/OAuthButtons.vue'
import { useI18n } from '../i18n'

const { t } = useI18n()
const router = useRouter()
const firstName = ref('')
const lastName = ref('')
const email = ref('')
const password = ref('')
const confirmPassword = ref('')
const error = ref('')
const loading = ref(false)
const providers = ref<AuthProviders | null>(null)

onMounted(async () => {
  try {
    providers.value = await api.getAuthProviders()
  } catch {
    providers.value = null
  }
})

async function submit() {
  error.value = ''
  if (password.value !== confirmPassword.value) {
    error.value = t('register.passwordMismatch')
    return
  }
  loading.value = true
  try {
    const res = await api.register({
      email: email.value.trim(),
      first_name: firstName.value.trim(),
      last_name: lastName.value.trim(),
      password: password.value,
    })
    setAuth(res.token, res.username, res)
    router.push('/transform')
  } catch (e) {
    error.value = e instanceof Error ? e.message : t('register.failed')
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="flex min-h-screen items-center justify-center bg-surface px-4 py-10">
    <div class="card w-full max-w-md">
      <div class="mb-4">
        <RouterLink to="/login" class="inline-flex items-center gap-1.5 text-sm text-muted hover:text-ink">
          <Icon name="prev" />
          {{ t('login.submit') }}
        </RouterLink>
      </div>
      <p class="mb-6 flex items-center justify-center gap-1.5 text-center text-sm text-muted">
        <Icon name="userPlus" />
        {{ t('register.title') }}
      </p>

      <form class="space-y-4" @submit.prevent="submit">
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="mb-1 block text-sm text-muted">{{ t('register.firstName') }}</label>
            <div class="relative">
              <span class="pointer-events-none absolute inset-y-0 start-3 flex items-center text-muted">
                <Icon name="user" />
              </span>
              <input v-model="firstName" class="input-field ps-9" autocomplete="given-name" required />
            </div>
          </div>
          <div>
            <label class="mb-1 block text-sm text-muted">{{ t('register.lastName') }}</label>
            <div class="relative">
              <span class="pointer-events-none absolute inset-y-0 start-3 flex items-center text-muted">
                <Icon name="user" />
              </span>
              <input v-model="lastName" class="input-field ps-9" autocomplete="family-name" required />
            </div>
          </div>
        </div>
        <div>
          <label class="mb-1 block text-sm text-muted">{{ t('register.email') }}</label>
          <div class="relative">
            <span class="pointer-events-none absolute inset-y-0 start-3 flex items-center text-muted">
              <Icon name="mail" />
            </span>
            <input
              v-model="email"
              type="email"
              class="input-field ps-9"
              autocomplete="email"
              required
            />
          </div>
        </div>
        <div>
          <label class="mb-1 block text-sm text-muted">{{ t('register.password') }}</label>
          <div class="relative">
            <span class="pointer-events-none absolute inset-y-0 start-3 flex items-center text-muted">
              <Icon name="lock" />
            </span>
            <input
              v-model="password"
              type="password"
              class="input-field ps-9"
              autocomplete="new-password"
              minlength="8"
              required
            />
          </div>
        </div>
        <div>
          <label class="mb-1 block text-sm text-muted">{{ t('register.confirmPassword') }}</label>
          <div class="relative">
            <span class="pointer-events-none absolute inset-y-0 start-3 flex items-center text-muted">
              <Icon name="lock" />
            </span>
            <input
              v-model="confirmPassword"
              type="password"
              class="input-field ps-9"
              autocomplete="new-password"
              required
            />
          </div>
        </div>
        <p v-if="error" class="flex items-center gap-1.5 text-sm text-danger" role="alert">
          <Icon name="alert" />
          {{ error }}
        </p>
        <button type="submit" class="btn-primary w-full" :disabled="loading">
          <Icon name="userPlus" />
          {{ loading ? t('register.submitting') : t('register.submit') }}
        </button>
      </form>

      <div class="mt-6">
        <OAuthButtons :providers="providers" />
      </div>

      <p class="mt-6 text-center text-sm text-muted">
        {{ t('register.hasAccount') }}
        <RouterLink to="/login" class="text-accent hover:underline">
          {{ t('login.submit') }}
        </RouterLink>
      </p>
    </div>
  </div>
</template>
