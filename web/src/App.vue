<template>
  <div id="app">
    <!-- 登录页面 -->
    <router-view v-if="$route.path === '/login'" />

    <!-- 主应用布局 -->
    <el-container v-else class="layout-container">
      <!-- 侧边栏 -->
      <el-aside width="200px" class="sidebar">
        <div class="logo">
          <h2>🐋 WhaleDeck</h2>
        </div>
        <el-menu :default-active="$route.path" router class="sidebar-menu">
          <el-menu-item index="/dashboard">
            <el-icon>
              <Monitor />
            </el-icon>
            <span>{{ $t('nav.dashboard') }}</span>
          </el-menu-item>
          <el-menu-item index="/projects">
            <el-icon :size="20">
              <DockerComposeWhaleIcon />
            </el-icon>
            <span>{{ $t('nav.projects') }}</span>
          </el-menu-item>
          <el-menu-item index="/images">
            <el-icon>
              <Files />
            </el-icon>
            <span>{{ $t('nav.images') }}</span>
          </el-menu-item>
          <el-menu-item index="/containers">
            <el-icon>
              <Box />
            </el-icon>
            <span>{{ $t('nav.containers') }}</span>
          </el-menu-item>

          <el-menu-item index="/networks">
            <el-icon>
              <Connection />
            </el-icon>
            <span>{{ $t('nav.networks') }}</span>
          </el-menu-item>
          <el-menu-item index="/volumes">
            <el-icon>
              <Folder />
            </el-icon>
            <span>{{ $t('nav.volumes') }}</span>
          </el-menu-item>
          <el-menu-item index="/settings">
            <el-icon>
              <Setting />
            </el-icon>
            <span>{{ $t('nav.settings') }}</span>
          </el-menu-item>
        </el-menu>
      </el-aside>

      <!-- 主内容区 -->
      <el-container>
        <el-header class="header">
          <div class="header-title">
            <h3>{{ pageTitle }}</h3>
          </div>
          <div class="header-actions">
            <el-select v-model="currentLang" size="small" style="width: 120px" @change="onLangChange">
              <el-option :label="$t('lang.zh')" value="zh-CN" />
              <el-option :label="$t('lang.en')" value="en-US" />
            </el-select>
            <!-- <el-badge :value="notifications" class="notification-badge">
              <el-icon size="18"><Bell /></el-icon>
            </el-badge> -->

            <el-dropdown @command="handleCommand" class="user-dropdown">
              <span class="user-info">
                <el-icon>
                  <User />
                </el-icon>
                {{ authStore.user?.username || 'Admin' }}
                <el-icon>
                  <ArrowDown />
                </el-icon>
              </span>
              <template #dropdown>
                <el-dropdown-item command="logout">{{ $t('nav.logout') }}</el-dropdown-item>
              </template>
            </el-dropdown>
          </div>
        </el-header>

        <el-main class="main-content">
          <router-view />
        </el-main>
      </el-container>
    </el-container>
  </div>
</template>

<script setup>
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from './stores/auth.js'
import { ElMessage, ElMessageBox } from 'element-plus'
import { getLang, setLang, t as $t } from './utils/i18n'
import DockerComposeWhaleIcon from '@/components/icons/DockerComposeWhaleIcon.vue'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const notifications = ref(0)
const currentLang = ref(getLang())

const pageTitle = computed(() => {
  const titles = {
    '/dashboard': $t('nav.dashboard'),
    '/containers': $t('nav.containers'),
    '/images': $t('nav.images'),
    '/projects': $t('nav.projects'),
    '/networks': $t('nav.networks'),
    '/volumes': $t('nav.volumes'),
    '/settings': $t('nav.settings')
  }
  return titles[route.path] || 'WhaleDeck'
})

const handleCommand = async (command) => {
  if (command === 'logout') {
    try {
      await ElMessageBox.confirm($t('common.confirm'), $t('nav.logout'), {
        type: 'warning'
      })

      authStore.logout()
      ElMessage.success($t('nav.logout'))
      router.push('/login')
    } catch (error) {
      // 用户取消
    }
  } else if (command === 'profile') {
    ElMessage.info($t('common.operationFailed'))
  }
}

const onLangChange = async (val) => {
  await setLang(val)
  location.reload()
}
</script>

<style scoped>
.layout-container {
  height: 100vh;
}

.sidebar {
  background-color: #2c3e50;
  color: #ecf0f1;
}

.logo {
  padding: 20px;
  text-align: center;
  border-bottom: 1px solid #34495e;
}

.logo h2 {
  margin: 0;
  color: #3498db;
  font-weight: bold;
}

.header {
  background-color: #fff;
  border-bottom: 1px solid #e4e7ed;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 20px;
}

.header-title h3 {
  margin: 0;
  color: #2c3e50;
}

.header-actions {
  display: flex;
  align-items: center;
  gap: 16px;
}

.notification-badge {
  cursor: pointer;
  color: #606266;
}

.user-dropdown {
  margin-left: 16px;
}

.user-info {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  padding: 8px 12px;
  border-radius: 4px;
  transition: background-color 0.2s;
  color: #606266;
}

.user-info:hover {
  background-color: #f5f7fa;
}

.main-content {
  background-color: #f5f7fa;
  padding: 20px;
}

.el-menu {
  border-right: none;
}

.el-menu-item {
  height: 48px;
  line-height: 48px;
}
</style>

<style>
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

body {
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif;
}

#app {
  height: 100vh;
}
</style>