<template>
  <div class="project-detail h-full flex flex-col">
    <!-- 头部信息 -->
    <div class="header mb-6 flex items-center justify-between">
      <div class="flex items-center gap-4">
        <el-button circle class="!border-gray-200" @click="$router.push('/projects')">
          <ArrowLeft :size="20" class="text-gray-600" />
        </el-button>
        <div>
          <div class="flex items-center gap-3">
            <h1 class="text-2xl font-bold text-gray-900">{{ projectName }}</h1>
            <el-tag :type="getStatusType(project?.status)" effect="light" class="capitalize">
              {{ project?.status || 'Active' }}
            </el-tag>
          </div>
          <p class="text-xs text-gray-500 mt-1 font-mono" v-if="project?.created">
            Created {{ formatTime(project.created) }}
          </p>
        </div>
      </div>

      <div class="flex items-center gap-2">
        <el-button 
          v-if="project?.status !== 'running'" 
          type="success" 
          plain 
          :loading="actionLoading"
          @click="handleAction('start')"
        >
          <Play :size="16" class="mr-1.5" />
          {{ $t('dashboard.start') }}
        </el-button>
        <el-button 
          v-else 
          type="warning" 
          plain 
          :loading="actionLoading"
          @click="handleAction('stop')"
        >
          <Square :size="16" class="mr-1.5" />
          {{ $t('dashboard.stop') }}
        </el-button>
        
        <el-divider direction="vertical" />
        
        <el-button @click="fetchProjectDetails" :loading="loading" circle>
          <RefreshCw :size="16" :class="{'animate-spin': loading}" />
        </el-button>
        <el-dropdown trigger="click" @command="handleCommand">
          <el-button circle>
            <MoreVertical :size="16" />
          </el-button>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item command="delete" class="!text-red-500">
                <Trash2 :size="14" class="mr-2" />
                {{ $t('common.delete') }}
              </el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </div>
    </div>

    <!-- 主要内容区 -->
    <div class="flex-1 min-h-0">
      <el-tabs v-model="activeTab" class="h-full border border-gray-100 rounded-xl shadow-apple-sm bg-white flex flex-col">
        <!-- 容器列表 -->
        <el-tab-pane :label="$t('project.tabContainers')" name="containers" class="h-full flex flex-col">
          <div class="p-4 h-full overflow-auto">
            <el-table 
              :data="containers" 
              style="width: 100%"
              :header-cell-style="{ background: '#F9FAFB', color: '#6B7280', fontWeight: '600' }"
            >
              <el-table-column :label="$t('common.name')" min-width="180">
                <template #default="{ row }">
                  <div class="flex items-center gap-2">
                    <div class="w-2 h-2 rounded-full" :class="row.State === 'running' ? 'bg-green-500' : 'bg-gray-300'"></div>
                    <span class="font-medium text-gray-900">{{ row.Names[0].replace('/', '') }}</span>
                  </div>
                </template>
              </el-table-column>
              <el-table-column :label="$t('image.name')" prop="Image" min-width="150" show-overflow-tooltip />
              <el-table-column :label="$t('common.status')" prop="Status" min-width="150" />
              <el-table-column :label="$t('container.ports')" min-width="150">
                <template #default="{ row }">
                  <div class="flex flex-wrap gap-1">
                    <el-tag v-for="port in row.Ports" :key="port.PrivatePort" size="small" type="info">
                      {{ port.PublicPort ? `${port.PublicPort}:` : '' }}{{ port.PrivatePort }}/{{ port.Type }}
                    </el-tag>
                  </div>
                </template>
              </el-table-column>
              <el-table-column width="100" fixed="right" align="right">
                <template #default="{ row }">
                  <el-button link type="primary" size="small" @click="$router.push(`/containers?id=${row.Id}`)">
                    {{ $t('project.viewDetails') }}
                  </el-button>
                </template>
              </el-table-column>
            </el-table>
          </div>
        </el-tab-pane>

        <!-- 配置编辑 -->
        <el-tab-pane :label="$t('project.tabConfiguration')" name="config" class="h-full flex flex-col">
          <div class="p-4 h-full flex flex-col gap-4">
            <div class="toolbar flex gap-2">
              <el-button type="primary" size="small" @click="saveConfiguration" :loading="savingConfig">
                <Save :size="14" class="mr-1.5" />
                {{ $t('project.saveAndDeploy') }}
              </el-button>
            </div>
            <div class="grid grid-cols-2 gap-4 flex-1 min-h-0">
               <div class="flex flex-col gap-2 h-full min-h-[400px]">
                  <span class="text-sm font-medium text-gray-700">docker-compose.yml</span>
                  <YamlEditor v-model="composeContent" class="flex-1" />
               </div>
               <div class="flex flex-col gap-2 h-full min-h-[400px]">
                  <span class="text-sm font-medium text-gray-700">.env</span>
                  <YamlEditor v-model="envContent" class="flex-1" />
               </div>
            </div>
          </div>
        </el-tab-pane>

        <!-- 日志 -->
        <el-tab-pane :label="$t('project.tabLogs')" name="logs" class="h-full flex flex-col">
          <div class="p-4 flex flex-col gap-3" style="height: calc(100vh - 280px); min-height: 400px;">
             <LogViewer
              :logs="logs"
              :loading="logsLoading"
              :following="followingLogs"
              v-model:tail="logTail"
              :is-compose="true"
              @refresh="fetchLogs"
              @toggle-follow="toggleFollowLogs"
              @clear="clearLogs"
              class="flex-1"
             />
          </div>
        </el-tab-pane>
      </el-tabs>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted, computed, watch, nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { 
  getProject, 
  getProjectCompose, 
  startProject, 
  stopProject, 
  deleteProject,
  updateProject 
} from '@/api/docker'
import { formatTime } from '@/utils/format'
import { t as $t } from '@/utils/i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import { 
  ArrowLeft, 
  Play, 
  Square, 
  RefreshCw, 
  MoreVertical, 
  Trash2,
  Save,
  CirclePlay,
  CirclePause
} from 'lucide-vue-next'
import YamlEditor from '@/components/YamlEditor.vue'
import LogViewer from '@/components/LogViewer.vue'
import { useLogStream } from '@/composables/useLogStream.js'
import { getProjectLogs, streamProjectLogs } from '@/api/docker.js'

