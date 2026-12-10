<script setup lang="ts">
import { setLocale, useI18n, type Locale } from '../i18n'

const { locale, t } = useI18n()

function onChange(event: Event) {
  setLocale((event.target as HTMLSelectElement).value as Locale)
}
</script>

<template>
  <select
    :value="locale"
    class="select-field select-compact w-[8.5rem]"
    :aria-label="t('language.label')"
    @change="onChange"
  >
    <option value="en">English</option>
    <option value="fa">فارسی</option>
  </select>
</template>
