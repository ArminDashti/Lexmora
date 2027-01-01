<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { api, setAuth, type AuthProviders } from '../api/client'
import Icon from '../components/Icon.vue'
import OAuthButtons from '../components/OAuthButtons.vue'
import { Card, CardContent, CardFooter, CardHeader, CardTitle } from '../components/ui/card'
import { Button } from '../components/ui/button'
import { Input } from '../components/ui/input'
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
  <div class="relative flex min-h-screen items-center justify-center overflow-hidden px-4 py-10">
    <div
      class="pointer-events-none absolute inset-0 -z-10 bg-[radial-gradient(60rem_32rem_at_50%_-20%,var(--wash-1),transparent_60%)]"
      aria-hidden="true"
    />
    <Card class="hx-rise w-full max-w-md p-0 shadow-pop">
      <CardHeader class="gap-3 px-6 pb-2 pt-6 sm:px-8">
        <RouterLink
          to="/login"
          class="-ms-2 inline-flex w-fit items-center gap-1.5 rounded-lg px-2 py-1 text-sm text-muted transition-colors hover:bg-secondary/60 hover:text-ink"
        >
          <Icon name="prev" />
          {{ t('login.submit') }}
        </RouterLink>
        <CardTitle class="flex items-center gap-2 text-base font-semibold text-ink">
          <Icon name="userPlus" class="text-accent" />
          {{ t('register.title') }}
        </CardTitle>
      </CardHeader>

      <CardContent class="px-6 pb-6 sm:px-8">
        <form class="space-y-4" @submit.prevent="submit">
          <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <div class="grid gap-2">
              <label for="register-first-name" class="field-label mb-0">
                {{ t('register.firstName') }}
              </label>
              <div class="relative">
                <span class="pointer-events-none absolute inset-y-0 start-3 flex items-center text-muted-foreground">
                  <Icon name="user" />
                </span>
                <Input
                  id="register-first-name"
                  :value="firstName"
                  @input="firstName = ($event.target as HTMLInputElement).value"
                  class="ps-10"
                  autocomplete="given-name"
                  required
                />
              </div>
            </div>
            <div class="grid gap-2">
              <label for="register-last-name" class="field-label mb-0">
                {{ t('register.lastName') }}
              </label>
              <div class="relative">
                <span class="pointer-events-none absolute inset-y-0 start-3 flex items-center text-muted-foreground">
                  <Icon name="user" />
                </span>
                <Input
                  id="register-last-name"
                  :value="lastName"
                  @input="lastName = ($event.target as HTMLInputElement).value"
                  class="ps-10"
                  autocomplete="family-name"
                  required
                />
              </div>
            </div>
          </div>
          <div class="grid gap-2">
            <label for="register-email" class="field-label mb-0">{{ t('register.email') }}</label>
            <div class="relative">
              <span class="pointer-events-none absolute inset-y-0 start-3 flex items-center text-muted-foreground">
                <Icon name="mail" />
              </span>
              <Input
                id="register-email"
                :value="email"
                @input="email = ($event.target as HTMLInputElement).value"
                type="email"
                class="ps-10"
                autocomplete="email"
                required
              />
            </div>
          </div>
          <div class="grid gap-2">
            <label for="register-password" class="field-label mb-0">
              {{ t('register.password') }}
            </label>
            <div class="relative">
              <span class="pointer-events-none absolute inset-y-0 start-3 flex items-center text-muted-foreground">
                <Icon name="lock" />
              </span>
              <Input
                id="register-password"
                :value="password"
                @input="password = ($event.target as HTMLInputElement).value"
                type="password"
                class="ps-10"
                autocomplete="new-password"
                minlength="8"
                required
              />
            </div>
          </div>
          <div class="grid gap-2">
            <label for="register-confirm-password" class="field-label mb-0">
              {{ t('register.confirmPassword') }}
            </label>
            <div class="relative">
              <span class="pointer-events-none absolute inset-y-0 start-3 flex items-center text-muted-foreground">
                <Icon name="lock" />
              </span>
              <Input
                id="register-confirm-password"
                :value="confirmPassword"
                @input="confirmPassword = ($event.target as HTMLInputElement).value"
                type="password"
                class="ps-10"
                autocomplete="new-password"
                required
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
            <Icon :name="loading ? 'loader' : 'userPlus'" :class="loading ? 'animate-spin' : ''" />
            {{ loading ? t('register.submitting') : t('register.submit') }}
          </Button>
        </form>
      </CardContent>

      <CardFooter class="flex-col items-stretch gap-4 border-t border-surface-border px-6 pb-8 pt-6 sm:px-8">
        <OAuthButtons :providers="providers" />
        <p class="text-center text-sm text-muted">
          {{ t('register.hasAccount') }}
          <RouterLink to="/login" class="font-medium text-accent hover:underline">
            {{ t('login.submit') }}
          </RouterLink>
        </p>
      </CardFooter>
    </Card>
  </div>
</template>
