import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '../stores/auth.js'
import { t } from '@/utils/i18n'
import Login from '../views/Login.vue'
import Dashboard from '../views/Dashboard.vue'
import Containers from '../views/Containers.vue'
import Images from '../views/Images.vue'
import Projects from '../views/Projects.vue'
import Networks from '../views/Networks.vue'
import Volumes from '../views/Volumes.vue'
import Settings from '../views/Settings.vue'

const routes = [
  {
    path: '/login',
    name: 'Login',
    component: Login,
    meta: { requiresAuth: false }
  },
  {
    path: '/',
    redirect: '/dashboard'
  },
  {
    path: '/dashboard',
    name: 'Dashboard',
    component: Dashboard,
    meta: { requiresAuth: true, titleKey: 'nav.dashboard' }
  },
  {
    path: '/containers',
    name: 'Containers',
    component: Containers,
    meta: { requiresAuth: true, titleKey: 'nav.containers' }
  },
  {
    path: '/images',
    name: 'Images',
    component: Images,
    meta: { requiresAuth: true, titleKey: 'nav.images' }
  },
  {
    path: '/projects',
    name: 'Projects',
    component: Projects,
    meta: { requiresAuth: true, titleKey: 'nav.projects' }
  },
  {
    path: '/networks',
    name: 'Networks',
    component: Networks,
    meta: { requiresAuth: true, titleKey: 'nav.networks' }
  },
  {
    path: '/volumes',
    name: 'Volumes',
    component: Volumes,
    meta: { requiresAuth: true, titleKey: 'nav.volumes' }
  },
  {
    path: '/settings',
    name: 'Settings',
    component: Settings,
    meta: { requiresAuth: true, titleKey: 'nav.settings' }
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

// 路由守卫
router.beforeEach(async (to, from, next) => {
  const authStore = useAuthStore()
  
  // 如果目标路由需要鉴权
  if (to.meta.requiresAuth !== false) {
    if (!authStore.isAuthenticated) {
      // 未登录，跳转到登录页
      next('/login')
      return
    }
    
    // 验证 token 是否有效
    const isValid = await authStore.checkAuth()
    if (!isValid) {
      next('/login')
      return
    }
  }
  
  // 如果已登录用户访问登录页，跳转到首页
  if (to.path === '/login' && authStore.isAuthenticated) {
    next('/dashboard')
    return
  }
  
  next()
})

router.afterEach((to) => {
  const appName = t('nav.appName')
  const titleKey = to.meta && to.meta.titleKey
  const pageTitle = titleKey ? t(titleKey) : appName
  document.title = `${pageTitle} - ${appName}`
})

export default router