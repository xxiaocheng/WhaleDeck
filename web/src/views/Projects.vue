<template>
  <div class="projects">
    <!-- 工具栏 -->
    <div class="toolbar flex items-center justify-between mb-6">
      <div class="flex gap-3">
        <el-button type="primary" class="!rounded-lg !h-10" @click="showCreateDialog = true">
          <Plus :size="18" class="mr-2" />
          {{ $t('project.create') }}
        </el-button>
        <el-button class="!rounded-lg !h-10" @click="refreshProjects" :loading="loading">
          <RefreshCw :size="16" class="mr-2" :class="{'animate-spin': loading}" />
          {{ $t('common.refresh') }}
        </el-button>
      </div>
      <div class="flex items-center gap-3">
        <el-select v-model="filterStatus" clearable :placeholder="$t('common.status')" class="!w-32">
          <el-option value="running" :label="$t('project.running')" />
          <el-option value="stopped" :label="$t('project.stopped')" />
          <el-option value="error" :label="$t('project.error')" />
        </el-select>
        <el-input 
          v-model="searchKeyword" 
          :placeholder="$t('common.search')" 
          class="!w-64"
          clearable
          @clear="refreshProjects"
          @keyup.enter="refreshProjects"
        >
          <template #prefix>
            <Search :size="14" class="text-gray-400" />
          </template>
        </el-input>
      </div>
    </div>

    <!-- 项目列表表格 -->
    <el-card shadow="never" class="!border-gray-100 !rounded-xl overflow-hidden shadow-apple-sm">
      <el-table 
        :data="filteredProjects" 
        v-loading="loading" 
        style="width: 100%" 
        :header-cell-style="{ background: '#F5F5F7', color: '#86868B', fontWeight: '600' }"
      >
        <!-- 项目名称 -->
        <el-table-column :label="$t('project.name')" min-width="200">
          <template #default="scope">
            <div class="flex items-start gap-3">
              <!-- 状态图标 -->
              <el-tooltip :content="scope.row.status" placement="top">
                <div class="mt-1.5 w-2.5 h-2.5 rounded-full flex-shrink-0" :class="{
                  'bg-green-500 shadow-[0_0_8px_rgba(34,197,94,0.4)]': scope.row.status === 'running',
                  'bg-gray-300': scope.row.status === 'stopped',
                  'bg-yellow-500 animate-pulse': isLoadingStatus(scope.row.status),
                  'bg-red-500': scope.row.status === 'error'
                }"></div>
              </el-tooltip>
              
              <div class="flex flex-col min-w-0">
                <span class="font-semibold text-gray-900 cursor-pointer hover:text-blue-600 transition-colors" @click="viewProject(scope.row)">{{ scope.row.name }}</span>
                <!-- 状态消息 -->
                <span v-if="scope.row.message && isLoadingStatus(scope.row.status)" class="text-xs text-yellow-600 mt-0.5">
                  {{ scope.row.message }}
                </span>
                <span v-else-if="scope.row.status === 'error' && scope.row.message" class="text-xs text-red-500 mt-0.5 truncate max-w-[200px]" :title="scope.row.message">
                  {{ scope.row.message }}
                </span>
              </div>
            </div>
          </template>
        </el-table-column>

        <!-- 状态 -->
        <el-table-column :label="$t('common.status')" width="130">
          <template #default="scope">
            <el-tag :type="getStatusType(scope.row.status)" size="small" effect="light" class="capitalize">
              {{ scope.row.status }}
            </el-tag>
          </template>
        </el-table-column>

        <!-- 容器数 -->
        <el-table-column :label="$t('project.containers')" width="120" align="center">
          <template #default="scope">
            <div class="flex items-center justify-center gap-1">
              <span class="text-green-600 font-medium">{{ scope.row.runningCount }}</span>
              <span class="text-gray-400">/</span>
              <span class="text-gray-600">{{ scope.row.containerCount }}</span>
            </div>
          </template>
        </el-table-column>

        <!-- 创建时间 -->
        <el-table-column :label="$t('project.createdAt')" width="180">
          <template #default="scope">
            <el-tooltip :content="formatTime(scope.row.createdAt, { format: { dateStyle: 'medium', timeStyle: 'medium' } })">
              <span class="text-sm text-gray-500">{{ formatFromNow(scope.row.createdAt) }}</span>
            </el-tooltip>
          </template>
        </el-table-column>

        <!-- 操作 -->
        <el-table-column width="140" fixed="right">
          <template #header>
            <span class="sr-only">{{ $t('common.actions') }}</span>
          </template>
          <template #default="scope">
            <div class="flex items-center gap-1">
              <!-- 启动/停止 -->
              <el-tooltip v-if="scope.row.status !== 'running' && !isLoadingStatus(scope.row.status)" :content="$t('dashboard.start')" :enterable="false">
                <button class="p-1.5 text-green-600 hover:bg-green-50 rounded-lg transition-colors" @click="startProject(scope.row)">
                  <Play :size="16" />
                </button>
              </el-tooltip>
              <el-tooltip v-else-if="scope.row.status === 'running'" :content="$t('dashboard.stop')" :enterable="false">
                <button class="p-1.5 text-yellow-600 hover:bg-yellow-50 rounded-lg transition-colors" @click="stopProject(scope.row)">
                  <Square :size="16" />
                </button>
              </el-tooltip>
              <div v-else class="p-1.5">
                <Loader2 :size="16" class="text-gray-400 animate-spin" />
              </div>
              
              <!-- 查看详情 -->
              <el-tooltip :content="$t('common.info')" :enterable="false">
                <button class="p-1.5 text-blue-600 hover:bg-blue-50 rounded-lg transition-colors" @click="viewProject(scope.row)">
                  <Eye :size="16" />
                </button>
              </el-tooltip>
              
              <!-- 删除 -->
              <el-tooltip :content="$t('common.delete')" :enterable="false">
                <button class="p-1.5 text-red-500 hover:bg-red-50 rounded-lg transition-colors" @click="deleteProject(scope.row)">
                  <Trash2 :size="16" />
                </button>
              </el-tooltip>
            </div>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- 创建项目对话框 -->
    <el-dialog v-model="showCreateDialog" :title="$t('project.create')" width="700px">
      <el-form :model="createForm" label-width="100px">
        <el-form-item :label="$t('common.name')">
          <el-input v-model="createForm.name" :placeholder="$t('common.name')" />
        </el-form-item>
        <div class="mt-4">
            <el-tabs v-model="activeTab" type="border-card" class="!shadow-none !border-gray-200">
            <el-tab-pane label="Docker Compose" name="compose">
                <div class="compose-input pt-2">
                <div class="compose-toolbar mb-2 flex gap-2">
                    <el-button size="small" @click="loadTemplate">{{ $t('common.add') }}</el-button>
                    <el-button size="small" @click="validateCompose">{{ $t('common.confirm') }}</el-button>
                    <el-button size="small" @click="clearCompose">{{ $t('common.reset') }}</el-button>
                </div>
                <YamlEditor v-model="createForm.composeFile" height="320px" />
                </div>
            </el-tab-pane>
            <el-tab-pane label="Environment (.env)" name="env">
                <div class="pt-2">
                    <YamlEditor v-model="createForm.envContent" height="350px" />
                </div>
            </el-tab-pane>
            </el-tabs>
        </div>
      </el-form>
      
      <template #footer>
        <el-button @click="showCreateDialog = false">{{ $t('common.cancel') }}</el-button>
        <el-button type="primary" @click="createProject" :loading="creating">{{ $t('project.createAndDeploy') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { useDockerStore } from '../stores/docker.js'
import {
  createProject as apiCreateProject,
  startProject as apiStartProject,
  stopProject as apiStopProject,
  deleteProject as apiDeleteProject
} from '../api/docker.js'
import { ElMessage, ElMessageBox } from 'element-plus'
import { formatTime as fmtTime, formatFromNow } from '../utils/format.js'
import { t as $t } from '@/utils/i18n'
import { Plus, RefreshCw, Search, Play, Square, Eye, Trash2, Loader2 } from 'lucide-vue-next'
import YamlEditor from '@/components/YamlEditor.vue'

let pollInterval = null

const dockerStore = useDockerStore()
const router = useRouter()

const loading = ref(false)
const creating = ref(false)
const showCreateDialog = ref(false)
const activeTab = ref('compose')
const searchKeyword = ref('')
const filterStatus = ref('')

const createForm = ref({
  name: '',
  composeFile: '',
  envContent: ''
})

const projects = computed(() => dockerStore.projects)

const filteredProjects = computed(() => {
  let result = projects.value
  
  if (filterStatus.value) {
    result = result.filter(p => p.status === filterStatus.value)
  }
  
  if (searchKeyword.value) {
    const keyword = searchKeyword.value.toLowerCase()
    result = result.filter(p => p.name.toLowerCase().includes(keyword))
  }
  
  return result
})

const defaultTemplate = `version: '3.8'
services:
  web:
    image: nginx:latest
    ports:
      - "80:80"
    volumes:
      - ./html:/usr/share/nginx/html
    restart: unless-stopped
    
  database:
    image: mysql:8.0
    environment:
      MYSQL_ROOT_PASSWORD: password
      MYSQL_DATABASE: app
    volumes:
      - db_data:/var/lib/mysql
    restart: unless-stopped

volumes:
  db_data:
`

const refreshProjects = async () => {
  loading.value = true
  try {
    await dockerStore.fetchProjects()
  } finally {
    loading.value = false
  }
}

const formatTime = (timestamp) => fmtTime(timestamp)

const createProject = async () => {
  try {
    creating.value = true
    await apiCreateProject(createForm.value)
    ElMessage.success($t('project.createSuccess'))
    showCreateDialog.value = false
    createForm.value = { name: '', composeFile: '' }
    await refreshProjects()
  } catch (error) {
    ElMessage.error($t('project.createFailed', { msg: error.message }))
  } finally {
    creating.value = false
  }
}

const startProject = async (project) => {
  try {
    await apiStartProject(project.name)
    ElMessage.success($t('project.startSuccess'))
    await refreshProjects()
  } catch (error) {
    ElMessage.error($t('project.startFailed', { msg: error.message }))
  }
}

const stopProject = async (project) => {
  try {
    await apiStopProject(project.name)
    ElMessage.success($t('project.stopSuccess'))
    await refreshProjects()
  } catch (error) {
    ElMessage.error($t('project.stopFailed', { msg: error.message }))
  }
}

const deleteProject = async (project) => {
  try {
    await ElMessageBox.confirm(
      $t('project.confirmDelete', { name: project.name }),
      $t('common.confirm'),
      { type: 'warning' }
    )
    
    await apiDeleteProject(project.name)
    ElMessage.success($t('project.deleteSuccess'))
    await refreshProjects()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error($t('project.createFailed', { msg: error.message }))
    }
  }
}

const viewProject = (project) => {
  // 检查是否是 WhaleDeck 管理的项目（有 composeFile 的项目）
  if (!project.composeFile) {
    ElMessage.warning($t('project.externalProjectMessage'))
    return
  }
  router.push(`/projects/${project.name}`)
}

const loadTemplate = () => {
  createForm.value.composeFile = defaultTemplate
  ElMessage.success('模板已加载')
}

const validateCompose = () => {
  try {
    // 简单的 YAML 格式验证
    const lines = createForm.value.composeFile.split('\n')
    let hasVersion = false
    let hasServices = false
    
    for (const line of lines) {
      if (line.trim().startsWith('version:')) hasVersion = true
      if (line.trim().startsWith('services:')) hasServices = true
    }
    
    if (!hasVersion) {
      ElMessage.error('缺少 version 字段')
      return
    }
    if (!hasServices) {
      ElMessage.error('缺少 services 字段')
      return
    }
    
    ElMessage.success('Compose 文件格式验证通过')
  } catch (error) {
    ElMessage.error('Compose 文件格式有误')
  }
}

const clearCompose = () => {
  createForm.value.composeFile = ''
  ElMessage.info('已清空')
}

const getStatusType = (status) => {
  switch (status) {
    case 'running': return 'success'
    case 'error': return 'danger'
    case 'creating':
    case 'pulling':
    case 'starting':
      return 'warning'
    default: return 'info'
  }
}

const isLoadingStatus = (status) => {
  return ['creating', 'pulling', 'starting'].includes(status)
}

onMounted(async () => {
  await refreshProjects()
  // 每 3 秒自动刷新一次，实时更新状态
  pollInterval = setInterval(async () => {
    // 静默刷新，不显示 loading
    try {
      await dockerStore.fetchProjects()
    } catch (e) {
      console.error('Auto refresh failed', e)
    }
  }, 3000)
})

onUnmounted(() => {
  if (pollInterval) {
    clearInterval(pollInterval)
  }
})
</script>

<style scoped>
.projects {
  padding: 0;
}

.compose-input {
  width: 100%;
}

.compose-toolbar {
  margin-bottom: 8px;
  display: flex;
  gap: 8px;
}

.compose-editor {
  font-family: 'Courier New', monospace;
  font-size: 12px;
}

.compose-editor :deep(.el-textarea__inner) {
  font-family: 'Courier New', monospace;
  font-size: 12px;
  line-height: 1.4;
}

/* Apple-style shadow for card */
.shadow-apple-sm {
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.06), 0 2px 8px rgba(0, 0, 0, 0.04);
}
</style>