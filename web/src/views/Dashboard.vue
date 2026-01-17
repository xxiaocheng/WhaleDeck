<template>
  <div class="dashboard p-0 text-apple-text">
    <!-- Status Cards: Grid Layout -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-6">
      <!-- System Status -->
      <div class="bg-white rounded-xl shadow-apple-sm p-6 flex items-center transition-all hover:shadow-apple-md">
        <div class="w-12 h-12 rounded-full flex items-center justify-center mr-4" :class="statusBgClass">
          <component :is="statusIcon" :size="24" :class="statusTextClass" />
        </div>
        <div>
          <div class="text-sm text-gray-500 font-medium mb-1">{{ $t('dashboard.systemStatus') }}</div>
          <div class="text-2xl font-semibold tracking-tight">{{ summary.status || $t('dashboard.checking') }}</div>
        </div>
      </div>

      <!-- Projects -->
      <div class="bg-white rounded-xl shadow-apple-sm p-6 flex items-center transition-all hover:shadow-apple-md">
        <div class="w-12 h-12 rounded-full bg-blue-50 flex items-center justify-center mr-4">
          <FolderOpen :size="24" class="text-apple-blue" />
        </div>
        <div>
          <div class="text-sm text-gray-500 font-medium mb-1">{{ $t('dashboard.projects') }}</div>
          <div class="text-2xl font-semibold tracking-tight">
            {{ summary.projectsRunning || 0 }} <span class="text-gray-400 text-lg">/ {{ summary.projectsTotal || 0 }}</span>
          </div>
          <div class="text-xs text-gray-400 mt-0.5">{{ $t('dashboard.runningTotal') }}</div>
        </div>
      </div>

      <!-- Containers -->
      <div class="bg-white rounded-xl shadow-apple-sm p-6 flex items-center transition-all hover:shadow-apple-md">
        <div class="w-12 h-12 rounded-full bg-green-50 flex items-center justify-center mr-4">
          <Box :size="24" class="text-green-500" />
        </div>
        <div>
          <div class="text-sm text-gray-500 font-medium mb-1">{{ $t('dashboard.containers') }}</div>
          <div class="text-2xl font-semibold tracking-tight">
            {{ summary.containersRunning || 0 }} <span class="text-gray-400 text-lg">/ {{ summary.containersTotal || 0 }}</span>
          </div>
          <div class="text-xs text-gray-400 mt-0.5">{{ $t('dashboard.runningTotal') }}</div>
        </div>
      </div>

      <!-- Images -->
      <div 
        class="bg-white rounded-xl shadow-apple-sm p-6 flex items-center transition-all hover:shadow-apple-md cursor-pointer group"
        @click="handleImageCardClick"
      >
        <div class="w-12 h-12 rounded-full flex items-center justify-center mr-4 relative" :class="hasUpdatableImages ? 'bg-orange-50' : 'bg-gray-50'">
          <Files :size="24" :class="hasUpdatableImages ? 'text-orange-500' : 'text-gray-500'" />
          <span v-if="hasUpdatableImages" class="absolute top-0 right-0 w-3 h-3 bg-red-500 border-2 border-white rounded-full"></span>
        </div>
        <div>
          <div class="text-sm text-gray-500 font-medium mb-1">{{ $t('dashboard.images') }}</div>
          <div class="text-2xl font-semibold tracking-tight">
            {{ summary.imagesUpdatable || 0 }} <span class="text-gray-400 text-lg">/ {{ summary.imagesTotal || 0 }}</span>
          </div>
          <div class="text-xs text-gray-400 mt-0.5" v-if="!hasUpdatableImages">{{ formatBytes(summary.imagesSize || 0) }}</div>
          <div class="text-xs text-orange-500 mt-0.5 font-medium" v-else>{{ $t('dashboard.updatable') }}</div>
        </div>
        <ChevronRight v-if="hasUpdatableImages" :size="16" class="ml-auto text-gray-300 group-hover:text-gray-500 transition-colors" />
      </div>
    </div>

    <!-- Charts -->
    <div class="bg-white rounded-xl shadow-apple-sm p-6 mb-6">
      <div class="flex items-center justify-between mb-6">
        <h3 class="text-lg font-semibold text-apple-text">{{ $t('dashboard.resourceMonitor') }}</h3>
        
        <!-- Custom Tabs -->
        <div class="bg-gray-100/80 p-1 rounded-lg flex text-sm">
          <button 
            v-for="tab in ['cpu', 'memory', 'network']" 
            :key="tab"
            @click="activeTab = tab"
            class="px-4 py-1.5 rounded-md font-medium transition-all duration-200"
            :class="activeTab === tab ? 'bg-white text-apple-text shadow-sm' : 'text-gray-500 hover:text-gray-700'"
          >
            {{ $t(`container.${tab}`) }}
          </button>
        </div>
      </div>
      
      <div class="h-80 w-full">
        <v-chart
          class="chart"
          :option="chartOption"
          :loading="chartLoading"
          autoresize
        />
      </div>
    </div>

    <!-- Quick Actions / Lists -->
    <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
      
      <!-- Recent Containers -->
      <div class="bg-white rounded-xl shadow-apple-sm flex flex-col">
        <div class="p-4 border-b border-gray-100 font-semibold text-apple-text flex items-center gap-2">
          <Box :size="18" class="text-gray-400" />
          {{ $t('dashboard.recentContainers') }}
        </div>
        <div class="p-0">
          <div v-if="recentContainers.length === 0" class="p-8 text-center text-gray-400">
            <Inbox :size="48" class="mx-auto mb-2 opacity-20" />
            <p>{{ $t('dashboard.noContainers') }}</p>
          </div>
          <div v-else>
            <div
              v-for="container in recentContainers"
              :key="container.id"
              class="flex items-center justify-between p-4 border-b border-gray-50 last:border-0 hover:bg-gray-50 transition-colors"
            >
              <div class="flex items-center gap-3">
                <div class="w-2 h-2 rounded-full" :class="container.state === 'running' ? 'bg-green-500' : 'bg-gray-300'"></div>
                <div>
                  <div class="font-medium text-sm text-apple-text">{{ container.name }}</div>
                  <div class="text-xs text-gray-400 capitalize">{{ container.state }}</div>
                </div>
              </div>
              <div>
                <button
                  v-if="container.state !== 'running'"
                  @click="startContainer(container.id)"
                  class="px-3 py-1 bg-green-50 text-green-600 rounded-lg text-xs font-semibold hover:bg-green-100 transition-colors"
                >
                  {{ $t('dashboard.start') }}
                </button>
                <button
                  v-else
                  @click="stopContainer(container.id)"
                  class="px-3 py-1 bg-orange-50 text-orange-600 rounded-lg text-xs font-semibold hover:bg-orange-100 transition-colors"
                >
                  {{ $t('dashboard.stop') }}
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Recent Projects -->
      <div class="bg-white rounded-xl shadow-apple-sm flex flex-col">
        <div class="p-4 border-b border-gray-100 font-semibold text-apple-text flex items-center gap-2">
           <FolderOpen :size="18" class="text-gray-400" />
           {{ $t('dashboard.recentProjects') }}
        </div>
        <div class="p-0">
          <div v-if="recentProjects.length === 0" class="p-8 text-center text-gray-400">
             <Inbox :size="48" class="mx-auto mb-2 opacity-20" />
             <p>{{ $t('dashboard.noProjects') }}</p>
          </div>
          <div v-else>
            <div
              v-for="project in recentProjects"
              :key="project.name"
              class="flex items-center justify-between p-4 border-b border-gray-50 last:border-0 hover:bg-gray-50 transition-colors"
            >
              <div class="flex items-center gap-3">
                <div class="w-2 h-2 rounded-full" :class="project.status === 'running' ? 'bg-green-500' : 'bg-gray-300'"></div>
                <div>
                  <div class="font-medium text-sm text-apple-text">{{ project.name }}</div>
                  <div class="text-xs text-gray-400">
                    {{ $t('project.containersRunning', { running: project.runningCount, total: project.containerCount }) }}
                  </div>
                </div>
              </div>
              <div>
                <button
                  v-if="project.status !== 'running'"
                  @click="startProject(project.name)"
                   class="px-3 py-1 bg-green-50 text-green-600 rounded-lg text-xs font-semibold hover:bg-green-100 transition-colors"
                >
                   {{ $t('dashboard.start') }}
                </button>
                <button
                  v-else
                  @click="stopProject(project.name)"
                   class="px-3 py-1 bg-orange-50 text-orange-600 rounded-lg text-xs font-semibold hover:bg-orange-100 transition-colors"
                >
                   {{ $t('dashboard.stop') }}
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>

    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { t as $t } from '@/utils/i18n'
