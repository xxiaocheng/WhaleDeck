<template>
  <div class="dashboard">
    <!-- 状态卡片 -->
    <el-row :gutter="20" class="status-cards">
      <el-col :span="6">
        <el-card class="status-card">
          <div class="card-content">
            <div class="card-icon status-icon">
              <el-icon size="32" :color="getStatusColor(summary.status)">
                <SuccessFilled v-if="summary.status === 'healthy'" />
                <WarningFilled v-else-if="summary.status === 'unhealthy'" />
                <CircleCloseFilled v-else />
              </el-icon>
            </div>
            <div class="card-info">
              <div class="card-title">{{ $t('dashboard.systemStatus') }}</div>
              <div class="card-value">{{ summary.status || $t('dashboard.checking') }}</div>
            </div>
          </div>
        </el-card>
      </el-col>
      
      <el-col :span="6">
        <el-card class="status-card">
          <div class="card-content">
            <div class="card-icon">
              <el-icon size="32" color="#3498db"><FolderOpened /></el-icon>
            </div>
            <div class="card-info">
              <div class="card-title">{{ $t('dashboard.projects') }}</div>
              <div class="card-value">
                {{ summary.projectsRunning || 0 }} / {{ summary.projectsTotal || 0 }}
              </div>
              <div class="card-desc">{{ $t('dashboard.runningTotal') }}</div>
            </div>
          </div>
        </el-card>
      </el-col>
      
      <el-col :span="6">
        <el-card class="status-card">
          <div class="card-content">
            <div class="card-icon">
              <el-icon size="32" color="#2ecc71"><Box /></el-icon>
            </div>
            <div class="card-info">
              <div class="card-title">{{ $t('dashboard.containers') }}</div>
              <div class="card-value">
                {{ summary.containersRunning || 0 }} / {{ summary.containersTotal || 0 }}
              </div>
              <div class="card-desc">{{ $t('dashboard.runningTotal') }}</div>
            </div>
          </div>
        </el-card>
      </el-col>
      
      <el-col :span="6">
        <el-card class="status-card" :class="{ 'clickable': hasUpdatableImages }" @click="handleImageCardClick">
          <div class="card-content">
            <div class="card-icon">
              <el-icon size="32" :color="hasUpdatableImages ? '#f39c12' : '#e67e22'">
                <Files />
                <el-badge v-if="hasUpdatableImages" :value="summary.imagesUpdatable" class="update-badge" />
              </el-icon>
            </div>
            <div class="card-info">
              <div class="card-title">{{ $t('dashboard.images') }}</div>
              <div class="card-value">
                {{ summary.imagesUpdatable || 0 }}/{{ summary.imagesTotal || 0 }}
                <span v-if="hasUpdatableImages" class="update-text">{{ $t('dashboard.updatable') }}</span>
              </div>
              <div class="card-desc">{{ formatBytes(summary.imagesSize || 0) }}</div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 资源监控图表 -->
    <el-row :gutter="20" style="margin-top: 20px;">
      <el-col :span="24">
        <el-card class="chart-card">
          <template #header>
            <div class="chart-header">
              <span>{{ $t('dashboard.resourceMonitor') }}</span>
              <el-tabs v-model="activeTab" @tab-change="handleTabChange">
                <el-tab-pane :label="$t('container.cpu')" name="cpu"></el-tab-pane>
                <el-tab-pane :label="$t('container.memory')" name="memory"></el-tab-pane>
                <el-tab-pane :label="$t('container.network')" name="network"></el-tab-pane>
              </el-tabs>
            </div>
          </template>
          
          <div class="chart-container">
            <v-chart
              class="chart"
              :option="chartOption"
              :loading="chartLoading"
              autoresize
            />
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 快速操作 -->
    <el-row :gutter="20" style="margin-top: 20px;">
      <el-col :span="12">
        <el-card>
          <template #header>
            <span>{{ $t('dashboard.recentContainers') }}</span>
          </template>
            <div v-if="recentContainers.length === 0" class="empty-state">
            <el-empty :description="$t('dashboard.noContainers')" />
          </div>
          <div v-else>
            <div
              v-for="container in recentContainers"
              :key="container.id"
              class="container-item"
            >
              <div class="container-info">
                <div class="container-name">{{ container.name }}</div>
                <div class="container-status">
                  <el-tag
                    :type="container.state === 'running' ? 'success' : 'info'"
                    size="small"
                  >
                    {{ container.state }}
                  </el-tag>
                </div>
              </div>
              <div class="container-actions">
                <el-button
                  v-if="container.state !== 'running'"
                  type="success"
                  size="small"
                  @click="startContainer(container.id)"
                  >
                    {{ $t('dashboard.start') }}
                </el-button>
                <el-button
                  v-else
                  type="warning"
                  size="small"
                  @click="stopContainer(container.id)"
                  >
                    {{ $t('dashboard.stop') }}
                </el-button>
              </div>
            </div>
          </div>
        </el-card>
      </el-col>
      
      <el-col :span="12">
        <el-card>
          <template #header>
            <span>{{ $t('dashboard.recentProjects') }}</span>
          </template>
            <div v-if="recentProjects.length === 0" class="empty-state">
            <el-empty :description="$t('dashboard.noProjects')" />
          </div>
          <div v-else>
            <div
              v-for="project in recentProjects"
              :key="project.name"
              class="project-item"
            >
              <div class="project-info">
                <div class="project-name">{{ project.name }}</div>
                <div class="project-status">
                  <el-tag
                    :type="project.status === 'running' ? 'success' : 'info'"
                    size="small"
                  >
                    {{ project.status }}
                  </el-tag>
                  <span class="project-containers">
                    {{ $t('project.containersRunning', { running: project.runningCount, total: project.containerCount }) }}
                  </span>
                </div>
              </div>
              <div class="project-actions">
                <el-button
                  v-if="project.status !== 'running'"
                  type="success"
                  size="small"
                  @click="startProject(project.name)"
                >
                  {{ $t('dashboard.start') }}
                </el-button>
                <el-button
                  v-else
                  type="warning"
                  size="small"
                  @click="stopProject(project.name)"
                >
                  {{ $t('dashboard.stop') }}
                </el-button>
              </div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { t as $t } from '@/utils/i18n'
