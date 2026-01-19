import { createRouter, createWebHistory } from 'vue-router'

import { t } from '@/utils/i18n'

import Dashboard from '@/views/Dashboard.vue'
import Containers from '@/views/Containers.vue'
import Images from '@/views/Images.vue'
import Projects from '@/views/Projects.vue'
import Networks from '@/views/Networks.vue'
import Volumes from '@/views/Volumes.vue'
import Settings from '@/views/Settings.vue'
const routes = [
  {
    path: '/',
    redirect: '/dashboard'
  },
  {
    path: '/dashboard',
    name: 'Dashboard',
    component: Dashboard,
    meta: { titleKey: 'nav.dashboard' }
  },
  {
    path: '/containers',
    name: 'Containers',
    component: Containers,
    meta: { titleKey: 'nav.containers' }
  },
  {
    path: '/images',
    name: 'Images',
    component: Images,
    meta: { titleKey: 'nav.images' }
  },
  {
    path: '/projects',
    name: 'Projects',
    component: Projects,
    meta: { titleKey: 'nav.projects' }
  },
  {
    path: '/projects/:name',
    name: 'ProjectDetail',
    component: () => import('@/views/ProjectDetail.vue'),
    meta: { titleKey: 'project.detail', hideInMenu: true }
  },
  {
    path: '/networks',
    name: 'Networks',
    component: Networks,
    meta: { titleKey: 'nav.networks' }
  },
  {
    path: '/volumes',
    name: 'Volumes',
    component: Volumes,
    meta: { titleKey: 'nav.volumes' }
  },
  {
    path: '/settings',
    name: 'Settings',
    component: Settings,
    meta: { titleKey: 'nav.settings' }
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

// 路由守卫
router.beforeEach(async (to, from, next) => {
  next()
})

router.afterEach((to) => {
  const appName = t('nav.appName')
  const titleKey = to.meta && to.meta.titleKey
  const pageTitle = titleKey ? t(titleKey) : appName
  document.title = `${pageTitle} - ${appName}`
})

export default router