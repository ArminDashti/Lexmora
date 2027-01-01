<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api, setAuth, type AuthProviders } from '../api/client'
import Icon from '../components/Icon.vue'
import OAuthButtons from '../components/OAuthButtons.vue'
import { Card, CardContent, CardFooter, CardHeader, CardTitle } from '../components/ui/card'
import { Button } from '../components/ui/button'
import { Input } from '../components/ui/input'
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
  <div class="relative flex min-h-screen items-center justify-center overflow-hidden px-4 py-10">
    <div
      class="pointer-events-none absolute inset-0 -z-10 bg-[radial-gradient(60rem_32rem_at_50%_-20%,var(--wash-1),transparent_60%)]"
      aria-hidden="true"
    />
    <Card class="hx-rise w-full max-w-md p-0 shadow-pop">
      <CardHeader class="items-center gap-3 px-6 pb-2 pt-8 text-center">
        <img
          src="/logo.png"
          alt="Lexmora"
          class="hx-logo mx-auto h-16 w-auto max-w-full object-contain"
          width="390"
          height="80"
        />
        <CardTitle class="flex items-center justify-center gap-1.5 text-sm font-medium text-muted">
          <Icon name="login" class="h-4 w-4" />
          {{ t('login.title') }}
        </CardTitle>
      </CardHeader>

      <CardContent class="px-6 pb-6 sm:px-8">
        <form class="space-y-4" @submit.prevent="submit">
          <div class="grid gap-2">
            <label for="login-username" class="field-label mb-0">{{ t('login.username') }}</label>
            <div class="relative">
              <span class="pointer-events-none absolute inset-y-0 start-3 flex items-center text-muted-foreground">
                <Icon name="user" />
              </span>
              <Input
                id="login-username"
                :value="username"
                @input="username = ($event.target as HTMLInputElement).value"
                class="ps-10"
                autocomplete="username"
              />
            </div>
          </div>
          <div class="grid gap-2">
            <label for="login-password" class="field-label mb-0">{{ t('login.password') }}</label>
            <div class="relative">
              <span class="pointer-events-none absolute inset-y-0 start-3 flex items-center text-muted-foreground">
                <Icon name="lock" />
              </span>
              <Input
                id="login-password"
                :value="password"
                @input="password = ($event.target as HTMLInputElement).value"
                type="password"
                class="ps-10"
                autocomplete="current-password"
              />
            </div>
          </div>
          <p
            v-if="error"
            class="flex items-center gap-2 rounded-lg border border-destructive/40 bg-destructive/10 px-3 py-2 text-sm text-destructive"
            role="alert"
          >
            <Icon name="alert" />
            {{ error }}
          </p>
          <Button type="submit" size="lg" class="w-full" :disabled="loading">
            <Icon :name="loading ? 'loader' : 'login'" :class="loading ? 'animate-spin' : ''" />
            {{ loading ? t('login.submitting') : t('login.submit') }}
          </Button>
        </form>
      </CardContent>

      <CardFooter class="flex-col items-stretch gap-4 border-t border-surface-border px-6 pb-8 pt-6 sm:px-8">
        <OAuthButtons :providers="providers" />
        <p class="text-center text-sm text-muted">
          {{ t('login.noAccount') }}
          <RouterLink to="/register" class="font-medium text-accent hover:underline">
            {{ t('login.createAccount') }}
          </RouterLink>
        </p>
      </CardFooter>
    </Card>
  </div>
</template>
