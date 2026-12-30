<script setup lang="ts">
import { onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { setAuth } from '../api/client'
import Icon from '../components/Icon.vue'
import { Card, CardContent } from '../components/ui/card'
import { useI18n } from '../i18n'

const { t } = useI18n()
const router = useRouter()

onMounted(() => {
  // The API hands the session over in the URL fragment; store it and continue.
  const params = new URLSearchParams(window.location.hash.replace(/^#/, ''))
  const token = params.get('token')
  if (!token) {
    router.replace('/login?error=oauth_failed')
    return
  }
  setAuth(token, params.get('username') || '', {
    user_id: params.get('user_id') || undefined,
    email: params.get('email') || undefined,
    first_name: params.get('first_name') || undefined,
    last_name: params.get('last_name') || undefined,
    role: params.get('role') || undefined,
  })
  router.replace('/transform')
})
</script>

<template>
  <div class="flex min-h-screen items-center justify-center bg-background px-4">
    <Card class="w-full max-w-sm">
      <CardContent class="flex items-center justify-center gap-2.5 p-6 text-sm text-muted-foreground">
        <Icon name="loader" class="h-5 w-5 animate-spin text-accent" />
        {{ t('authCallback.signingIn') }}
      </CardContent>
    </Card>
  </div>
</template>