import { use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { LineChart } from 'echarts/charts'
import { GridComponent, TooltipComponent, LegendComponent } from 'echarts/components'
import VChart from 'vue-echarts'
import { useDockerStore } from '../stores/docker.js'
import { statsWebSocket } from '../utils/websocket.js'
import { startContainer as apiStartContainer, stopContainer as apiStopContainer } from '../api/docker.js'
import { startProject as apiStartProject, stopProject as apiStopProject } from '../api/docker.js'
import { ElMessage } from 'element-plus'
import { formatTime as fmtTime } from '../utils/format.js'
import { 
  CheckCircle2, 
  AlertTriangle, 
  XCircle, 
  FolderOpen, 
  Box, 
  Files, 
  ChevronRight,
  Inbox
} from 'lucide-vue-next'

use([CanvasRenderer, LineChart, GridComponent, TooltipComponent, LegendComponent])

const dockerStore = useDockerStore()
const router = useRouter()

const activeTab = ref('cpu')
const chartLoading = ref(false)
const chartData = ref({ cpu: [], memory: [], networkRx: [], networkTx: [] })
const timeLabels = ref([])

const summary = computed(() => dockerStore.summary)
const recentContainers = computed(() => dockerStore.containers.slice(0, 5))
const recentProjects = computed(() => dockerStore.projects.slice(0, 5))
const hasUpdatableImages = computed(() => (summary.value.imagesUpdatable || 0) > 0)

// Helper for Status Icon
const statusIcon = computed(() => {
  switch (summary.value.status) {
    case 'healthy': return CheckCircle2
    case 'unhealthy': return AlertTriangle
    default: return XCircle
  }
})

const statusBgClass = computed(() => {
  switch (summary.value.status) {
    case 'healthy': return 'bg-green-100'
    case 'unhealthy': return 'bg-orange-100'
    default: return 'bg-red-100'
  }
})

const statusTextClass = computed(() => {
  switch (summary.value.status) {
    case 'healthy': return 'text-green-600'
    case 'unhealthy': return 'text-orange-600'
    default: return 'text-red-600'
  }
})

const chartOption = computed(() => {
  const isNetwork = activeTab.value === 'network'
  const unit = isNetwork ? 'MB' : '%'
  const data = isNetwork ? null : (chartData.value[activeTab.value] || [])
  const color = activeTab.value === 'cpu' ? '#007AFF' : '#34C759' // Apple Blue / Green

  return {
    tooltip: {
      trigger: 'axis',
      backgroundColor: 'rgba(255, 255, 255, 0.9)',
      borderColor: 'rgba(0,0,0,0.05)',
      textStyle: { color: '#1D1D1F' },
      formatter: (params) => {
        const time = params[0].axisValue
        let res = `<div class="font-semibold mb-1">${time}</div>`
        params.forEach(p => {
          res += `<div class="flex items-center gap-2 text-sm"><span class="w-2 h-2 rounded-full" style="background:${p.color}"></span>${p.seriesName}: ${p.value}${unit}</div>`
        })
        return res
      }
    },
    grid: { left: '3%', right: '4%', bottom: '3%', top: '15%', containLabel: true },
    xAxis: {
      type: 'category',
      data: timeLabels.value,
      boundaryGap: false,
      axisLine: { show: false },
      axisTick: { show: false },
      axisLabel: { color: '#86868B', fontSize: 11 }
    },
    yAxis: {
      type: 'value',
      min: 0,
      max: activeTab.value === 'memory' ? 100 : null,
      splitLine: { lineStyle: { type: 'dashed', color: '#E5E5EA' } },
      axisLabel: { color: '#86868B', fontSize: 11, formatter: `{value}${unit}` }
    },
    series: isNetwork
      ? [
          {
            name: $t('dashboard.rx'),
            type: 'line',
            data: chartData.value.networkRx,
            smooth: 0.3,
            showSymbol: false,
            lineStyle: { width: 2, color: '#007AFF' },
            areaStyle: { color: {
              type: 'linear', x: 0, y: 0, x2: 0, y2: 1,
              colorStops: [{ offset: 0, color: 'rgba(0,122,255,0.2)' }, { offset: 1, color: 'rgba(0,122,255,0)' }]
            }}
          },
          {
            name: $t('dashboard.tx'),
            type: 'line',
            data: chartData.value.networkTx,
            smooth: 0.3,
            showSymbol: false,
            lineStyle: { width: 2, color: '#FF9500' },
            areaStyle: { opacity: 0 }
          }
        ]
      : [
          {
            name: activeTab.value === 'cpu' ? $t('dashboard.cpuUsage') : $t('dashboard.memoryUsage'),
            type: 'line',
            data: data,
            smooth: 0.3,
            showSymbol: false,
            lineStyle: { width: 2, color: color },
            areaStyle: { 
              color: {
                type: 'linear', x: 0, y: 0, x2: 0, y2: 1,
                colorStops: [{ offset: 0, color: activeTab.value === 'cpu' ? 'rgba(0,122,255,0.25)' : 'rgba(52,199,89,0.25)' }, { offset: 1, color: 'rgba(0,0,0,0)' }]
              }
            }
          }
        ]
  }
})

const handleImageCardClick = () => hasUpdatableImages.value && router.push('/images')

const formatBytes = (bytes) => {
  if (!bytes) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i]
}

