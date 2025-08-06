<template>
  <div class="containers">
    <!-- 操作栏 -->
    <div class="toolbar">
      <el-button type="primary" @click="showCreateDialog = true">
        <el-icon><Plus /></el-icon>
        创建容器
      </el-button>
      <el-button @click="refreshContainers">
        <el-icon><Refresh /></el-icon>
        刷新
      </el-button>
    </div>

    <!-- 容器列表 -->
    <el-card>
      <el-table
        :data="containers"
        v-loading="loading"
        style="width: 100%"
        @selection-change="handleSelectionChange"
      >
        <el-table-column type="selection" width="55" />
        
        <el-table-column label="状态" width="80">
          <template #default="scope">
            <el-tooltip :content="scope.row.status" placement="top">
              <div class="status-indicator">
                <div
                  class="status-dot"
                  :class="{
                    'running': scope.row.state === 'running',
                    'stopped': scope.row.state === 'exited',
                    'paused': scope.row.state === 'paused'
                  }"
                ></div>
              </div>
            </el-tooltip>
          </template>
        </el-table-column>
        
        <el-table-column label="容器名称" prop="name" min-width="150">
          <template #default="scope">
            <el-button type="text" @click="showContainerDetails(scope.row)">
              {{ scope.row.name }}
            </el-button>
          </template>
        </el-table-column>
        
        <el-table-column label="镜像" prop="image" min-width="200" />
        
        <el-table-column label="创建时间" width="160">
          <template #default="scope">
            {{ formatTime(scope.row.created) }}
          </template>
        </el-table-column>
        
        <el-table-column label="端口" min-width="120">
          <template #default="scope">
            <div v-if="scope.row.ports && scope.row.ports.length > 0">
              <el-tag
                v-for="port in scope.row.ports.slice(0, 2)"
                :key="port.privatePort"
                size="small"
                class="port-tag"
              >
                {{ port.publicPort }}:{{ port.privatePort }}
              </el-tag>
              <el-tooltip
                v-if="scope.row.ports.length > 2"
                :content="scope.row.ports.slice(2).map(p => `${p.publicPort}:${p.privatePort}`).join(', ')"
              >
                <el-tag size="small" class="port-tag">+{{ scope.row.ports.length - 2 }}</el-tag>
              </el-tooltip>
            </div>
            <span v-else class="no-ports">-</span>
          </template>
        </el-table-column>
        
        <el-table-column label="操作" width="240" fixed="right">
          <template #default="scope">
            <el-button-group>
              <el-button
                v-if="scope.row.state !== 'running'"
                type="success"
                size="small"
                @click="startContainer(scope.row)"
              >
                启动
              </el-button>
              <el-button
                v-if="scope.row.state === 'running'"
                type="warning"
                size="small"
                @click="stopContainer(scope.row)"
              >
                停止
              </el-button>
              <el-button
                type="info"
                size="small"
                @click="restartContainer(scope.row)"
              >
                重启
              </el-button>
              <el-button
                type="danger"
                size="small"
                @click="deleteContainer(scope.row)"
              >
                删除
              </el-button>
            </el-button-group>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- 创建容器对话框 -->
    <el-dialog
      v-model="showCreateDialog"
      title="创建容器"
      width="600px"
      @close="resetCreateForm"
    >
      <el-form
        ref="createFormRef"
        :model="createForm"
        :rules="createRules"
        label-width="100px"
      >
        <el-form-item label="容器名称" prop="name">
          <el-input v-model="createForm.name" placeholder="输入容器名称" />
        </el-form-item>
        
        <el-form-item label="镜像" prop="image">
          <el-input v-model="createForm.image" placeholder="例如: nginx:latest" />
        </el-form-item>
        
        <el-form-item label="端口映射">
          <div class="port-mappings">
            <div
              v-for="(port, index) in createForm.ports"
              :key="index"
              class="port-mapping"
            >
              <el-input
                v-model="port.host"
                placeholder="主机端口"
                style="width: 120px;"
              />
              <span class="port-separator">:</span>
              <el-input
                v-model="port.container"
                placeholder="容器端口"
                style="width: 120px;"
              />
              <el-button
                type="danger"
                size="small"
                @click="removePortMapping(index)"
                :disabled="createForm.ports.length === 1"
              >
                删除
              </el-button>
            </div>
            <el-button type="text" @click="addPortMapping">
              <el-icon><Plus /></el-icon>
              添加端口映射
            </el-button>
          </div>
        </el-form-item>
        
        <el-form-item label="环境变量">
          <div class="env-variables">
            <div
              v-for="(env, index) in createForm.environment"
              :key="index"
              class="env-variable"
            >
              <el-input
                v-model="env.key"
                placeholder="变量名"
                style="width: 150px;"
              />
              <span>=</span>
              <el-input
                v-model="env.value"
                placeholder="变量值"
                style="width: 200px;"
              />
              <el-button
                type="danger"
                size="small"
                @click="removeEnvVariable(index)"
              >
                删除
              </el-button>
            </div>
            <el-button type="text" @click="addEnvVariable">
              <el-icon><Plus /></el-icon>
              添加环境变量
            </el-button>
          </div>
        </el-form-item>
        
        <el-form-item label="重启策略">
          <el-select v-model="createForm.restartPolicy">
            <el-option label="不重启" value="no" />
            <el-option label="总是重启" value="always" />
            <el-option label="除非停止" value="unless-stopped" />
            <el-option label="失败时重启" value="on-failure" />
          </el-select>
        </el-form-item>
      </el-form>
      
      <template #footer>
        <el-button @click="showCreateDialog = false">取消</el-button>
        <el-button type="primary" @click="createContainer" :loading="creating">
          创建
        </el-button>
      </template>
    </el-dialog>

    <!-- 容器详情对话框 -->
    <el-dialog
      v-model="showDetailsDialog"
      :title="`容器详情 - ${selectedContainer?.name}`"
      width="800px"
    >
      <el-tabs v-model="activeDetailsTab">
        <el-tab-pane label="基本信息" name="info">
          <div v-if="selectedContainer" class="container-details">
            <el-descriptions :column="2" border>
              <el-descriptions-item label="容器ID">
                {{ selectedContainer.id }}
              </el-descriptions-item>
              <el-descriptions-item label="容器名称">
                {{ selectedContainer.name }}
              </el-descriptions-item>
              <el-descriptions-item label="镜像">
                {{ selectedContainer.image }}
              </el-descriptions-item>
              <el-descriptions-item label="状态">
                <el-tag :type="selectedContainer.state === 'running' ? 'success' : 'info'">
                  {{ selectedContainer.state }}
                </el-tag>
              </el-descriptions-item>
              <el-descriptions-item label="创建时间" :span="2">
                {{ formatTime(selectedContainer.created) }}
              </el-descriptions-item>
            </el-descriptions>
          </div>
        </el-tab-pane>
        
        <el-tab-pane label="日志" name="logs">
          <div class="logs-container">
            <div class="logs-toolbar">
              <el-button size="small" @click="refreshLogs">
                <el-icon><Refresh /></el-icon>
                刷新
              </el-button>
              <el-button 
                size="small" 
                @click="toggleFollowLogs"
                :type="followingLogs ? 'danger' : 'success'"
              >
                <el-icon><VideoPlay v-if="!followingLogs" /><VideoPause v-else /></el-icon>
                {{ followingLogs ? '停止跟踪' : '跟踪日志' }}
              </el-button>
              <el-button size="small" @click="clearLogs">
                <el-icon><Delete /></el-icon>
                清空
              </el-button>
              <el-select v-model="logTail" size="small" style="width: 100px;">
                <el-option label="50行" value="50" />
                <el-option label="100行" value="100" />
                <el-option label="200行" value="200" />
                <el-option label="500行" value="500" />
                <el-option label="全部" value="all" />
              </el-select>
            </div>
            <div class="logs-content" ref="logsContainer">
              <pre v-if="containerLogs" class="logs-text">{{ containerLogs }}</pre>
              <div v-else class="no-logs">暂无日志</div>
            </div>
          </div>
        </el-tab-pane>
        
        <el-tab-pane label="资源监控" name="stats">
          <div class="stats-container">
            <el-row :gutter="20">
              <el-col :span="12">
                <el-card>
                  <div class="stat-item">
                    <div class="stat-label">CPU 使用率</div>
                    <div class="stat-value">
                      {{ containerStats.cpu?.toFixed(2) || 0 }}%
                    </div>
                  </div>
                </el-card>
              </el-col>
              <el-col :span="12">
                <el-card>
                  <div class="stat-item">
                    <div class="stat-label">内存使用率</div>
                    <div class="stat-value">
                      {{ containerStats.memory?.toFixed(2) || 0 }}%
                    </div>
                  </div>
                </el-card>
              </el-col>
            </el-row>
          </div>
        </el-tab-pane>
        
        <el-tab-pane label="控制台" name="terminal" v-if="selectedContainer?.state === 'running'">
          <div class="terminal-container">
            <div class="terminal-toolbar">
              <el-button size="small" @click="connectTerminal" :disabled="terminalConnected">
                <el-icon><Connection /></el-icon>
                {{ terminalConnected ? '已连接' : '连接终端' }}
              </el-button>
              <el-button size="small" @click="disconnectTerminal" :disabled="!terminalConnected">
                <el-icon><Close /></el-icon>
                断开连接
              </el-button>
              <el-button size="small" @click="clearTerminal">
                <el-icon><Delete /></el-icon>
                清屏
              </el-button>
            </div>
            <div class="terminal-content" ref="terminalContainer">
              <div v-if="!terminalConnected" class="terminal-placeholder">
                点击"连接终端"开始使用容器控制台
              </div>
              <div v-else class="terminal-output" ref="terminalOutput">
                <div v-for="(line, index) in terminalLines" :key="index" class="terminal-line">
                  {{ line }}
                </div>
                <div class="terminal-input-line">
                  <span class="terminal-prompt">$ </span>
                  <input 
                    ref="terminalInput"
                    v-model="currentCommand"
                    @keydown="handleKeyDown"
                    class="terminal-input"
                    :disabled="!terminalConnected"
                  />
                </div>
              </div>
            </div>
          </div>
        </el-tab-pane>
      </el-tabs>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useDockerStore } from '../stores/docker.js'
