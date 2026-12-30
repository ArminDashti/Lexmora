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
  <div class="flex min-h-screen items-center justify-center bg-background px-4 py-10">
    <Card class="w-full max-w-md">
      <CardHeader class="items-center gap-3 text-center">
        <img
          src="/logo.png"
          alt="Lexmora"
          class="hx-logo mx-auto h-20 w-auto max-w-full object-contain"
          width="390"
          height="80"
        />
        <CardTitle class="flex items-center justify-center gap-1.5 text-base font-normal text-muted-foreground">
          <Icon name="login" />
          {{ t('login.title') }}
        </CardTitle>
      </CardHeader>

      <CardContent>
        <form class="space-y-4" @submit.prevent="submit">
          <div class="grid gap-2">
            <label for="login-username" class="text-sm font-medium leading-none text-foreground">
              {{ t('login.username') }}
            </label>
            <div class="relative">
              <span class="pointer-events-none absolute inset-y-0 start-3 flex items-center text-muted-foreground">
                <Icon name="user" />
              </span>
              <Input id="login-username" :value="username" @input="username = ($event.target as HTMLInputElement).value" class="ps-9" autocomplete="username" />
            </div>
          </div>
          <div class="grid gap-2">
            <label for="login-password" class="text-sm font-medium leading-none text-foreground">
              {{ t('login.password') }}
            </label>
            <div class="relative">
              <span class="pointer-events-none absolute inset-y-0 start-3 flex items-center text-muted-foreground">
                <Icon name="lock" />
              </span>
              <Input
                id="login-password"
                :value="password" @input="password = ($event.target as HTMLInputElement).value"
                type="password"
                class="ps-9"
                autocomplete="current-password"
              />
            </div>
          </div>
          <p
            v-if="error"
            class="flex items-center gap-1.5 rounded-md border border-destructive/40 bg-destructive/10 px-3 py-2 text-sm text-destructive"
            role="alert"
          >
            <Icon name="alert" />
            {{ error }}
          </p>
          <Button type="submit" class="w-full" :disabled="loading">
            <Icon name="login" />
            {{ loading ? t('login.submitting') : t('login.submit') }}
          </Button>
        </form>
      </CardContent>

      <CardFooter class="flex-col items-stretch gap-4">
        <OAuthButtons :providers="providers" />
        <p class="text-center text-sm text-muted-foreground">
          {{ t('login.noAccount') }}
          <RouterLink to="/register" class="font-medium text-accent hover:underline">
            {{ t('login.createAccount') }}
          </RouterLink>
        </p>
      </CardFooter>
    </Card>
  </div>
</template>
