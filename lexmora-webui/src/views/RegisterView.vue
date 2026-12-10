<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { api, setAuth, type AuthProviders } from '../api/client'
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
        <RouterLink to="/login" class="text-sm text-neutral-400 hover:text-white">
          ← {{ t('login.submit') }}
        </RouterLink>
      </div>
      <p class="mb-6 text-center text-sm text-neutral-400">{{ t('register.title') }}</p>

      <form class="space-y-4" @submit.prevent="submit">
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="mb-1 block text-sm text-neutral-400">{{ t('register.firstName') }}</label>
            <input v-model="firstName" class="input-field" autocomplete="given-name" required />
          </div>
          <div>
            <label class="mb-1 block text-sm text-neutral-400">{{ t('register.lastName') }}</label>
            <input v-model="lastName" class="input-field" autocomplete="family-name" required />
          </div>
        </div>
        <div>
          <label class="mb-1 block text-sm text-neutral-400">{{ t('register.email') }}</label>
          <input
            v-model="email"
            type="email"
            class="input-field"
            autocomplete="email"
            required
          />
        </div>
        <div>
          <label class="mb-1 block text-sm text-neutral-400">{{ t('register.password') }}</label>
          <input
            v-model="password"
            type="password"
            class="input-field"
            autocomplete="new-password"
            minlength="8"
            required
          />
        </div>
        <div>
          <label class="mb-1 block text-sm text-neutral-400">{{ t('register.confirmPassword') }}</label>
          <input
            v-model="confirmPassword"
            type="password"
            class="input-field"
            autocomplete="new-password"
            required
          />
        </div>
        <p v-if="error" class="text-sm text-red-400" role="alert">{{ error }}</p>
        <button type="submit" class="btn-primary w-full" :disabled="loading">
          {{ loading ? t('register.submitting') : t('register.submit') }}
        </button>
      </form>

      <div class="mt-6">
        <OAuthButtons :providers="providers" />
      </div>

      <p class="mt-6 text-center text-sm text-neutral-400">
        {{ t('register.hasAccount') }}
        <RouterLink to="/login" class="text-accent hover:underline">
          {{ t('login.submit') }}
        </RouterLink>
      </p>
    </div>
  </div>
</template>