import { use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { LineChart } from 'echarts/charts'
import {
  GridComponent,
  TooltipComponent,
  LegendComponent
} from 'echarts/components'
import VChart from 'vue-echarts'
import { useDockerStore } from '../stores/docker.js'
import { statsWebSocket } from '../utils/websocket.js'
import { startContainer as apiStartContainer, stopContainer as apiStopContainer } from '../api/docker.js'
import { startProject as apiStartProject, stopProject as apiStopProject } from '../api/docker.js'
import { ElMessage } from 'element-plus'
import { formatTime as fmtTime } from '../utils/format.js'

// 注册 ECharts 组件
use([
  CanvasRenderer,
  LineChart,
  GridComponent,
  TooltipComponent,
  LegendComponent
])

const dockerStore = useDockerStore()
const router = useRouter()

// 响应式数据
const activeTab = ref('cpu')
const chartLoading = ref(false)
const chartData = ref({
  cpu: [],
  memory: [],
  networkRx: [],
  networkTx: []
})
const timeLabels = ref([])

// 计算属性
const summary = computed(() => dockerStore.summary)

const recentContainers = computed(() => {
  return dockerStore.containers.slice(0, 5)
})

const recentProjects = computed(() => {
  return dockerStore.projects.slice(0, 5)
})

const chartOption = computed(() => {
  const isNetwork = activeTab.value === 'network'
  const unit = isNetwork ? 'MB' : activeTab.value === 'cpu' ? '%' : '%'
  const data = isNetwork ? null : (chartData.value[activeTab.value] || [])

  // 构造 yAxis，内存限定 0-100%，CPU/网络不设置 max
  const yAxis = {
    type: 'value',
    min: 0,
    axisLabel: {
      formatter: (val) => `${val}${unit}`
    }
  }
  if (activeTab.value === 'memory') {
    yAxis.max = 100
  }

  return {
    tooltip: {
      trigger: 'axis',
      formatter: function(params) {
        const time = params[0].axisValue
        if (Array.isArray(params)) {
          const lines = params.map(p => `${p.marker}${p.seriesName}: ${p.value}${unit}`)
          return `${time}<br/>${lines.join('<br/>')}`
        }
        return `${time}`
      }
    },
    xAxis: {
      type: 'category',
      data: timeLabels.value,
      boundaryGap: false
    },
    yAxis,
    series: isNetwork
      ? [
          {
            name: $t('dashboard.rx'),
            type: 'line',
            data: chartData.value.networkRx,
            smooth: true,
            areaStyle: { opacity: 0.15 },
            lineStyle: { color: '#3498db' }
          },
          {
            name: $t('dashboard.tx'),
            type: 'line',
            data: chartData.value.networkTx,
            smooth: true,
            areaStyle: { opacity: 0.15 },
            lineStyle: { color: '#e67e22' }
          }
        ]
      : [
          {
            name: activeTab.value === 'cpu' ? $t('dashboard.cpuUsage') : $t('dashboard.memoryUsage'),
            type: 'line',
            data: data,
            smooth: true,
            areaStyle: { opacity: 0.3 },
            lineStyle: { color: activeTab.value === 'cpu' ? '#3498db' : '#2ecc71' }
          }
        ],
    grid: {
      left: '3%',
      right: '4%',
      bottom: '3%',
      containLabel: true
    }
  }
})

// 方法
const getStatusColor = (status) => {
  switch (status) {
    case 'healthy': return '#2ecc71'
    case 'unhealthy': return '#f39c12'
    default: return '#95a5a6'
  }
}

// 计算是否有可更新的镜像
const hasUpdatableImages = computed(() => {
  return (summary.value.imagesUpdatable || 0) > 0
})

// 处理镜像卡片点击
const handleImageCardClick = () => {
  if (hasUpdatableImages.value) {
    // 跳转到镜像页面
    router.push('/images')
  }
}

const formatBytes = (bytes) => {
  if (!bytes) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i]
}

