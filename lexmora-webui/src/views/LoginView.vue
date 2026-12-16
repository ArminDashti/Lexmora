<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api, setAuth, type AuthProviders } from '../api/client'
import Icon from '../components/Icon.vue'
import OAuthButtons from '../components/OAuthButtons.vue'
import { useI18n } from '../i18n'

const { t } = useI18n()
const router = useRouter()
const route = useRoute()
const username = ref('armin')
const password = ref('')
const error = ref('')
const loading = ref(false)
const providers = ref<AuthProviders | null>(null)

onMounted(async () => {
  if (route.query.error === 'oauth_failed') {
    error.value = t('login.oauthFailed')
  }
  try {
    providers.value = await api.getAuthProviders()
  } catch {
    providers.value = null
  }
})

async function submit() {
  error.value = ''
  loading.value = true
  try {
    const res = await api.login(username.value, password.value)
    setAuth(res.token, res.username, res)
    router.push('/transform')
  } catch (e) {
    error.value = e instanceof Error ? e.message : t('login.failed')
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="flex min-h-screen items-center justify-center bg-surface px-4">
    <div class="card w-full max-w-md">
      <img
        src="/logo.png"
        alt="Lexmora"
        class="hx-logo mb-5 mx-auto h-20 w-auto max-w-full object-contain"
        width="390"
        height="80"
      />
      <p class="mb-6 flex items-center justify-center gap-1.5 text-center text-sm text-muted">
        <Icon name="login" />
        {{ t('login.title') }}
      </p>

      <form class="space-y-4" @submit.prevent="submit">
        <div>
          <label class="mb-1 block text-sm text-muted">{{ t('login.username') }}</label>
          <div class="relative">
            <span class="pointer-events-none absolute inset-y-0 start-3 flex items-center text-muted">
              <Icon name="user" />
            </span>
            <input v-model="username" class="input-field ps-9" autocomplete="username" />
          </div>
        </div>
        <div>
          <label class="mb-1 block text-sm text-muted">{{ t('login.password') }}</label>
          <div class="relative">
            <span class="pointer-events-none absolute inset-y-0 start-3 flex items-center text-muted">
              <Icon name="lock" />
            </span>
            <input
              v-model="password"
              type="password"
              class="input-field ps-9"
              autocomplete="current-password"
            />
          </div>
        </div>
        <p v-if="error" class="flex items-center gap-1.5 text-sm text-danger" role="alert">
          <Icon name="alert" />
          {{ error }}
        </p>
        <button type="submit" class="btn-primary w-full" :disabled="loading">
          <Icon name="login" />
          {{ loading ? t('login.submitting') : t('login.submit') }}
        </button>
      </form>

      <div class="mt-6">
        <OAuthButtons :providers="providers" />
      </div>

      <p class="mt-6 text-center text-sm text-muted">
        {{ t('login.noAccount') }}
        <RouterLink to="/register" class="text-accent hover:underline">
          {{ t('login.createAccount') }}
        </RouterLink>
      </p>
    </div>
  </div>
</template>
