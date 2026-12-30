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

function linkClass(to: string) {
  return route.path === to
    ? 'bg-surface text-ink'
    : 'text-muted hover:bg-surface hover:text-ink'
}

const navLinkBase =
  'flex items-center gap-3 rounded-md px-3 py-2.5 text-sm transition-colors'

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
        class="sticky top-0 flex h-screen shrink-0 flex-col self-start border-e border-surface-border bg-surface-raised py-4 transition-[width,padding] duration-200"
        :class="collapsed ? 'w-16 px-2' : 'w-60 px-4'"
      >
        <!-- Helix SidebarHeader: logo left, round panel-toggle right; toggle below logo when collapsed. -->
        <div
          class="mb-2 border-b border-surface-border pb-2"
          :class="collapsed ? 'flex flex-col items-center gap-1.5 px-0.5' : 'flex items-center justify-between gap-2'"
        >
          <RouterLink
            to="/transform"
            class="flex min-w-0 items-center gap-2.5"
            :aria-label="t('nav.homeAria')"
            title="Lexmora"
          >
            <img
              src="/logo-mark.png"
              alt=""
              class="hx-logo h-11 w-auto shrink-0 object-contain"
              width="44"
              height="44"
            />
            <span
              v-if="!collapsed"
              class="truncate text-lg font-semibold tracking-tight text-ink"
            >
              Lexmora
            </span>
          </RouterLink>

          <Button
            variant="secondary"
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
                    collapsed ? 'justify-center' : 'justify-start',
                    linkClass(link.to),
                  )
                "
              >
                <Icon :name="link.icon" />
                <span :class="{ 'sr-only': collapsed }">{{ link.label }}</span>
              </RouterLink>
            </TooltipTrigger>
            <TooltipContent side="right">{{ link.label }}</TooltipContent>
          </Tooltip>
        </nav>

        <div class="mt-auto border-t border-surface-border pt-4">
          <RouterLink
            v-if="!authenticated"
            to="/login"
            :class="
              cn(navLinkBase, collapsed ? 'justify-center' : 'justify-start', linkClass('/login'))
            "
            :title="t('nav.signIn')"
          >
            <Icon name="login" />
            <span :class="{ 'sr-only': collapsed }">{{ t('nav.signIn') }}</span>
          </RouterLink>

          <div
            v-else
            class="flex items-center px-1"
            :class="collapsed ? 'flex-col gap-2' : 'flex-row gap-3'"
            :title="displayName"
          >
            <DropdownMenu>
              <DropdownMenuTrigger as-child>
                <Button
                  variant="secondary"
                  size="icon"
                  class="h-10 w-10 shrink-0 rounded-full bg-accent/20 text-sm font-semibold text-accent hover:bg-accent/30"
                  :aria-label="displayName"
                  :title="displayName"
                >
                  {{ displayName.charAt(0).toUpperCase() }}
                </Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent side="top" align="start" class="min-w-[12rem]">
                <DropdownMenuLabel class="truncate">{{ displayName }}</DropdownMenuLabel>
                <DropdownMenuSeparator />
                <DropdownMenuItem @select="go('/settings')">
                  <Icon name="settings" />
                  <span>{{ t('nav.settings') }}</span>
                </DropdownMenuItem>
                <DropdownMenuItem @select="logout">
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
        <main class="hx-rise w-full flex-1 px-4 py-8" :key="route.path">
          <RouterView />
        </main>
      </div>
    </div>
  </TooltipProvider>
</template>