import {
  startContainer as apiStartContainer,
  stopContainer as apiStopContainer,
  restartContainer as apiRestartContainer,
  deleteContainer as apiDeleteContainer,
  createContainer as apiCreateContainer,
  getContainerLogs,
  getContainerStats
} from '../api/docker.js'
import { ElMessage, ElMessageBox } from 'element-plus'

const dockerStore = useDockerStore()

// 响应式数据
const loading = ref(false)
const creating = ref(false)
const showCreateDialog = ref(false)
const showDetailsDialog = ref(false)
const activeDetailsTab = ref('info')
const selectedContainers = ref([])
const selectedContainer = ref(null)
const containerLogs = ref('')
const containerStats = ref({})
const followingLogs = ref(false)
const logTail = ref('100')
const logsContainer = ref(null)
const logWebSocket = ref(null)
const terminalConnected = ref(false)
const terminalLines = ref([])
const currentCommand = ref('')
const terminalWebSocket = ref(null)
const terminalContainer = ref(null)
const terminalInput = ref(null)
const terminalOutput = ref(null)

// 创建容器表单
const createForm = ref({
  name: '',
  image: '',
  ports: [{ host: '', container: '' }],
  environment: [],
  restartPolicy: 'no'
})

const createFormRef = ref()

const createRules = {
  name: [
    { required: true, message: '请输入容器名称', trigger: 'blur' }
  ],
  image: [
    { required: true, message: '请输入镜像名称', trigger: 'blur' }
  ]
}

