<template>
  <div class="projects">
    <!-- 工具栏 -->
    <div class="toolbar">
      <el-button type="primary" @click="showCreateDialog = true">
        <el-icon><Plus /></el-icon>
        {{ $t('project.create') }}
      </el-button>
      <el-button @click="refreshProjects" :loading="loading">
        <el-icon><Refresh /></el-icon>
        {{ $t('common.refresh') }}
      </el-button>
    </div>

    <!-- 项目列表 -->
    <el-row :gutter="20">
      <el-col :span="8" v-for="project in projects" :key="project.name">
        <el-card class="project-card">
          <template #header>
            <div class="project-header">
              <span class="project-name">{{ project.name }}</span>
              <el-tag :type="project.status === 'running' ? 'success' : 'info'">
                {{ project.status }}
              </el-tag>
            </div>
          </template>
          
          <div class="project-info">
             <p>{{ $t('project.containersRunning', { running: project.runningCount, total: project.containerCount }) }}</p>
             <p>{{ $t('project.createdAt') }}: {{ formatTime(project.createdAt) }}</p>
          </div>
          
          <div class="project-actions">
            <el-button-group>
              <el-button
                v-if="project.status !== 'running'"
                type="success"
                size="small"
                @click="startProject(project)"
              >
                {{ $t('dashboard.start') }}
              </el-button>
              <el-button
                v-else
                type="warning"
                size="small"
                @click="stopProject(project)"
              >
                {{ $t('dashboard.stop') }}
              </el-button>
              <el-button
                type="info"
                size="small"
                @click="viewProject(project)"
              >
                {{ $t('common.info') }}
              </el-button>
              <el-button
                type="danger"
                size="small"
                @click="deleteProject(project)"
              >
                {{ $t('common.delete') }}
              </el-button>
            </el-button-group>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 创建项目对话框 -->
    <el-dialog v-model="showCreateDialog" :title="$t('project.create')" width="700px">
      <el-form :model="createForm" label-width="100px">
        <el-form-item :label="$t('common.name')">
          <el-input v-model="createForm.name" :placeholder="$t('common.name')" />
        </el-form-item>
        <el-form-item label="Compose">
          <div class="compose-input">
            <div class="compose-toolbar">
              <el-button size="small" @click="loadTemplate">{{ $t('common.add') }}</el-button>
              <el-button size="small" @click="validateCompose">{{ $t('common.confirm') }}</el-button>
              <el-button size="small" @click="clearCompose">{{ $t('common.reset') }}</el-button>
            </div>
            <el-input
              v-model="createForm.composeFile"
              type="textarea"
              :rows="15"
              placeholder="docker-compose.yml"
              class="compose-editor"
            />
          </div>
        </el-form-item>
      </el-form>
      
      <template #footer>
        <el-button @click="showCreateDialog = false">{{ $t('common.cancel') }}</el-button>
        <el-button type="primary" @click="createProject" :loading="creating">{{ $t('project.createAndDeploy') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useDockerStore } from '../stores/docker.js'
import {
  createProject as apiCreateProject,
  startProject as apiStartProject,
  stopProject as apiStopProject,
  deleteProject as apiDeleteProject
} from '../api/docker.js'
import { ElMessage, ElMessageBox } from 'element-plus'
import { formatTime as fmtTime } from '../utils/format.js'

const dockerStore = useDockerStore()

const loading = ref(false)
const creating = ref(false)
const showCreateDialog = ref(false)

const createForm = ref({
  name: '',
  composeFile: ''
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

const projects = computed(() => dockerStore.projects)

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
  ElMessage.info('项目详情功能开发中...')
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

onMounted(async () => {
  await refreshProjects()
})
</script>

<style scoped>
.projects {
  padding: 0;
}

.toolbar {
  margin-bottom: 20px;
  display: flex;
  gap: 12px;
}

.project-card {
  margin-bottom: 20px;
  height: 200px;
}

.project-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.project-name {
  font-weight: bold;
  font-size: 16px;
}

.project-info {
  margin-bottom: 16px;
}

.project-info p {
  margin: 8px 0;
  color: #606266;
  font-size: 14px;
}

.project-actions {
  display: flex;
  justify-content: center;
}

.el-button-group {
  display: flex;
  gap: 4px;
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
</style>