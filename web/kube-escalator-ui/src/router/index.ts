import { createRouter, createWebHistory } from 'vue-router'
import MainLayout from '@/components/layout/MainLayout.vue'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/',
      component: MainLayout,
      redirect: '/dashboard',
      children: [
        {
          path: 'dashboard',
          name: 'Dashboard',
          component: () => import('@/views/dashboard/DashboardView.vue'),
        },
        {
          path: 'alerts',
          name: 'Alerts',
          component: () => import('@/views/alerts/AlertsView.vue'),
        },
        {
          path: 'config/routes',
          name: 'ConfigRoutes',
          component: () => import('@/views/config/RoutesView.vue'),
        },
        {
          path: 'config/receivers',
          name: 'ConfigReceivers',
          component: () => import('@/views/config/ReceiversView.vue'),
        },
        {
          path: 'config/templates',
          name: 'ConfigTemplates',
          component: () => import('@/views/config/TemplatesView.vue'),
        },
        {
          path: 'silences',
          name: 'Silences',
          component: () => import('@/views/config/SilencesView.vue'),
        },
        {
          path: 'inhibit-rules',
          name: 'InhibitRules',
          component: () => import('@/views/config/InhibitRulesView.vue'),
        },
        {
          path: 'statistics',
          name: 'Statistics',
          component: () => import('@/views/statistics/StatisticsView.vue'),
        },
      ],
    },
  ],
})

export default router