// 计算属性
const containers = computed(() => dockerStore.containers)

// 方法
const refreshContainers = async () => {
  loading.value = true
  try {
    await dockerStore.fetchContainers()
  } finally {
    loading.value = false
  }
}

const handleSelectionChange = (selection) => {
  selectedContainers.value = selection
}

const formatTime = (timestamp) => {
  return new Date(timestamp).toLocaleString()
}

const startContainer = async (container) => {
  try {
    await apiStartContainer(container.id)
    ElMessage.success(`容器 ${container.name} 启动成功`)
    await refreshContainers()
  } catch (error) {
    ElMessage.error(`启动容器失败: ${error.message}`)
  }
}

const stopContainer = async (container) => {
  try {
    await apiStopContainer(container.id)
    ElMessage.success(`容器 ${container.name} 停止成功`)
    await refreshContainers()
  } catch (error) {
    ElMessage.error(`停止容器失败: ${error.message}`)
  }
}

const restartContainer = async (container) => {
  try {
    await apiRestartContainer(container.id)
    ElMessage.success(`容器 ${container.name} 重启成功`)
    await refreshContainers()
  } catch (error) {
    ElMessage.error(`重启容器失败: ${error.message}`)
  }
}

const deleteContainer = async (container) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除容器 "${container.name}" 吗？此操作不可恢复。`,
      '确认删除',
      {
        confirmButtonText: '删除',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    const force = container.state === 'running'
    await apiDeleteContainer(container.id, force)
    ElMessage.success(`容器 ${container.name} 删除成功`)
    await refreshContainers()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error(`删除容器失败: ${error.message}`)
    }
  }
}

const addPortMapping = () => {
  createForm.value.ports.push({ host: '', container: '' })
}

const removePortMapping = (index) => {
  createForm.value.ports.splice(index, 1)
}

const addEnvVariable = () => {
  createForm.value.environment.push({ key: '', value: '' })
}

const removeEnvVariable = (index) => {
  createForm.value.environment.splice(index, 1)
}

const resetCreateForm = () => {
  createForm.value = {
    name: '',
    image: '',
    ports: [{ host: '', container: '' }],
    environment: [],
    restartPolicy: 'no'
  }
  createFormRef.value?.resetFields()
}

const createContainer = async () => {
  try {
    await createFormRef.value.validate()
    
    creating.value = true
    
    // 转换端口映射格式
    const ports = {}
    createForm.value.ports.forEach(port => {
      if (port.host && port.container) {
        ports[port.host] = port.container
      }
    })
    
    // 转换环境变量格式
    const environment = createForm.value.environment
      .filter(env => env.key && env.value)
      .map(env => `${env.key}=${env.value}`)
    
    const containerData = {
      name: createForm.value.name,
      image: createForm.value.image,
      ports,
      environment,
      restartPolicy: createForm.value.restartPolicy
    }
    
    await apiCreateContainer(containerData)
    ElMessage.success('容器创建成功')
    showCreateDialog.value = false
    resetCreateForm()
    await refreshContainers()
  } catch (error) {
    ElMessage.error(`创建容器失败: ${error.message}`)
  } finally {
    creating.value = false
  }
}

const showContainerDetails = async (container) => {
  selectedContainer.value = container
  showDetailsDialog.value = true
  activeDetailsTab.value = 'info'
  
  // 加载日志
  await refreshLogs()
  
  // 加载统计信息
  await refreshStats()
}

const refreshLogs = async () => {
  if (!selectedContainer.value) return
  
  try {
    const logs = await getContainerLogs(selectedContainer.value.id, logTail.value)
    containerLogs.value = logs.logs || ''
    // 自动滚动到底部
    nextTick(() => {
      if (logsContainer.value) {
        logsContainer.value.scrollTop = logsContainer.value.scrollHeight
      }
    })
  } catch (error) {
    console.error('Failed to load logs:', error)
    containerLogs.value = '加载日志失败'
  }
}

const toggleFollowLogs = () => {
  if (followingLogs.value) {
    stopFollowingLogs()
  } else {
    startFollowingLogs()
  }
}

const startFollowingLogs = () => {
  if (!selectedContainer.value) return
  
  followingLogs.value = true
  
  // 使用 Server-Sent Events 来跟踪日志
  const eventSource = new EventSource(
    `/api/v1/containers/${selectedContainer.value.id}/logs?follow=true&tail=${logTail.value}`
  )
  
  eventSource.onmessage = (event) => {
    if (event.data) {
      containerLogs.value += event.data + '\n'
      // 自动滚动到底部
      nextTick(() => {
        if (logsContainer.value) {
          logsContainer.value.scrollTop = logsContainer.value.scrollHeight
        }
      })
    }
  }
  
  eventSource.onerror = () => {
    console.error('Log stream error')
    stopFollowingLogs()
  }
  
  logWebSocket.value = eventSource
}

const stopFollowingLogs = () => {
  followingLogs.value = false
  if (logWebSocket.value) {
    logWebSocket.value.close()
    logWebSocket.value = null
  }
}

const clearLogs = () => {
  containerLogs.value = ''
}

const refreshStats = async () => {
  if (!selectedContainer.value) return
  
  try {
    const stats = await getContainerStats(selectedContainer.value.id)
    containerStats.value = stats
  } catch (error) {
    console.error('Failed to load stats:', error)
    containerStats.value = {}
  }
}

const connectTerminal = () => {
  if (!selectedContainer.value) return
  
  const wsUrl = `ws://${window.location.host}/api/v1/containers/${selectedContainer.value.id}/terminal`
  terminalWebSocket.value = new WebSocket(wsUrl)
  
  terminalWebSocket.value.onopen = () => {
    terminalConnected.value = true
    terminalLines.value.push('连接到容器终端...')
    nextTick(() => {
      if (terminalInput.value) {
        terminalInput.value.focus()
      }
    })
  }
  
  terminalWebSocket.value.onmessage = (event) => {
    const output = event.data
    if (output) {
      // 将输出按行分割并添加到终端
      const lines = output.split('\n')
      lines.forEach((line, index) => {
        if (index === lines.length - 1 && line === '') return
        terminalLines.value.push(line)
      })
      
      // 自动滚动到底部
      nextTick(() => {
        if (terminalOutput.value) {
          terminalOutput.value.scrollTop = terminalOutput.value.scrollHeight
        }
      })
    }
  }
  
  terminalWebSocket.value.onclose = () => {
    terminalConnected.value = false
    terminalLines.value.push('终端连接已断开')
  }
  
  terminalWebSocket.value.onerror = (error) => {
    console.error('Terminal WebSocket error:', error)
    terminalLines.value.push('终端连接错误')
    terminalConnected.value = false
  }
}

