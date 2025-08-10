<template>
  <div class="projects">
    <!-- 工具栏 -->
    <div class="toolbar">
      <el-button type="primary" @click="showCreateDialog = true">
        <el-icon><Plus /></el-icon>
        创建项目
      </el-button>
      <el-button @click="refreshProjects">
        <el-icon><Refresh /></el-icon>
        刷新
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
            <p>容器: {{ project.runningCount }}/{{ project.containerCount }} 运行中</p>
            <p>创建时间: {{ formatTime(project.createdAt) }}</p>
          </div>
          
          <div class="project-actions">
            <el-button-group>
              <el-button
                v-if="project.status !== 'running'"
                type="success"
                size="small"
                @click="startProject(project)"
              >
                启动
              </el-button>
              <el-button
                v-else
                type="warning"
                size="small"
                @click="stopProject(project)"
              >
                停止
              </el-button>
              <el-button
                type="info"
                size="small"
                @click="viewProject(project)"
              >
                详情
              </el-button>
              <el-button
                type="danger"
                size="small"
                @click="deleteProject(project)"
              >
                删除
              </el-button>
            </el-button-group>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 创建项目对话框 -->
    <el-dialog v-model="showCreateDialog" title="创建项目" width="700px">
      <el-form :model="createForm" label-width="100px">
        <el-form-item label="项目名称">
          <el-input v-model="createForm.name" placeholder="输入项目名称" />
        </el-form-item>
        <el-form-item label="Compose 文件">
          <div class="compose-input">
            <div class="compose-toolbar">
              <el-button size="small" @click="loadTemplate">加载模板</el-button>
              <el-button size="small" @click="validateCompose">验证格式</el-button>
              <el-button size="small" @click="clearCompose">清空</el-button>
            </div>
            <el-input
              v-model="createForm.composeFile"
              type="textarea"
              :rows="15"
              placeholder="粘贴 docker-compose.yml 内容"
              class="compose-editor"
            />
          </div>
        </el-form-item>
      </el-form>
      
      <template #footer>
        <el-button @click="showCreateDialog = false">取消</el-button>
        <el-button type="primary" @click="createProject" :loading="creating">
          创建并部署
        </el-button>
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
    ElMessage.success('项目创建成功')
    showCreateDialog.value = false
    createForm.value = { name: '', composeFile: '' }
    await refreshProjects()
  } catch (error) {
    ElMessage.error(`创建项目失败: ${error.message}`)
  } finally {
    creating.value = false
  }
}

const startProject = async (project) => {
  try {
    await apiStartProject(project.name)
    ElMessage.success(`项目 ${project.name} 启动成功`)
    await refreshProjects()
  } catch (error) {
    ElMessage.error(`启动项目失败: ${error.message}`)
  }
}

const stopProject = async (project) => {
  try {
    await apiStopProject(project.name)
    ElMessage.success(`项目 ${project.name} 停止成功`)
    await refreshProjects()
  } catch (error) {
    ElMessage.error(`停止项目失败: ${error.message}`)
  }
}

const deleteProject = async (project) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除项目 "${project.name}" 吗？此操作会删除所有相关容器。`,
      '确认删除',
      { type: 'warning' }
    )
    
    await apiDeleteProject(project.name)
    ElMessage.success(`项目 ${project.name} 删除成功`)
    await refreshProjects()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error(`删除项目失败: ${error.message}`)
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