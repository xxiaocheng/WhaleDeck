<template>
  <div class="containers">
    <!-- 操作栏 -->
    <div class="toolbar flex items-center justify-between mb-6">
      <div class="flex gap-3">
        <el-button type="primary" class="!rounded-lg !h-10" @click="openCreateDialog">
          <Plus :size="18" class="mr-2" />
          {{ $t('container.create') }}
        </el-button>
        <el-button class="!rounded-lg !h-10" @click="refreshContainers" :loading="loading">
          <RefreshCw :size="16" class="mr-2" :class="{'animate-spin': loading}" />
          {{ $t('common.refresh') }}
        </el-button>
      </div>
    </div>

    <!-- 容器列表 -->
    <el-card shadow="never" class="!border-gray-100 !rounded-xl overflow-hidden shadow-apple-sm">
      <el-table 
        :data="containers" 
        v-loading="loading" 
        style="width: 100%" 
        @selection-change="handleSelectionChange"
        :header-cell-style="{ background: '#F5F5F7', color: '#86868B', fontWeight: '600' }"
      >
        <el-table-column type="selection" width="55" />

        <el-table-column :label="$t('common.status')" width="80" align="center">
          <template #default="scope">
            <el-tooltip :content="scope.row.status" placement="top">
              <div class="flex items-center justify-center">
                <div class="w-3 h-3 rounded-full border border-white shadow-sm" :class="{
                  'bg-green-500': scope.row.state === 'running',
                  'bg-gray-400': scope.row.state === 'exited',
                  'bg-yellow-500': scope.row.state === 'paused'
                }"></div>
              </div>
            </el-tooltip>
          </template>
        </el-table-column>
        <el-table-column :label="$t('container.id')" prop="id" min-width="120" >
          <template #default="scope">
            <span class="font-mono text-xs text-gray-400 select-all">{{ scope.row.id.substring(0, 12) }}</span>
          </template>
        </el-table-column>


        <el-table-column :label="$t('container.name')" prop="name" min-width="180">
          <template #default="scope">
            <button class="text-apple-text hover:text-apple-blue font-medium transition-colors text-left" @click="showContainerDetails(scope.row)">
              {{ scope.row.name }}
            </button>
          </template>
        </el-table-column>

        <el-table-column :label="$t('image.name')" prop="image" min-width="200" show-overflow-tooltip>
           <template #default="scope">
             <span class="text-gray-600">{{ scope.row.image }}</span>
           </template>
        </el-table-column>
        <el-table-column :label="$t('common.status')" prop="status" min-width="180" show-overflow-tooltip>
             <template #default="scope">
             <span class="text-gray-500 text-sm">{{ scope.row.status }}</span>
           </template>
        </el-table-column>

        <el-table-column :label="$t('common.createdAt')" width="180">
          <template #default="scope">
            <span class="text-gray-400 text-sm">{{ formatTime(scope.row.created) }}</span>
          </template>
        </el-table-column>

        <el-table-column :label="$t('common.ports')" min-width="160">
          <template #default="scope">
            <div v-if="scope.row.ports && scope.row.ports.length > 0" class="flex flex-wrap gap-1">
              <el-tag v-for="port in scope.row.ports.slice(0, 2)" :key="port.containerPort" size="small"
                class="!rounded-md !border-gray-200 !bg-gray-50 !text-gray-600 mono-tag" effect="plain">
                {{ port.hostIp === '0.0.0.0' ? '' : port.hostIp + ':' }}{{ port.hostPort }}:{{ port.containerPort }}
              </el-tag>
              <el-tooltip v-if="scope.row.ports.length > 2"
                :content="scope.row.ports.slice(2).map(p => `${p.hostPort}:${p.containerPort}`).join(', ')">
                <el-tag size="small" class="!rounded-md !bg-gray-50" type="info">+{{ scope.row.ports.length - 2 }}</el-tag>
              </el-tooltip>
            </div>
            <span v-else class="text-gray-300">-</span>
          </template>
        </el-table-column>

        <el-table-column :label="$t('common.actions')" width="200" fixed="right">
          <template #default="scope">
            <div class="flex items-center gap-2">
              <el-tooltip :content="$t('container.start')" :enterable="false" v-if="scope.row.state !== 'running'">
                <el-button type="success" size="small" class="!rounded-lg !w-8 !h-8 !p-0"
                  @click="startContainer(scope.row)">
                  <Play :size="14" fill="currentColor" class="translate-x-0.5" />
                </el-button>
              </el-tooltip>
              
              <el-tooltip :content="$t('container.stop')" :enterable="false" v-if="scope.row.state === 'running'">
                <el-button type="warning" size="small" class="!rounded-lg !w-8 !h-8 !p-0"
                  @click="stopContainer(scope.row)">
                  <Square :size="12" fill="currentColor" />
                </el-button>
              </el-tooltip>
              
              <el-tooltip :content="$t('container.restart')" :enterable="false">
                <el-button type="info" size="small" class="!rounded-lg !w-8 !h-8 !p-0" @click="restartContainer(scope.row)">
                  <RotateCw :size="14" />
                </el-button>
              </el-tooltip>
              
              <el-tooltip :content="$t('container.delete')" :enterable="false">
                <el-button type="danger" size="small" class="!rounded-lg !w-8 !h-8 !p-0" @click="deleteContainer(scope.row)">
                  <Trash2 :size="14" />
                </el-button>
              </el-tooltip>
            </div>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- 创建容器对话框 -->
    <el-dialog v-model="showCreateDialog" :title="$t('container.create')" width="600px" @close="resetCreateForm">
      <el-form ref="createFormRef" :model="createForm" :rules="createRules" label-width="100px">
        <el-form-item :label="$t('container.name')" prop="name">
          <el-input v-model="createForm.name" :placeholder="$t('container.name')" />
        </el-form-item>

        <el-form-item :label="$t('image.name')" prop="image">
          <el-select v-model="createForm.image" :placeholder="$t('image.name')" style="width: 100%" filterable>
            <el-option v-for="image in availableImages" :key="image.id" :label="image.label" :value="image.value" />
          </el-select>
        </el-form-item>

        <el-form-item :label="$t('common.ports')">
          <div class="port-mappings">
            <div v-for="(port, index) in createForm.ports" :key="index" class="port-mapping">
              <el-input v-model="port.host" :placeholder="$t('form.hostPort')" style="width: 120px;" />
              <span class="port-separator">:</span>
              <el-input v-model="port.container" :placeholder="$t('form.containerPort')" style="width: 120px;" />
              <el-button type="danger" size="small" @click="removePortMapping(index)"
                :disabled="createForm.ports.length === 1">
                {{ $t('common.delete') }}
              </el-button>
            </div>
            <el-button type="text" @click="addPortMapping">
              <Plus :size="14" class="mr-1" />
              {{ $t('form.addPortMapping') }}
            </el-button>
          </div>
        </el-form-item>

        <el-form-item :label="$t('form.envVars')">
          <div class="env-variables">
            <div v-for="(env, index) in createForm.environment" :key="index" class="env-variable">
              <el-input v-model="env.key" :placeholder="$t('form.key')" style="width: 150px;" />
              <span>=</span>
              <el-input v-model="env.value" :placeholder="$t('form.value')" style="width: 200px;" />
              <el-button type="danger" size="small" @click="removeEnvVariable(index)">{{ $t('common.delete') }}</el-button>
            </div>
            <el-button type="text" @click="addEnvVariable">
              <Plus :size="14" class="mr-1" />
              {{ $t('form.addEnvVar') }}
            </el-button>
          </div>
        </el-form-item>
        <!-- 挂载卷（多个），格式：/host/path:/container/path[:ro] -->
        <el-form-item :label="$t('common.volumes')">
          <div class="volumes">
            <div v-for="(v, idx) in createForm.volumes" :key="idx" class="volume-item">
              <el-input v-model="createForm.volumes[idx]" placeholder="/data:/var/www[:ro]" style="width: 360px;" />
              <el-button type="danger" size="small" class="ml-2" @click="removeVolume(idx)"
                :disabled="createForm.volumes.length === 1">{{ $t('common.delete') }}</el-button>
            </div>
            <el-button type="text" @click="addVolume">
              <Plus :size="14" class="mr-1" />
              {{ $t('common.volumes') }}
            </el-button>
          </div>
        </el-form-item>

        <!-- 执行命令 -->
        <el-form-item :label="$t('common.command')">
          <el-input v-model="createForm.command" :placeholder="$t('container.shellPlaceholder')" clearable />
        </el-form-item>

        <!-- 工作目录
        <el-form-item label="工作目录">
          <el-input v-model="createForm.workingDir" placeholder="/app" clearable />
        </el-form-item> -->

        <el-form-item :label="$t('form.restartPolicy')">
          <el-select v-model="createForm.restartPolicy">
            <el-option :label="$t('container.restartAlways')" value="always" />
            <el-option :label="$t('container.restartNo')" value="no" />
            <el-option :label="$t('container.restartUnlessStopped')" value="unless-stopped" />
            <el-option :label="$t('container.restartOnFailure')" value="on-failure" />
          </el-select>
        </el-form-item>
        <el-form-item :label="$t('form.runNow')">
          <el-switch v-model="createForm.runNow" />
        </el-form-item>
      </el-form>



      <template #footer>
        <el-button @click="showCreateDialog = false">{{ $t('common.cancel') }}</el-button>
        <el-button type="primary" @click="createContainer" :loading="creating">
          {{ $t('common.ok') }}
        </el-button>
      </template>
    </el-dialog>

    <!-- 容器详情对话框 -->
    <el-dialog v-model="showDetailsDialog" :title="$t('container.details') + ' - ' + (selectedContainer?.name || '')" width="800px"
      @close="cleanupOnClose">
      <el-tabs v-model="activeDetailsTab">
        <el-tab-pane :label="$t('common.info')" name="info">
          <div v-if="containerDetails" class="container-details">
            <el-row :gutter="20">
              <el-col :span="24">
                <el-card :header="$t('common.info')" class="detail-card">
                  <el-descriptions :column="2" border>
                    <el-descriptions-item :label="$t('container.id')">
                      <el-text type="primary" class="container-id">{{ containerDetails.id?.substring(0, 12) }}</el-text>
                    </el-descriptions-item>
                    <el-descriptions-item :label="$t('container.name')">
                      {{ containerDetails.name?.replace(/^\//, '') }}
                    </el-descriptions-item>
                    <el-descriptions-item :label="$t('image.name')">
                      {{ containerDetails.config?.Image }}
                    </el-descriptions-item>
                    <el-descriptions-item :label="$t('common.status')">
                      <el-tag >
                        {{ containerDetails.status }}
                      </el-tag>
                    </el-descriptions-item>
                    <el-descriptions-item :label="$t('common.createdAt')" :span="2">
                      {{ formatTime(containerDetails.created) }}
                    </el-descriptions-item>
                    <el-descriptions-item :label="$t('container.restartPolicy')" :span="2">
                      {{ containerDetails.hostConfig?.RestartPolicy?.Name || 'no' }}
                    </el-descriptions-item>
                    <el-descriptions-item :label="$t('container.startedAt')" :span="2" v-if="containerDetails.state?.StartedAt">
                      {{ formatTime(containerDetails.state.StartedAt) }}
                    </el-descriptions-item>
                  </el-descriptions>
                </el-card>
              </el-col>
            </el-row>

            <el-row :gutter="20" style="margin-top: 20px;">
              <el-col :span="12">
                <el-card :header="$t('container.networkInfo')" class="detail-card">
                  <el-descriptions :column="1" border>
                    <el-descriptions-item :label="$t('container.networkMode')">
                      {{ containerDetails.hostConfig?.NetworkMode }}
                    </el-descriptions-item>
                    <el-descriptions-item :label="$t('container.ipAddress')" v-if="containerDetails.networkSettings?.IPAddress">
                      {{ containerDetails.networkSettings.IPAddress }}/{{ containerDetails.networkSettings.IPPrefixLen }}
                    </el-descriptions-item>
                  </el-descriptions>
                </el-card>
              </el-col>
            </el-row>

            <el-row :gutter="20" style="margin-top: 20px;">
              <el-col :span="24">
                <el-card :header="$t('container.command')" class="detail-card">
                  <el-descriptions :column="1" border>
                    <el-descriptions-item :label="$t('container.entrypoint')" v-if="containerDetails.config?.Entrypoint?.length">
                      <el-tag v-for="(entry, index) in containerDetails.config.Entrypoint" :key="index" size="small" style="margin-right: 4px;">
                        {{ entry }}
                      </el-tag>
                    </el-descriptions-item>
                    <el-descriptions-item :label="$t('common.command')" v-if="containerDetails.config?.Cmd?.length">
                      <el-tag v-for="(cmd, index) in containerDetails.config.Cmd" :key="index" size="small" style="margin-right: 4px;">
                        {{ cmd }}
                      </el-tag>
                    </el-descriptions-item>
                    <el-descriptions-item :label="$t('container.workingDir')" v-if="containerDetails.config?.WorkingDir">
                      {{ containerDetails.config.WorkingDir }}
                    </el-descriptions-item>
                  </el-descriptions>
                </el-card>
              </el-col>
            </el-row>

            <el-row :gutter="20" style="margin-top: 20px;">
              <el-col :span="24">
                <el-card :header="$t('common.ports')" class="detail-card">
                  <div v-if="containerDetails.ports.length > 0" class="ports-list">
                    <div 
                      v-for="(p, idx) in containerDetails.ports" 
                      :key="idx"
                      class="port-item"
                    >
                      <el-tag size="small" type="primary">
                        {{ (p.hostIp || '0.0.0.0') + ':' + p.hostPort }}/{{ p.protocol }} → {{ p.containerPort }}
                      </el-tag>
                    </div>
                  </div>
                  <div v-else class="no-data">
                    {{ $t('container.noPorts') }}
                  </div>
                </el-card>
              </el-col>
            </el-row>

            <el-row :gutter="20" style="margin-top: 20px;">
              <el-col :span="24">
                <el-card :header="$t('form.envVars')" class="detail-card">
                  <div v-if="containerDetails.config?.Env?.length" class="env-list">
                    <div 
                      v-for="(env, index) in containerDetails.config.Env" 
                      :key="index" 
                      class="env-item"
                    >
                      <el-tooltip :content="env" placement="top" effect="dark">
                        <el-tag size="small" type="info" class="env-tag">
                          <span class="env-key">{{ env.split('=')[0] }}</span>
                          <span class="env-separator">=</span>
                          <span class="env-value">{{ env.split('=').slice(1).join('=') }}</span>
                        </el-tag>
                      </el-tooltip>
                    </div>
                  </div>
                  <div v-else class="no-data">
                    {{ $t('container.noEnvVars') }}
                  </div>
                </el-card>
              </el-col>
            </el-row>

            <el-row :gutter="20" style="margin-top: 20px;">
              <el-col :span="24">
                <el-card :header="$t('common.volumes')" class="detail-card">
                  <div v-if="containerDetails.mounts?.length" class="volumes-list">
                    <div 
                      v-for="(mount, index) in containerDetails.mounts" 
                      :key="index" 
                      class="volume-item"
                    >
                      <el-tag size="small" type="warning" class="volume-tag">
                        <span class="volume-source">{{ mount.Source }}</span>
                        <span class="volume-separator">:</span>
                        <span class="volume-destination">{{ mount.Destination }}</span>
                        <span class="volume-mode">:{{ mount.RW ? 'rw' : 'ro' }}</span>
                      </el-tag>
                    </div>
                  </div>
                  <div v-else class="no-data">
                    {{ $t('container.noVolumes') }}
                  </div>
                </el-card>
              </el-col>
            </el-row>
          </div>
          <div v-else-if="selectedContainer" class="loading-container">
            <el-skeleton :rows="4" animated />
            <div class="loading-text">{{ $t('container.loadingDetails') }}</div>
          </div>
        </el-tab-pane>

        <el-tab-pane :label="$t('container.logs')" name="logs">
          <div class="logs-container">
            <div class="logs-toolbar">
              <el-button size="small" @click="refreshLogs">
                <RefreshCw :size="14" class="mr-2" />
                {{ $t('common.refresh') }}
              </el-button>
              <el-button size="small" @click="toggleFollowLogs" :type="followingLogs ? 'danger' : 'success'">
                <component :is="followingLogs ? CirclePause : CirclePlay" :size="14" class="mr-2" />
                {{ followingLogs ? $t('container.stopFollow') : $t('container.follow') }}
              </el-button>
              <el-button size="small" @click="clearLogs">
                <Trash :size="14" class="mr-2" />
                {{ $t('container.clear') }}
              </el-button>
              <!-- 下拉选择出发refreshLogs -->
              <el-select v-model="logTail" size="small" style="width: 100px;" @change="refreshLogs">
                <el-option :label="'10' + $t('common.lines')" value="10" />
                <el-option :label="'50' + $t('common.lines')" value="50" />
                <el-option :label="'100' + $t('common.lines')" value="100" />
                <el-option :label="'200' + $t('common.lines')" value="200" />
                <el-option :label="'500' + $t('common.lines')" value="500" />
                <el-option :label="$t('common.all')" value="all" />
              </el-select>
            </div>
            <div class="logs-content" ref="logsContainer">
              <pre v-if="containerLogs" class="logs-text">{{ containerLogs }}</pre>
              <div v-else class="no-logs">{{ $t('container.noLogs') }}</div>
            </div>
          </div>
        </el-tab-pane>

        <el-tab-pane :label="$t('container.stats')" name="stats">
          <div class="stats-container" v-show="activeDetailsTab === 'stats'">
            <el-row :gutter="20">
              <el-col :span="12">
                <el-card>
                  <div class="stat-header">
                    <div class="stat-label">{{ $t('dashboard.cpuUsage') }}</div>
                    <div class="stat-value">{{ containerStats.cpu?.toFixed(2) || 0 }}%</div>
                  </div>
                  <v-chart v-if="activeDetailsTab === 'stats'" class="stat-chart" :option="cpuChartOption" autoresize />
                </el-card>
              </el-col>
              <el-col :span="12">
                <el-card>
                  <div class="stat-header">
                    <div class="stat-label">{{ $t('dashboard.memoryUsage') }}</div>
                    <div class="stat-value">{{ formatBytes(containerStats.memory) }}</div>
                  </div>
                  <v-chart v-if="activeDetailsTab === 'stats'" class="stat-chart" :option="memChartOption" autoresize />
                </el-card>
              </el-col>
            </el-row>
          </div>
        </el-tab-pane>

        <el-tab-pane :label="$t('container.terminal')" name="terminal" v-if="selectedContainer?.state === 'running'">
          <div class="terminal-container">
            <div class="terminal-toolbar">
              <el-input v-model="terminalShell" size="small" :placeholder="$t('container.shellPlaceholder')" clearable :disabled="terminalConnected" style="width: 260px;" />
              <el-button size="small" @click="connectTerminal" :disabled="terminalConnected">
                <Plug :size="14" class="mr-2" />
                {{ terminalConnected ? $t('container.connected') : $t('container.connect') }}
              </el-button>
              <el-button size="small" @click="disconnectTerminal" :disabled="!terminalConnected">
                <X :size="14" class="mr-2" />
                {{ $t('container.disconnect') }}
              </el-button>
              <el-button size="small" @click="clearTerminal">
                <Trash :size="14" class="mr-2" />
                {{ $t('container.clear') }}
              </el-button>
            </div>
            <div class="terminal-content" ref="terminalContainer"></div>
          </div>
        </el-tab-pane>
      </el-tabs>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, nextTick, watch, onBeforeUnmount } from 'vue'
import { useRoute } from 'vue-router'
import { formatTime as fmtTime } from '../utils/format.js'
// xterm 终端
import { Terminal } from 'xterm'
import { FitAddon } from '@xterm/addon-fit'
import { WebLinksAddon } from '@xterm/addon-web-links'
import { Unicode11Addon } from '@xterm/addon-unicode11'
import 'xterm/css/xterm.css'
// 图表依赖
import * as echarts from 'echarts/core'
import { LineChart } from 'echarts/charts'
import { GridComponent, TooltipComponent, LegendComponent, DatasetComponent, DataZoomComponent } from 'echarts/components'
import { CanvasRenderer } from 'echarts/renderers'
import VChart from 'vue-echarts'
// 注册全局/局部组件

echarts.use([LineChart, GridComponent, TooltipComponent, LegendComponent, DatasetComponent, DataZoomComponent, CanvasRenderer])
import { useDockerStore } from '../stores/docker.js'
import {
  startContainer as apiStartContainer,
  stopContainer as apiStopContainer,
  restartContainer as apiRestartContainer,
  deleteContainer as apiDeleteContainer,
  createContainer as apiCreateContainer,
  getContainer,
  getContainerLogs,
  streamContainerLogs,
  getContainerStats,
  getImages,
  getImageInspect
} from '../api/docker.js'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, RefreshCw, Play, Square, RotateCw, Trash2, Plug, X, Trash, CirclePlay, CirclePause } from 'lucide-vue-next'
import { t as $t } from '@/utils/i18n'

const dockerStore = useDockerStore()

// 响应式数据
const loading = ref(false)
const creating = ref(false)
const showCreateDialog = ref(false)
const availableImages = ref([])
const showDetailsDialog = ref(false)
const activeDetailsTab = ref('info')
const selectedContainers = ref([])
const selectedContainer = ref(null)
const containerDetails = ref(null)
const containerLogs = ref('')
const containerStats = ref({})
// 监控数据序列（初始一条）
const cpuSeries = ref([])
const memSeries = ref([])
const timeSeries = ref([])

const cpuChartOption = computed(() => ({
  tooltip: { trigger: 'axis' },
  grid: { left: 40, right: 16, top: 24, bottom: 28 },
  xAxis: { type: 'category', boundaryGap: false, data: timeSeries.value },
  yAxis: { type: 'value', axisLabel: { formatter: '{value} %' }, min: 0, max: 100 },
  series: [{ type: 'line', name: 'CPU', showSymbol: false, data: cpuSeries.value }]
}))

const memChartOption = computed(() => ({
  tooltip: { trigger: 'axis', valueFormatter: (v) => formatBytes(v) },
  grid: { left: 40, right: 16, top: 24, bottom: 28 },
  xAxis: { type: 'category', boundaryGap: false, data: timeSeries.value },
  yAxis: { type: 'value', axisLabel: { formatter: (v) => formatBytes(v) } },
  series: [{ type: 'line', name: 'Memory', showSymbol: false, data: memSeries.value }]
}))
const statsTimer = ref(null)
const followingLogs = ref(false)
const logTail = ref('100')
const logsContainer = ref(null)
const logWebSocket = ref(null)
const terminalConnected = ref(false)
const terminalWebSocket = ref(null)
const terminalContainer = ref(null)
  const terminalShell = ref('')
let xterm = null
let fitAddon = null
let linksAddon = null
let unicodeAddon = null

// 创建容器表单
const createForm = ref({
  name: '',
  image: '',
  ports: [{ host: '', container: '' }],
  environment: [{ key: '', value: '' }],
  restartPolicy: 'always',
  runNow: false,
  volumes: [],
  command: '',
  workingDir: ''
})

const createFormRef = ref()

const createRules = {
  name: [
    { required: true, message: $t('form.required'), trigger: 'blur' }
  ],
  image: [
    { required: true, message: $t('form.required'), trigger: 'blur' }
  ],
  volumes: [{
    validator: (_, __, cb) => {
      const bad = createForm.volumes.some(v => v && !v.includes(':'))
      bad ? cb(new Error($t('container.volumeFormatError'))) : cb()
    },
    trigger: 'blur'
  }]
}

function startStatsPolling() {
  stopStatsPolling()
  statsTimer.value = setInterval(() => {
    refreshStats()
  }, 5000)
}

function stopStatsPolling() {
  if (statsTimer.value) {
    clearInterval(statsTimer.value)
    statsTimer.value = null
  }
}

function formatBytes(bytes) {
  const value = typeof bytes === 'number' ? bytes : 0
  if (value <= 0) return '0 B'
  const units = ['B', 'KiB', 'MiB', 'GiB', 'TiB']
  const i = Math.min(Math.floor(Math.log(value) / Math.log(1024)), units.length - 1)
  const num = value / Math.pow(1024, i)
  return `${num.toFixed(num >= 100 ? 0 : num >= 10 ? 1 : 2)} ${units[i]}`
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

const loadAvailableImages = async () => {
  try {
    const response = await getImages()
    const images = response.data.data || []

    availableImages.value = images.map(image => {
      // 使用 repoTags[0] 作为显示文本，同时保存ID和标签
      const tag = image.repoTags && image.repoTags.length > 0 ? image.repoTags[0] : 'unknown:latest'
      return {
        id: image.id,
        label: tag,
        value: tag,  // 保持使用标签作为值，这样创建容器时更直观
        imageId: image.id  // 添加镜像ID字段，用于inspect API
      }
    })
  } catch (error) {
    console.error('Failed to load images:', error)
    ElMessage.error($t('common.operationFailed'))
    availableImages.value = []
  }
}

const handleSelectionChange = (selection) => {
  selectedContainers.value = selection
}

const openCreateDialog = async () => {
  showCreateDialog.value = true
  await loadAvailableImages()
}

const formatTime = (timestamp) => fmtTime(timestamp)

const startContainer = async (container) => {
  try {
    await apiStartContainer(container.id)
    ElMessage.success($t('container.startSuccess'))
    await refreshContainers()
  } catch (error) {
    if (!error.__shown) {
      ElMessage.error(error.normalizedMessage || $t('common.operationFailed'))
    }
  }
}

const stopContainer = async (container) => {
  try {
    await apiStopContainer(container.id)
    ElMessage.success($t('container.stopSuccess'))
    await refreshContainers()
  } catch (error) {
    if (!error.__shown) {
      ElMessage.error(error.normalizedMessage || $t('common.operationFailed'))
    }
  }
}

const restartContainer = async (container) => {
  try {
    await apiRestartContainer(container.id)
    ElMessage.success($t('container.restartSuccess'))
    await refreshContainers()
  } catch (error) {
    if (!error.__shown) {
      ElMessage.error(error.normalizedMessage || $t('common.operationFailed'))
    }
  }
}

const deleteContainer = async (container) => {
  try {
    await ElMessageBox.confirm(
      $t('container.confirmDelete', { name: container.name }),
      $t('common.confirm'),
      {
        confirmButtonText: $t('common.delete'),
        cancelButtonText: $t('common.cancel'),
        type: 'warning'
      }
    )

    const force = container.state === 'running'
    await apiDeleteContainer(container.id, force)
    ElMessage.success($t('container.deleteSuccess'))
    await refreshContainers()
  } catch (error) {
    if (error !== 'cancel') {
      if (!error.__shown) {
        ElMessage.error(error.normalizedMessage || $t('common.operationFailed'))
      }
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

function addVolume() {
  const f = createForm.value
  if (!Array.isArray(f.volumes)) f.volumes = []
  f.volumes.push('')
}

function removeVolume(idx) {
  const f = createForm.value
  if (!Array.isArray(f.volumes)) return
  if (f.volumes.length > 1) f.volumes.splice(idx, 1)
}


const resetCreateForm = () => {
  createForm.value = {
    name: '',
    image: '',
    ports: [{ host: '', container: '' }],
    environment: [{ key: '', value: '' }],
    restartPolicy: 'no',
    volumes: [],
    runNow: false,
    command: '',
    workingDir: ''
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
      restartPolicy: createForm.value.restartPolicy,
      runNow: createForm.value.runNow,
      volumes: (createForm.value.volumes || []).map(v => v.trim()).filter(Boolean),
      command: createForm.value.command.trim(),
      workingDir: createForm.value.workingDir.trim()
    }

    await apiCreateContainer(containerData)
    ElMessage.success($t('container.createSuccess'))
    showCreateDialog.value = false
    resetCreateForm()
    await refreshContainers()
  } catch (error) {
    if (!error.__shown) {
      ElMessage.error(error.normalizedMessage || $t('common.operationFailed'))
    }
  } finally {
    creating.value = false
  }
}

const showContainerDetails = async (container) => {
  selectedContainer.value = container
  showDetailsDialog.value = true
  activeDetailsTab.value = 'info'

  try {
    // 获取容器详细信息
    const detailsRes = await getContainer(container.id)
    const details = detailsRes?.data?.data
    containerDetails.value = details
  } catch (error) {
    console.error('Failed to load container details:', error)
    ElMessage.error($t('common.operationFailed'))
  }

  // 加载日志
  await refreshLogs()

  // 加载统计信息
  await refreshStats()
  // 初始化图表数据为单点
  if (containerStats.value && (typeof containerStats.value.cpu === 'number' || typeof containerStats.value.memory === 'number')) {
    const ts = containerStats.value.timestamp ? new Date(containerStats.value.timestamp) : new Date()
    const label = `${ts.getHours().toString().padStart(2, '0')}:${ts.getMinutes().toString().padStart(2, '0')}:${ts.getSeconds().toString().padStart(2, '0')}`
    timeSeries.value = [label]
    cpuSeries.value = [Number(containerStats.value.cpu || 0)]
    memSeries.value = [Number(containerStats.value.memory || 0)]
  } else {
    const now = new Date()
    const label = `${now.getHours().toString().padStart(2, '0')}:${now.getMinutes().toString().padStart(2, '0')}:${now.getSeconds().toString().padStart(2, '0')}`
    timeSeries.value = [label]
    cpuSeries.value = [0]
    memSeries.value = [0]
  }
}

const refreshLogs = async () => {
  if (!selectedContainer.value) return

  try {
    // 拉取历史日志
    const res = await getContainerLogs(selectedContainer.value.id, logTail.value)
    const logsList = res.data.data.logs
    containerLogs.value = logsList.join('\n') || ''
    // 自动滚动到底部
    nextTick(() => {
      if (logsContainer.value) {
        logsContainer.value.scrollTop = logsContainer.value.scrollHeight
      }
    })
  } catch (error) {
    console.error('Failed to load logs:', error)
    containerLogs.value = $t('common.operationFailed')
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

  // 添加日志行的函数
  const appendLog = (line) => {
    containerLogs.value += line + '\n'
    // 自动滚动到底部
    nextTick(() => {
      if (logsContainer.value) {
        logsContainer.value.scrollTop = logsContainer.value.scrollHeight
      }
    })
  }

  // 开启实时日志
  const ws = streamContainerLogs(
    selectedContainer.value.id,
    (msg) => {
      if (msg.type === 'append') {
        appendLog(msg.line)
      } else if (msg.type === 'end') {
        console.log('日志结束')
      } else if (msg.type === 'error') {
        console.error('日志错误:', msg.message)
        ElMessage.error(`日志流错误: ${msg.message}`)
      }
    },
    (err) => {
      console.error('WebSocket error', err)
      ElMessage.error($t('error.networkError'))
      stopFollowingLogs()
    },
    () => {
      console.log('WebSocket closed')
      followingLogs.value = false
    }
  )

  logWebSocket.value = ws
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
    const res = await getContainerStats(selectedContainer.value.id)
    const data = res?.data?.data || {}
    containerStats.value = {
      cpu: typeof data.cpu === 'number' ? data.cpu : 0,
      memory: typeof data.memory === 'number' ? data.memory : 0,
      timestamp: data.timestamp
    }
    // 追加到序列
    const ts = data.timestamp ? new Date(data.timestamp) : new Date()
    const label = `${ts.getHours().toString().padStart(2, '0')}:${ts.getMinutes().toString().padStart(2, '0')}:${ts.getSeconds().toString().padStart(2, '0')}`
    timeSeries.value = [...timeSeries.value, label]
    cpuSeries.value = [...cpuSeries.value, Number(containerStats.value.cpu || 0)]
    memSeries.value = [...memSeries.value, Number(containerStats.value.memory || 0)]
    // 限制点数，避免无限增长
    const MAX_POINTS = 60
    if (timeSeries.value.length > MAX_POINTS) {
      timeSeries.value.splice(0, timeSeries.value.length - MAX_POINTS)
      cpuSeries.value.splice(0, cpuSeries.value.length - MAX_POINTS)
      memSeries.value.splice(0, memSeries.value.length - MAX_POINTS)
    }
  } catch (error) {
    console.error('Failed to load stats:', error)
    containerStats.value = {}
  }
}

const connectTerminal = () => {
  if (!selectedContainer.value) return

  // 自动选择 ws/wss；拼接可选 shell 查询参数
  const scheme = window.location.protocol === 'https:' ? 'wss' : 'ws'
  const query = terminalShell.value ? `?shell=${encodeURIComponent(terminalShell.value)}` : ''
  const wsUrl = `${scheme}://${window.location.host}/api/v1/containers/${selectedContainer.value.id}/terminal${query}`
  terminalWebSocket.value = new WebSocket(wsUrl)

  terminalWebSocket.value.onopen = () => {
    terminalConnected.value = true
    // 初始化 xterm
    if (!xterm) {
      xterm = new Terminal({
        fontFamily: 'Menlo, Monaco, Consolas, "Courier New", monospace',
        fontSize: 13,
        theme: { background: '#1e1e1e' },
        cursorBlink: true,
        convertEol: true,
        allowProposedApi: true,
      })
      fitAddon = new FitAddon()
      linksAddon = new WebLinksAddon()
      unicodeAddon = new Unicode11Addon()
      xterm.loadAddon(fitAddon)
      xterm.loadAddon(linksAddon)
      xterm.loadAddon(unicodeAddon)
      xterm.unicode.activeVersion = '11'
      xterm.open(terminalContainer.value)
      fitAddon.fit()
      // 通知后端终端尺寸
      try {
        const payload = JSON.stringify({ type: 'resize', rows: xterm.rows, cols: xterm.cols })
        terminalWebSocket.value.send(payload)
      } catch {}
      // 将本地键入转发为 JSON input
      xterm.onData((data) => {
        if (terminalWebSocket.value && terminalConnected.value) {
          const payload = JSON.stringify({ type: 'input', data })
          terminalWebSocket.value.send(payload)
        }
      })
      // 监听窗口尺寸变化，适配
      window.addEventListener('resize', handleTerminalResize)
    } else {
      // 复用已有实例（确保附着到当前容器）
      try { xterm.open(terminalContainer.value) } catch {}
      xterm.clear()
      fitAddon?.fit()
      try {
        const payload = JSON.stringify({ type: 'resize', rows: xterm.rows, cols: xterm.cols })
        terminalWebSocket.value.send(payload)
      } catch {}
    }
    xterm.writeln('\x1b[36m' + $t('container.connect') + '...\x1b[0m')
  }

  terminalWebSocket.value.onmessage = (event) => {
    const raw = event.data
    try {
      const msg = JSON.parse(raw)
      if (msg && msg.type) {
        if (msg.type === 'output') {
          xterm.write(msg.data ?? '')
        } else if (msg.type === 'error') {
          xterm.write(`\r\n\x1b[31m${String(msg.data ?? '')}\x1b[0m\r\n`)
          // 弹窗并断开，标记失败
          ElMessage.error(String(msg.data || $t('common.operationFailed')))
          disconnectTerminal()
        } else if (msg.type === 'system') {
          xterm.write(`\r\n\x1b[36m${String(msg.data ?? '')}\x1b[0m\r\n`)
        }
      } else {
        xterm.write(String(raw))
      }
    } catch (e) {
      xterm.write(String(raw))
    }
  }

  terminalWebSocket.value.onclose = () => {
    terminalConnected.value = false
    if (xterm) xterm.writeln('\r\n\x1b[36m' + $t('container.disconnect') + '\x1b[0m')
    terminalWebSocket.value = null
  }

  terminalWebSocket.value.onerror = (error) => {
    console.error('Terminal WebSocket error:', error)
    if (xterm) xterm.writeln('\r\n\x1b[31m' + $t('error.networkError') + '\x1b[0m')
    terminalConnected.value = false
    terminalWebSocket.value = null
  }
}

const disconnectTerminal = () => {
  if (terminalWebSocket.value) {
    try {
      if (terminalWebSocket.value.readyState === WebSocket.OPEN || terminalWebSocket.value.readyState === WebSocket.CONNECTING) {
        terminalWebSocket.value.close(1000, 'client close')
      } else {
        terminalWebSocket.value.close()
      }
    } catch {}
    terminalWebSocket.value = null
  }
  terminalConnected.value = false
  // 清理事件监听与 xterm，避免二次连接无响应
  try { window.removeEventListener('resize', handleTerminalResize) } catch {}
  if (xterm) {
    try { xterm.dispose() } catch {}
  }
  xterm = null
  fitAddon = null
  linksAddon = null
  unicodeAddon = null
}

const clearTerminal = () => {
  if (xterm) xterm.clear()
}

function appendTerminalOutput(text, type = 'output') {
  if (!text) return
  const parts = String(text).split('\n')
  parts.forEach((line, index) => {
    if (index === parts.length - 1 && line === '') return
    terminalLines.value.push({ type, text: line })
  })
  // 自动滚动到底部
  nextTick(() => {
    if (terminalOutput.value) {
      terminalOutput.value.scrollTop = terminalOutput.value.scrollHeight
    }
  })
}

function handleTerminalResize() {
  if (!fitAddon || !xterm) return
  fitAddon.fit()
  // 尺寸变更可通知后端（可选）
}



// 根据镜像默认配置预填表单
const prefillFromImageDefaults = async (imageId) => {
  try {
    const imageInspectRes = await getImageInspect(imageId)
    const imageConfig = imageInspectRes.data.data.Config

    if (imageConfig) {
      // 预填环境变量（不覆盖用户已经填写的）
      if (imageConfig.Env && imageConfig.Env.length > 0) {
        const newEnvVars = []
        imageConfig.Env.forEach(envStr => {
          const [key, value] = envStr.split('=')
          if (key && value) {
            // 检查是否已经存在这个环境变量
            const exists = createForm.value.environment.some(env => env.key === key)
            if (!exists) {
              newEnvVars.push({ key, value })
            }
          }
        })
        // 如果当前环境变量为空，则全部添加；否则只添加新的
        if (createForm.value.environment.length === 1 && !createForm.value.environment[0].key) {
          createForm.value.environment = newEnvVars.length > 0 ? newEnvVars : [{ key: '', value: '' }]
        } else {
          createForm.value.environment.push(...newEnvVars)
        }
      }

      // 预填端口映射（基于ExposedPorts）
      if (imageConfig.ExposedPorts && Object.keys(imageConfig.ExposedPorts).length > 0) {
        const newPorts = []
        Object.keys(imageConfig.ExposedPorts).forEach(portStr => {
          const containerPort = portStr.split('/')[0] // 去掉协议部分，如 "80/tcp" -> "80"
          if (containerPort) {
            // 检查是否已经存在这个容器端口
            const exists = createForm.value.ports.some(port => port.container === containerPort)
            if (!exists) {
              newPorts.push({ host: containerPort, container: containerPort })
            }
          }
        })
        // 如果当前端口为空，则全部添加；否则只添加新的
        if (createForm.value.ports.length === 1 && !createForm.value.ports[0].host && !createForm.value.ports[0].container) {
          createForm.value.ports = newPorts.length > 0 ? newPorts : [{ host: '', container: '' }]
        } else {
          createForm.value.ports.push(...newPorts)
        }
      }

      // 预填工作目录
      if (imageConfig.WorkingDir && !createForm.value.workingDir) {
        createForm.value.workingDir = imageConfig.WorkingDir
      }

      ElMessage.success('已根据镜像默认配置预填表单')
    }
  } catch (error) {
    console.error('Failed to inspect image:', error)
    // 不显示错误消息，避免干扰用户体验
  }
}

const cleanupOnClose = () => {
  // 停止日志跟踪
  stopFollowingLogs()
  // 断开终端连接
  disconnectTerminal()
  // 移除窗口监听，释放 xterm
  try { window.removeEventListener('resize', handleTerminalResize) } catch {}
  // 彻底释放终端，下次打开时重新创建
  if (xterm) {
    try { xterm.dispose() } catch {}
    xterm = null
  }
  fitAddon = null
  linksAddon = null
  unicodeAddon = null
  // 停止统计轮询
  stopStatsPolling()
  // 清空数据
  containerLogs.value = ''
  containerStats.value = {}
  containerDetails.value = null
  timeSeries.value = []
  cpuSeries.value = []
  memSeries.value = []
  selectedContainer.value = null
}

// 生命周期
onMounted(async () => {
  await refreshContainers()
})

// 监听镜像选择变化，自动获取镜像默认配置
watch(() => createForm.value.image, async (newImageTag, oldImageTag) => {
  if (newImageTag && newImageTag !== oldImageTag && showCreateDialog.value) {
    // 根据镜像标签找到对应的镜像ID
    const selectedImage = availableImages.value.find(img => img.value === newImageTag)
    if (selectedImage && selectedImage.imageId) {
      await prefillFromImageDefaults(selectedImage.imageId)
    }
  }
})

// 当详情框打开且切换到"资源监控"标签时开始轮询；其它情况停止
watch([showDetailsDialog, activeDetailsTab, selectedContainer], ([visible, tab, container]) => {
  if (visible && tab === 'stats' && container) {
    refreshStats()
    startStatsPolling()
    // 延迟强制触发 window resize，修复 ECharts 初次宽高为 0 的问题
    setTimeout(() => window.dispatchEvent(new Event('resize')), 50)
  } else {
    stopStatsPolling()
  }
})

onBeforeUnmount(() => {
  stopStatsPolling()
})

// 支持从镜像页跳转并预填镜像
const route = useRoute()
watch(
  () => route.query.fromImage,
  async (imageTag) => {
    if (typeof imageTag === 'string' && imageTag) {
      // 打开创建对话框并预填镜像
      await openCreateDialog()
      createForm.value.image = imageTag
    }
  },
  { immediate: true }
)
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

.stat-header {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  margin-bottom: 8px;
}

.stat-item {
  text-align: center;
  padding: 20px;
}

.stat-chart {
  height: 220px;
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
  overflow: hidden;
}

.volume-tag {
  display: block;
  /* 独占一行 */
  margin: 6px 5px;
  /* 上下间距 */
  padding: 6px 0px;
  /* 内边距，增加可点击区域 */
  background-color: #f4f6f8;
  /* 淡灰背景，更突出 */
  border-radius: 6px;
  /* 圆角 */
  color: #409eff;
  /* Element Plus 默认主题色 */
  font-family: monospace;
  /* 等宽字体，路径对齐好看 */
}

/* 容器详情样式 */
.detail-card {
  margin-bottom: 16px;
}

.detail-card .el-card__header {
  padding: 12px 20px;
  background-color: #fafafa;
  border-bottom: 1px solid #ebeef5;
  font-weight: 600;
}

.container-details .el-row {
  margin-bottom: 0;
}

.container-id {
  font-family: monospace;
  font-size: 13px;
}

/* 端口映射样式 */
.ports-list {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.port-item {
  margin-bottom: 8px;
}

.port-item .el-tag {
  font-family: monospace;
  font-size: 13px;
}

/* 环境变量样式 */
.env-list {
  display: grid;
  /* grid-template-columns: repeat(auto-fit, minmax(300px, 1fr)); */
  gap: 12px;
  max-height: 300px;
  overflow-y: auto;
}

.env-item {
  margin-bottom: 0;
}

.env-tag {
  width: 100%;
  display: flex;
  align-items: center;
  font-family: monospace;
  font-size: 12px;
  min-height: 24px;
  padding: 4px 8px;
}

.env-key {
  font-weight: 600;
  color: #409eff;
}

.env-separator {
  margin: 0 4px;
  color: #909399;
}

.env-value {
  color: #606266;
  word-break: break-all;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* 数据卷样式 */
.volumes-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
  max-height: 300px;
  overflow-y: auto;
}

.volume-item {
  margin-bottom: 0;
}

.volume-tag {
  width: 100%;
  display: flex;
  align-items: center;
  font-family: monospace;
  font-size: 12px;
  min-height: 24px;
  padding: 4px 8px;
}

.volume-source {
  color: #e6a23c;
  font-weight: 600;
}

.volume-separator {
  margin: 0 4px;
  color: #909399;
}

.volume-destination {
  color: #67c23a;
  font-weight: 600;
}

.volume-mode {
  margin-left: 4px;
  color: #909399;
}

.no-data {
  color: #909399;
  font-style: italic;
  text-align: center;
  padding: 20px;
}

.loading-container {
  text-align: center;
  padding: 60px 0;
}
</style>