const disconnectTerminal = () => {
  if (terminalWebSocket.value) {
    terminalWebSocket.value.close()
    terminalWebSocket.value = null
  }
  terminalConnected.value = false
}

const clearTerminal = () => {
  terminalLines.value = []
}

const handleKeyDown = (event) => {
  if (event.key === 'Enter') {
    event.preventDefault()
    sendCommand()
  } else if (event.key === 'ArrowUp') {
    event.preventDefault()
    // TODO: 实现命令历史
  } else if (event.key === 'ArrowDown') {
    event.preventDefault()
    // TODO: 实现命令历史
  }
}

const sendCommand = () => {
  if (!terminalWebSocket.value || !currentCommand.value.trim()) return
  
  const command = currentCommand.value.trim()
  terminalLines.value.push(`$ ${command}`)
  
  // 发送命令到终端
  terminalWebSocket.value.send(command + '\n')
  currentCommand.value = ''
}

// 生命周期
onMounted(async () => {
  await refreshContainers()
})
</script>

<style scoped>
.containers {
  padding: 0;
}

.toolbar {
  margin-bottom: 16px;
  display: flex;
  gap: 12px;
}

.status-indicator {
  display: flex;
  justify-content: center;
  align-items: center;
}

.status-dot {
  width: 12px;
  height: 12px;
  border-radius: 50%;
  background-color: #ddd;
}