const handleTabChange = (tabName) => {
  activeTab.value = tabName
}

const startContainer = async (id) => {
  try {
    await apiStartContainer(id)
    ElMessage.success($t('container.startSuccess'))
    await dockerStore.fetchContainers()
    await dockerStore.fetchSummary()
  } catch (error) {
    ElMessage.error($t('common.operationFailed') + ': ' + error.message)
  }
}

const stopContainer = async (id) => {
  try {
    await apiStopContainer(id)
    ElMessage.success($t('container.stopSuccess'))
    await dockerStore.fetchContainers()
    await dockerStore.fetchSummary()
  } catch (error) {
    ElMessage.error($t('common.operationFailed') + ': ' + error.message)
  }
}

const startProject = async (name) => {
  try {
    await apiStartProject(name)
    ElMessage.success($t('project.startSuccess'))
    await dockerStore.fetchProjects()
    await dockerStore.fetchSummary()
  } catch (error) {
    ElMessage.error($t('project.startFailed', { msg: error.message }))
  }
}

const stopProject = async (name) => {
  try {
    await apiStopProject(name)
    ElMessage.success($t('project.stopSuccess'))
    await dockerStore.fetchProjects()
    await dockerStore.fetchSummary()
  } catch (error) {
    ElMessage.error($t('project.stopFailed', { msg: error.message }))
  }
}

