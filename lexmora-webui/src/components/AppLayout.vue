<script setup lang="ts">
import { computed, ref } from 'vue'
import { RouterLink, RouterView, useRoute, useRouter } from 'vue-router'
import { clearAuth, getDisplayName, getUsername, isAdmin, isAuthenticated } from '../api/client'
import { useI18n } from '../i18n'
import { cn } from '../lib/utils'
import Icon from './Icon.vue'
import { Button } from './ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from './ui/dropdown-menu'
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from './ui/tooltip'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()

const SIDEBAR_STORAGE_KEY = 'lexmora_sidebar_collapsed'

function initialCollapsed(): boolean {
  try {
    const stored = localStorage.getItem(SIDEBAR_STORAGE_KEY)
    if (stored !== null) return stored === '1'
  } catch {
    // storage unavailable — fall through to viewport default
  }
  return typeof window !== 'undefined' && window.innerWidth < 768
}

const collapsed = ref(initialCollapsed())

function toggleSidebar() {
  collapsed.value = !collapsed.value
  try {
    localStorage.setItem(SIDEBAR_STORAGE_KEY, collapsed.value ? '1' : '0')
  } catch {
    // storage unavailable — preference applies for this session only
  }
}

const authenticated = isAuthenticated()
const username = getDisplayName() || getUsername() || 'admin'
const displayName = getDisplayName() || username

const links = computed(() => [
  { to: '/transform', label: t('nav.transform'), icon: 'transform' as const },
  { to: '/history', label: t('nav.history'), icon: 'history' as const },
  { to: '/quiz', label: t('nav.quiz'), icon: 'answer' as const },
  { to: '/stats', label: t('nav.stats'), icon: 'stats' as const },
  ...(isAdmin() ? [{ to: '/users', label: t('nav.users'), icon: 'users' as const }] : []),
])

const navLinkBase =
  'group relative flex items-center gap-3 rounded-xl px-3 py-2.5 text-sm font-medium transition-all duration-150 ease-smooth focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50'

function linkClass(to: string) {
  return route.path === to
    ? 'bg-accent/10 text-ink shadow-[inset_0_0_0_1px_rgb(var(--color-moss)/0.25)]'
    : 'text-muted hover:bg-secondary/60 hover:text-ink'
}

function go(to: string) {
  if (route.path !== to) void router.push(to)
}

function logout() {
  clearAuth()
  window.location.href = '/login'
}
</script>

<template>
  <TooltipProvider>
    <div class="flex min-h-screen bg-surface">
      <aside
        class="sticky top-0 z-30 flex h-screen shrink-0 flex-col gap-1 border-e border-surface-border bg-surface-raised/80 py-4 backdrop-blur-xl transition-[width,padding] duration-200 ease-smooth"
        :class="collapsed ? 'w-[4.5rem] px-3' : 'w-64 px-4'"
      >
        <div
          class="mb-3 border-b border-surface-border pb-3"
          :class="
            collapsed ? 'flex flex-col items-center gap-2' : 'flex items-center justify-between gap-2'
          "
        >
          <RouterLink
            to="/transform"
            class="flex min-w-0 items-center gap-2.5 rounded-xl transition-opacity hover:opacity-90"
            :aria-label="t('nav.homeAria')"
            title="Lexmora"
          >
            <img
              src="/logo-mark.png"
              alt=""
              class="hx-logo h-10 w-auto shrink-0 object-contain"
              width="40"
              height="40"
            />
            <span
              v-if="!collapsed"
              class="truncate text-lg font-semibold tracking-tight text-ink"
            >
              Lexmora
            </span>
          </RouterLink>

          <Button
            variant="ghost"
            size="icon"
            class="shrink-0 rounded-full"
            :class="collapsed ? 'size-8' : 'size-9'"
            :aria-expanded="!collapsed"
            :aria-label="collapsed ? t('nav.expandSidebar') : t('nav.collapseSidebar')"
            :title="collapsed ? t('nav.expandSidebar') : t('nav.collapseSidebar')"
            @click="toggleSidebar"
          >
            <Icon :name="collapsed ? 'panelLeft' : 'panelLeftClose'" />
          </Button>
        </div>

        <nav class="flex flex-col gap-1">
          <Tooltip v-for="link in links" :key="link.to" :disabled="!collapsed">
            <TooltipTrigger as-child>
              <RouterLink
                :to="link.to"
                :class="
                  cn(
                    navLinkBase,
                    collapsed ? 'justify-center px-0' : 'justify-start',
                    linkClass(link.to),
                  )
                "
                :aria-current="route.path === link.to ? 'page' : undefined"
              >
                <span
                  v-if="route.path === link.to && !collapsed"
                  class="absolute -start-4 top-1/2 h-6 w-1 -translate-y-1/2 rounded-e-full bg-accent"
                  aria-hidden="true"
                />
                <Icon
                  :name="link.icon"
                  class="transition-transform duration-150 group-hover:scale-110"
                />
                <span :class="{ 'sr-only': collapsed }">{{ link.label }}</span>
              </RouterLink>
            </TooltipTrigger>
            <TooltipContent side="right">{{ link.label }}</TooltipContent>
          </Tooltip>
        </nav>

        <div class="mt-auto border-t border-surface-border pt-3">
          <RouterLink
            v-if="!authenticated"
            to="/login"
            :class="
              cn(navLinkBase, collapsed ? 'justify-center px-0' : 'justify-start', linkClass('/login'))
            "
            :title="t('nav.signIn')"
          >
            <Icon name="login" />
            <span :class="{ 'sr-only': collapsed }">{{ t('nav.signIn') }}</span>
          </RouterLink>

          <div
            v-else
            class="flex items-center"
            :class="collapsed ? 'flex-col gap-2' : 'flex-row gap-3'"
            :title="displayName"
          >
            <DropdownMenu>
              <DropdownMenuTrigger as-child>
                <Button
                  variant="ghost"
                  size="icon"
                  class="h-10 w-10 shrink-0 rounded-full bg-accent/15 text-sm font-semibold text-accent ring-1 ring-inset ring-accent/25 hover:bg-accent/25"
                  :aria-label="displayName"
                  :title="displayName"
                >
                  {{ displayName.charAt(0).toUpperCase() }}
                </Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent side="top" align="start" class="min-w-[12rem]">
                <DropdownMenuLabel class="truncate normal-case tracking-normal text-muted-foreground">
                  {{ displayName }}
                </DropdownMenuLabel>
                <DropdownMenuSeparator />
                <DropdownMenuItem @select="go('/settings')">
                  <Icon name="settings" />
                  <span>{{ t('nav.settings') }}</span>
                </DropdownMenuItem>
                <DropdownMenuItem class="text-destructive" @select="logout">
                  <Icon name="logout" />
                  <span>{{ t('nav.logout') }}</span>
                </DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>

            <span v-if="!collapsed" class="min-w-0 flex-1 truncate text-sm font-medium text-ink">
              {{ displayName }}
            </span>

            <Button
              as-child
              variant="ghost"
              size="icon"
              class="shrink-0"
              :title="t('nav.settings')"
              :aria-label="t('nav.settings')"
            >
              <RouterLink to="/settings">
                <Icon name="settings" />
              </RouterLink>
            </Button>
          </div>
        </div>
      </aside>

      <div class="flex min-w-0 flex-1 flex-col">
        <main class="mx-auto w-full max-w-[110rem] px-4 py-6 sm:px-6 sm:py-8 lg:px-8">
          <div :key="route.path" class="hx-rise">
            <RouterView />
          </div>
        </main>
      </div>
    </div>
  </TooltipProvider>
</template>