.status-dot.running {
  background-color: #67c23a;
  box-shadow: 0 0 6px rgba(103, 194, 58, 0.5);
}

.status-dot.stopped {
  background-color: #909399;
}

.status-dot.paused {
  background-color: #e6a23c;
}

.port-tag {
  margin-right: 4px;
  margin-bottom: 2px;
}

.no-ports {
  color: #c0c4cc;
}

.port-mappings,
.env-variables {
  width: 100%;
}

.port-mapping,
.env-variable {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
}

.port-separator {
  font-weight: bold;
  color: #606266;
}

.container-details {
  margin-bottom: 20px;
}

.logs-container {
  height: 400px;
  display: flex;
  flex-direction: column;
}

.logs-toolbar {
  margin-bottom: 12px;
  display: flex;
  gap: 8px;
}

.logs-content {
  flex: 1;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  overflow: auto;
  background-color: #000;
  color: #fff;
  padding: 12px;
}

.logs-text {
  margin: 0;
  font-family: 'Courier New', monospace;
  font-size: 12px;
  line-height: 1.4;
  white-space: pre-wrap;
  word-break: break-all;
}

.no-logs {
  color: #909399;
  text-align: center;
  padding: 20px;
}

.stats-container {
  padding: 20px 0;
}

.stat-item {
  text-align: center;
  padding: 20px;
}

.stat-label {
  font-size: 14px;
  color: #909399;
  margin-bottom: 8px;
}

.stat-value {
  font-size: 28px;
  font-weight: bold;
  color: #303133;
}

.el-button-group {
  display: flex;
  gap: 4px;
}

.el-button-group .el-button {
  margin-left: 0;
}

/* 终端样式 */
.terminal-container {
  height: 400px;
  display: flex;
  flex-direction: column;
}

.terminal-toolbar {
  margin-bottom: 12px;
  display: flex;
  gap: 8px;
}

.terminal-content {
  flex: 1;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  background-color: #1e1e1e;
  color: #ffffff;
  font-family: 'Courier New', monospace;
  font-size: 14px;
  overflow: hidden;
}

.terminal-placeholder {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 100%;
  color: #888;
}

.terminal-output {
  height: 100%;
  padding: 12px;
  overflow-y: auto;
  line-height: 1.4;
}

.terminal-line {
  margin-bottom: 2px;
  white-space: pre-wrap;
  word-break: break-all;
}

.terminal-input-line {
  display: flex;
  align-items: center;
  margin-top: 8px;
}

.terminal-prompt {
  color: #00ff00;
  margin-right: 8px;
}

.terminal-input {
  flex: 1;
  background: transparent;
  border: none;
  outline: none;
  color: #ffffff;
  font-family: 'Courier New', monospace;
  font-size: 14px;
}

.terminal-input:disabled {
  opacity: 0.5;
}
</style>