const startContainer = async (id) => {
  try {
    await apiStartContainer(id)
    ElMessage.success($t('container.startSuccess'))
    await dockerStore.refresh()
  } catch (error) { ElMessage.error(error.message) }
}
const stopContainer = async (id) => {
  try {
    await apiStopContainer(id)
    ElMessage.success($t('container.stopSuccess'))
    await dockerStore.refresh()
  } catch (error) { ElMessage.error(error.message) }
}
const startProject = async (name) => {
  try {
    await apiStartProject(name)
    ElMessage.success($t('project.startSuccess'))
    await dockerStore.refresh()
  } catch (error) { ElMessage.error(error.message) }
}
const stopProject = async (name) => {
  try {
    await apiStopProject(name)
    ElMessage.success($t('project.stopSuccess'))
    await dockerStore.refresh()
  } catch (error) { ElMessage.error(error.message) }
}

const connectWebSocket = () => {
  statsWebSocket.connect('/api/v1/ws/stats')
  statsWebSocket.on('message', (data) => {
    const ts = data.timestamp ? new Date(data.timestamp) : new Date()
    const label = fmtTime(ts, { format: { hour: '2-digit', minute: '2-digit', second: '2-digit' } })
    timeLabels.value.push(label)
    if (timeLabels.value.length > 50) timeLabels.value.shift()
    
    chartData.value.cpu.push(Number(data.cpuPercentTotal?.toFixed(2) || 0))
    const memPercent = (data.memLimitTotal > 0) ? (data.memUsedTotal / data.memLimitTotal) * 100 : 0
    chartData.value.memory.push(Number(memPercent.toFixed(2)))
    chartData.value.networkRx.push(Number((data.netRxBytesTotal / 1048576).toFixed(2)))
    chartData.value.networkTx.push(Number((data.netTxBytesTotal / 1048576).toFixed(2)))
    
    Object.keys(chartData.value).forEach(key => { if (chartData.value[key].length > 50) chartData.value[key].shift() })
    dockerStore.updateSystemStats(data)
  })
}

onMounted(async () => {
  await dockerStore.refresh()
  connectWebSocket()
})
onUnmounted(() => statsWebSocket.close())
</script>

<style scoped>
.dashboard {
  /* Clean */
}
</style>