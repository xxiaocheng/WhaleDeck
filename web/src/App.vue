<template>
  <div class="flex h-screen w-full bg-apple-gray-50 font-sans text-apple-text overflow-hidden">
    <!-- Sidebar -->
    <aside class="w-64 bg-white/70 backdrop-blur-xl border-r border-white/20 flex flex-col shadow-apple-md z-50">
      <div class="h-16 flex items-center px-6 border-b border-black/5">
        <span class="text-xl font-semibold tracking-tight text-apple-text flex items-center gap-2">
          <svg width="24" height="24" viewBox="0 0 24 24" fill="none" class="text-apple-blue">
            <path d="M12 2L2 7L12 12L22 7L12 2Z" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
            <path d="M2 17L12 22L22 17" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
            <path d="M2 12L12 17L22 12" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
          </svg>
          WhaleDeck
        </span>
      </div>

      <nav class="flex-1 px-3 py-4 space-y-1 overflow-y-auto">
        <template v-for="item in menuItems" :key="item.path">
          <router-link
            :to="item.path"
            class="flex items-center gap-3 px-3 py-2.5 rounded-lg text-sm font-medium transition-all duration-300 ease-apple-ease group relative"
            :class="[
              $route.path === item.path 
                ? 'bg-white text-apple-blue shadow-apple-sm' 
                : 'text-gray-500 hover:bg-black/5 hover:text-apple-text'
            ]"
          >
            <component 
              :is="item.icon" 
              :size="18" 
              stroke-width="2"
              class="transition-colors duration-300"
              :class="$route.path === item.path ? 'text-apple-blue' : 'text-gray-400 group-hover:text-apple-text'" 
            />
            {{ item.label }}
            
            <!-- Active Indicator (Optional Polish) -->
            <div v-if="$route.path === item.path" class="absolute left-0 top-1/2 -translate-y-1/2 w-1 h-5 bg-apple-blue rounded-r-full opacity-0 hover:opacity-100 transition-opacity"></div>
          </router-link>
        </template>
      </nav>

      <!-- Bottom Actions -->
      <div class="p-4 border-t border-black/5">
        <button 
          @click="toggleLang"
          class="flex items-center justify-between w-full px-3 py-2 text-sm text-gray-500 hover:bg-black/5 rounded-lg transition-colors cursor-pointer"
        >
          <div class="flex items-center gap-2">
            <Globe :size="16" />
            <span>{{ currentLang === 'zh-CN' ? '中文' : 'English' }}</span>
          </div>
          <ChevronRight :size="14" class="opacity-50" />
        </button>
      </div>
    </aside>

    <!-- Main Content -->
    <main class="flex-1 flex flex-col min-w-0 overflow-hidden relative">
      <!-- Top Bar (Glassy) -->
      <header class="h-16 flex items-center justify-between px-8 pt-4 pb-2 z-40 bg-apple-gray-50/50 backdrop-blur-sm sticky top-0">
        <h1 class="text-2xl font-bold tracking-tight text-apple-text">
          {{ pageTitle }}
        </h1>
        <div class="flex items-center gap-4">
          <!-- User/Profile placeholder or Status -->
          <div class="w-8 h-8 rounded-full bg-gray-200 border border-white shadow-sm flex items-center justify-center">
             <User :size="16" class="text-gray-500" />
          </div>
        </div>
      </header>

      <!-- Content Area -->
      <div class="flex-1 overflow-y-auto overflow-x-hidden p-8 pt-2">
        <!-- Route Transition -->
        <router-view v-slot="{ Component }">
          <transition 
            name="fade-slide" 
            mode="out-in"
          >
            <component :is="Component" />
          </transition>
        </router-view>
      </div>
    </main>
  </div>
</template>

<script setup>
import { computed, ref } from 'vue'
import { useRoute } from 'vue-router'
import { getLang, setLang, t as $t } from './utils/i18n'
import {
  LayoutDashboard,
  Layers,
  Box,
  Image as ImageIcon,
  Network,
  HardDrive,
  Settings,
  Globe,
  User,
  ChevronRight
} from 'lucide-vue-next'

const route = useRoute()
const currentLang = ref(getLang())

const menuItems = computed(() => [
  { path: '/dashboard', label: $t('nav.dashboard'), icon: LayoutDashboard },
  { path: '/projects', label: $t('nav.projects'), icon: Layers },
  { path: '/images', label: $t('nav.images'), icon: ImageIcon },
  { path: '/containers', label: $t('nav.containers'), icon: Box },
  { path: '/networks', label: $t('nav.networks'), icon: Network },
  { path: '/volumes', label: $t('nav.volumes'), icon: HardDrive },
  { path: '/settings', label: $t('nav.settings'), icon: Settings },
])

const pageTitle = computed(() => {
  const item = menuItems.value.find(i => i.path === route.path)
  return item ? item.label : 'WhaleDeck'
})

const toggleLang = async () => {
  const newLang = currentLang.value === 'zh-CN' ? 'en-US' : 'zh-CN'
  await setLang(newLang)
  location.reload()
}
</script>

<style>
/* Global Transition Styles */
.fade-slide-enter-active,
.fade-slide-leave-active {
  transition: all 0.2s cubic-bezier(0.25, 0.1, 0.25, 1);
}

.fade-slide-enter-from {
  opacity: 0;
  transform: translateY(6px);
}

.fade-slide-leave-to {
  opacity: 0;
  transform: translateY(-4px);
}

/* Scrollbar refinement for Webkit */
::-webkit-scrollbar {
  width: 8px;
  height: 8px;
}
::-webkit-scrollbar-track {
  background: transparent;
}
::-webkit-scrollbar-thumb {
  background: rgba(0, 0, 0, 0.1);
  border-radius: 4px;
}
::-webkit-scrollbar-thumb:hover {
  background: rgba(0, 0, 0, 0.2);
}
</style>