const route = useRoute()
const router = useRouter()
const projectName = route.params.name

const loading = ref(false)
const actionLoading = ref(false)
const savingConfig = ref(false)
const activeTab = ref('containers')

const project = ref(null)
const containers = ref([])
const composeContent = ref('')
const envContent = ref('')

const { 
  logs, 
  loading: logsLoading, 
  following: followingLogs, 
  tail: logTail,
  fetchLogs, 
  clearLogs, 
  toggleFollow: toggleFollowLogs
} = useLogStream({
  fetchFn: (tail) => getProjectLogs(projectName, tail),
  streamFn: (onMsg, onError, onClose) => streamProjectLogs(projectName, onMsg, onError, onClose),
  isCompose: true
})

const fetchProjectDetails = async () => {
  loading.value = true
  try {
    const res = await getProject(projectName)
    if (res.data.code === 200) {
      const data = res.data.data
      project.value = data.project
      containers.value = data.containers || []
      envContent.value = data.project?.envContent || ''
      // 如果项目有 composeFile，直接使用
      if (data.project?.composeFile) {
        composeContent.value = data.project.composeFile
      }
    }
  } catch (err) {
    ElMessage.error(err.normalizedMessage || err.message || 'Failed to fetch project details')
  } finally {
    loading.value = false
  }
}

const fetchComposeFile = async () => {
  try {
    const res = await getProjectCompose(projectName)
    if (res.data.code === 200) {
      composeContent.value = res.data.data.content
    }
  } catch (err) {
    console.error(err)
  }
}

// fetchLogs handled by composable

// clearLogs handled by composable

// toggleFollowLogs handled by composable

// startFollowingLogs handled by composable

// stopFollowingLogs handled by composable

const handleAction = async (action) => {
  actionLoading.value = true
  try {
    if (action === 'start') {
      await startProject(projectName)
      ElMessage.success($t('project.startSuccess'))
    } else if (action === 'stop') {
      await stopProject(projectName)
      ElMessage.success($t('project.stopSuccess'))
    }
    await fetchProjectDetails()
  } catch (err) {
    ElMessage.error(err.message)
  } finally {
    actionLoading.value = false
  }
}

const handleCommand = async (command) => {
  if (command === 'delete') {
    try {
      await ElMessageBox.confirm(
        $t('project.confirmDelete', { name: projectName }),
        $t('common.confirm'),
        { type: 'warning' }
      )
      await deleteProject(projectName)
      ElMessage.success($t('project.deleteSuccess'))
      router.push('/projects')
    } catch (e) {
      if (e !== 'cancel') ElMessage.error(e.message)
    }
  }
}

const saveConfiguration = async () => {
  savingConfig.value = true
  try {
    // api/docker.js updateProject(name, composeFile, envContent, recreate)
    await updateProject(projectName, composeContent.value, envContent.value, true)
    ElMessage.success($t('project.configSaved'))
    await fetchProjectDetails()
  } catch (err) {
    ElMessage.error(err.message)
  } finally {
    savingConfig.value = false
  }
}

const getStatusType = (status) => {
  switch (status) {
    case 'running': return 'success'
    case 'stopped': return 'info'
    default: return 'warning'
  }
}

watch(activeTab, (val) => {
  if (val === 'config' && !composeContent.value) fetchComposeFile()
  if (val === 'logs') fetchLogs()
})

onMounted(() => {
  fetchProjectDetails()
})

onUnmounted(() => {
  // useLogStream handles its own cleanup
})
</script>

<style scoped>
.project-detail :deep(.el-tabs__content) {
  flex: 1;
  overflow: hidden;
}
.compose-editor :deep(.el-textarea__inner) {
  font-family: 'Courier New', monospace;
}
/* Apple-style shadow for card */
.shadow-apple-sm {
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.06), 0 2px 8px rgba(0, 0, 0, 0.04);
}
</style>
