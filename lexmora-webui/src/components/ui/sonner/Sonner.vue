<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { Toaster } from 'vue-sonner'
import 'vue-sonner/style.css'

const theme = ref<'light' | 'dark'>(currentTheme())

function currentTheme(): 'light' | 'dark' {
  if (typeof document === 'undefined') return 'dark'
  return document.documentElement.getAttribute('data-theme') === 'light' ? 'light' : 'dark'
}

let observer: MutationObserver | null = null

onMounted(() => {
  theme.value = currentTheme()
  observer = new MutationObserver(() => {
    theme.value = currentTheme()
  })
  observer.observe(document.documentElement, { attributes: true, attributeFilter: ['data-theme'] })
})

onBeforeUnmount(() => {
  observer?.disconnect()
  observer = null
})
</script>

<template>
  <Toaster
    :theme="theme"
    rich-colors
    :toast-options="{
      style: {
        background: 'rgb(var(--popover))',
        color: 'rgb(var(--popover-foreground))',
        border: '1px solid rgb(var(--border))',
        borderRadius: 'calc(var(--radius) + 2px)',
        boxShadow: 'var(--shadow-pop)',
      },
    }"
  />
</template>
