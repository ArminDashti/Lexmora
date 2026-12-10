import { createRouter, createWebHistory } from 'vue-router'
import { isAdmin, isAuthenticated } from '../api/client'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/login',
      name: 'login',
      component: () => import('../views/LoginView.vue'),
      meta: { public: true },
    },
    {
      path: '/register',
      name: 'register',
      component: () => import('../views/RegisterView.vue'),
      meta: { public: true },
    },
    {
      path: '/auth/callback',
      name: 'auth-callback',
      component: () => import('../views/AuthCallbackView.vue'),
      meta: { public: true },
    },
    {
      path: '/',
      component: () => import('../components/AppLayout.vue'),
      children: [
        { path: '', redirect: '/transform' },
        {
          path: 'transform',
          name: 'transform',
          component: () => import('../views/TransformView.vue'),
        },
        {
          path: 'history',
          name: 'history',
          component: () => import('../views/HistoryView.vue'),
        },
        {
          path: 'quiz',
          name: 'quiz',
          component: () => import('../views/QuizView.vue'),
        },
        {
          path: 'instructions',
          name: 'instructions',
          component: () => import('../views/InstructionsView.vue'),
          meta: { requiresAdmin: true },
        },
        {
          path: 'stats',
          name: 'stats',
          component: () => import('../views/StatsView.vue'),
        },
        {
          path: 'settings',
          name: 'settings',
          component: () => import('../views/SettingsView.vue'),
        },
        {
          path: 'users',
          name: 'users',
          component: () => import('../views/UsersView.vue'),
          meta: { requiresAdmin: true },
        },
      ],
    },
  ],
})

router.beforeEach((to) => {
  if (!to.meta.public && !isAuthenticated()) {
    return { name: 'login' }
  }
  if (to.meta.requiresAdmin && !isAdmin()) {
    return { name: 'transform' }
  }
  if ((to.name === 'login' || to.name === 'register') && isAuthenticated()) {
    return { name: 'transform' }
  }
})

export default router
