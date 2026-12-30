<script setup lang="ts">
import { computed } from 'vue'
import { setLocale, useI18n, type Locale } from '../i18n'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from './ui/select'

const { locale, t } = useI18n()

const languages = [
  { value: 'en', label: 'English' },
  { value: 'fa', label: 'فارسی' },
] as const

const current = computed({
  get: () => locale.value,
  set: (value: string) => setLocale(value as Locale),
})
</script>

<template>
  <Select v-model="current">
    <SelectTrigger class="w-[8.5rem]" :aria-label="t('language.label')">
      <SelectValue />
    </SelectTrigger>
    <SelectContent>
      <SelectItem v-for="lang in languages" :key="lang.value" :value="lang.value">
        {{ lang.label }}
      </SelectItem>
    </SelectContent>
  </Select>
</template>