const connectWebSocket = () => {
  statsWebSocket.connect('/api/v1/ws/stats')
  
  statsWebSocket.on('message', (data) => {
    // 解析时间戳（后端为 RFC3339），用于时间轴
    const tsStr = data.timestamp || null
    const ts = tsStr ? new Date(tsStr) : new Date()
    const label = fmtTime(ts, { format: { hour: '2-digit', minute: '2-digit', second: '2-digit' } })

    // 更新时间标签
    timeLabels.value.push(label)
    if (timeLabels.value.length > 50) {
      timeLabels.value.shift()
    }
    
    // 映射后端新字段
    // 1) CPU：直接使用总 CPU 百分比
    const cpuPercent = typeof data.cpuPercentTotal === 'number' ? data.cpuPercentTotal : 0
    chartData.value.cpu.push(Number(cpuPercent.toFixed(2)))

    // 2) 内存：used / limit -> 百分比
    const used = typeof data.memUsedTotal === 'number' ? data.memUsedTotal : 0
    const limit = typeof data.memLimitTotal === 'number' ? data.memLimitTotal : 0
    const memPercent = limit > 0 ? (used / limit) * 100 : 0
    chartData.value.memory.push(Number(memPercent.toFixed(2)))

    // 3) 网络：直接显示当前累计上下行流量（MB）
    const rx = typeof data.netRxBytesTotal === 'number' ? data.netRxBytesTotal : 0
    const tx = typeof data.netTxBytesTotal === 'number' ? data.netTxBytesTotal : 0
    const rxMB = rx / (1024 * 1024)
    const txMB = tx / (1024 * 1024)
    chartData.value.networkRx.push(Number(rxMB.toFixed(2)))
    chartData.value.networkTx.push(Number(txMB.toFixed(2)))
    
    // 保持数据长度一致
    Object.keys(chartData.value).forEach(key => {
      if (chartData.value[key].length > 50) {
        chartData.value[key].shift()
      }
    })
    
    dockerStore.updateSystemStats(data)
  })

  statsWebSocket.on('error', (error) => {
    console.error('Stats WebSocket error:', error)
  })

  statsWebSocket.on('close', () => {
    console.log('Stats WebSocket disconnected')
  })
}

// 生命周期
onMounted(async () => {
  // 加载初始数据
  await dockerStore.refresh()
  
  // 连接 WebSocket
  connectWebSocket()
})

onUnmounted(() => {
  // 断开 WebSocket 连接
  statsWebSocket.close()
})
</script>

<style scoped>
.dashboard {
  padding: 0;
}

.status-cards {
  margin-bottom: 20px;
}

.status-card {
  height: 120px;
}

.card-content {
  display: flex;
  align-items: center;
  height: 100%;
}

.card-icon {
  margin-right: 16px;
}

.status-icon {
  width: 48px;
  height: 48px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.card-info {
  flex: 1;
}

.card-title {
  font-size: 14px;
  color: #909399;
  margin-bottom: 4px;
}

.card-value {
  font-size: 24px;
  font-weight: bold;
  color: #303133;
  margin-bottom: 4px;
}

.card-desc {
  font-size: 12px;
  color: #c0c4cc;
}

.chart-card {
  min-height: 400px;
}

.chart-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.chart-container {
  height: 320px;
}

.chart {
  width: 100%;
  height: 100%;
}

.container-item,
.project-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px 0;
  border-bottom: 1px solid #f0f0f0;
}

.container-item:last-child,
.project-item:last-child {
  border-bottom: none;
}

.container-name,
.project-name {
  font-weight: 500;
  color: #303133;
  margin-bottom: 4px;
}

.container-status,
.project-status {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 12px;
  color: #909399;
}

.project-containers {
  margin-left: 8px;
}

.empty-state {
  padding: 20px;
  text-align: center;
}

.el-tabs {
  margin-left: auto;
}

.el-tabs :deep(.el-tabs__header) {
  margin: 0;
}

.el-tabs :deep(.el-tabs__nav-wrap::after) {
  display: none;
}

/* 镜像卡片相关样式 */
.clickable {
  cursor: pointer;
  transition: all 0.3s ease;
}

.clickable:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
}

.update-badge {
  position: absolute;
  top: -5px;
  right: -5px;
}

.update-text {
  font-size: 12px;
  color: #f39c12;
  margin-left: 4px;
}
</style>