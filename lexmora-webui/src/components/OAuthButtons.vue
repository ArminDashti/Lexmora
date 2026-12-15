<script setup lang="ts">
import { oauthStartUrl, type AuthProviders } from '../api/client'
import { useI18n } from '../i18n'

defineProps<{ providers: AuthProviders | null }>()
const { t } = useI18n()
</script>

<template>
  <div v-if="providers && (providers.google || providers.microsoft)" class="space-y-3">
    <div class="flex items-center gap-3 text-xs text-muted">
      <span class="h-px flex-1 bg-surface-border" />
      {{ t('login.orContinue') }}
      <span class="h-px flex-1 bg-surface-border" />
    </div>
    <a
      v-if="providers.google"
      :href="oauthStartUrl('google')"
      class="btn-ghost w-full bg-[#ffffff] text-neutral-800 hover:border-neutral-400 hover:text-neutral-900"
    >
      <svg class="h-5 w-5" viewBox="0 0 24 24" aria-hidden="true">
        <path fill="#4285F4" d="M23.5 12.3c0-.9-.1-1.5-.3-2.2H12v4.3h6.5c-.1 1.1-.8 2.7-2.4 3.8l3.7 2.9c2.3-2.1 3.7-5.1 3.7-8.8z"/>
        <path fill="#34A853" d="M12 24c3.2 0 5.9-1.1 7.9-2.9l-3.7-2.9c-1 .7-2.4 1.2-4.2 1.2-3.2 0-5.9-2.1-6.8-5l-3.9 3C3.3 21.3 7.3 24 12 24z"/>
        <path fill="#FBBC05" d="M5.2 14.4c-.2-.7-.4-1.5-.4-2.4s.1-1.7.4-2.4l-3.9-3C.5 8.2 0 10 0 12s.5 3.8 1.3 5.4l3.9-3z"/>
        <path fill="#EA4335" d="M12 4.7c1.8 0 3 .8 3.7 1.4l3.3-3.2C17.9 1.1 15.2 0 12 0 7.3 0 3.3 2.7 1.3 6.6l3.9 3c.9-2.8 3.6-4.9 6.8-4.9z"/>
      </svg>
      {{ t('login.google') }}
    </a>
    <a
      v-if="providers.microsoft"
      :href="oauthStartUrl('microsoft')"
      class="btn-ghost w-full bg-[#ffffff] text-neutral-800 hover:border-neutral-400 hover:text-neutral-900"
    >
      <svg class="h-5 w-5" viewBox="0 0 24 24" aria-hidden="true">
        <rect x="2" y="2" width="9" height="9" fill="#f25022"/>
        <rect x="13" y="2" width="9" height="9" fill="#7fba00"/>
        <rect x="2" y="13" width="9" height="9" fill="#00a4ef"/>
        <rect x="13" y="13" width="9" height="9" fill="#ffb900"/>
      </svg>
      {{ t('login.microsoft') }}
    </a>
  </div>
</template>
