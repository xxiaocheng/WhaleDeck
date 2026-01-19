<template>
  <div class="log-viewer h-full flex flex-col gap-3">
    <!-- Toolbar -->
    <div class="logs-toolbar flex items-center gap-2">
      <el-button size="small" @click="$emit('refresh')" :loading="loading">
        <RefreshCw :size="14" class="mr-1.5" />
        {{ $t('common.refresh') }}
      </el-button>
      
      <el-button 
        size="small" 
        :type="following ? 'danger' : 'success'" 
        @click="$emit('toggle-follow')"
      >
        <component :is="following ? CirclePause : CirclePlay" :size="14" class="mr-1.5" />
        {{ following ? $t('container.stopFollow') : $t('container.follow') }}
      </el-button>
      
      <el-button size="small" @click="$emit('clear')">
        <Trash2 :size="14" class="mr-1.5" />
        {{ $t('container.clear') }}
      </el-button>
      
      <el-select 
        v-model="localTail" 
        size="small" 
        style="width: 100px" 
        @change="$emit('update:tail', localTail); $emit('refresh')"
      >
        <el-option label="50 行" value="50" />
        <el-option label="100 行" value="100" />
        <el-option label="200 行" value="200" />
        <el-option label="500 行" value="500" />
        <el-option :label="$t('common.all')" value="all" />
      </el-select>
    </div>

    <!-- Logs Content -->
    <div 
      class="logs-content flex-1 min-h-0" 
      ref="logsContainer"
      :style="maxHeight ? { maxHeight: maxHeight, flex: 'none' } : {}"
    >
      <pre v-if="logs && logs.length > 0" class="logs-text">{{ formattedLogs }}</pre>
      <div v-else class="no-logs">{{ $t('project.noLogs') }}</div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, nextTick } from 'vue'
import { t as $t } from '@/utils/i18n'
import { RefreshCw, CirclePlay, CirclePause, Trash2 } from 'lucide-vue-next'

const props = defineProps({
  logs: {
    type: Array, // Array of strings or objects
    default: () => []
  },
  loading: {
    type: Boolean,
    default: false
  },
  following: {
    type: Boolean,
    default: false
  },
  tail: {
    type: String,
    default: '100'
  },
  // If true, expects logs to be objects with {service, log}
  // If false, expects logs to be strings
  isCompose: {
    type: Boolean,
    default: false
  },
  // Optional max height for dialog contexts (e.g. '400px')
  maxHeight: {
    type: String,
    default: ''
  }
})

const emit = defineEmits(['refresh', 'toggle-follow', 'clear', 'update:tail'])

const localTail = ref(props.tail)
const logsContainer = ref(null)

watch(() => props.tail, (val) => {
  localTail.value = val
})

const formattedLogs = computed(() => {
  if (!props.logs || props.logs.length === 0) return ''
  
  if (props.isCompose) {
    return props.logs.map(entry => {
      // Handle compose log entry object
      if (typeof entry === 'object') {
        const serviceName = entry.service || 'unknown'
        const logText = entry.log?.trim() || ''
        return `[${serviceName}] ${logText}`
      }
      return entry
    }).join('\n')
  } else {
    // Handle simple string array (container logs)
    return props.logs.join('\n')
  }
})

// Auto-scroll logic
watch(() => props.logs, () => {
  nextTick(() => {
    if (logsContainer.value) {
      logsContainer.value.scrollTop = logsContainer.value.scrollHeight
    }
  })
}, { deep: true })
</script>

<style scoped>
.log-viewer {
  height: 100%;
  display: flex;
  flex-direction: column;
}

.logs-content {
  background-color: #1a1a2e;
  border-radius: 12px;
  overflow-y: auto;
  overflow-x: hidden;
  padding: 16px;
  flex: 1;
  min-height: 200px;
}

.logs-text {
  margin: 0;
  font-family: 'SF Mono', 'Fira Code', 'JetBrains Mono', Menlo, Monaco, 'Courier New', monospace;
  font-size: 12px;
  line-height: 1.6;
  white-space: pre-wrap;
  word-break: break-all;
  color: #e0e0e0;
}

.no-logs {
  color: #6b7280;
  text-align: center;
  padding: 40px;
  font-size: 14px;
}
</style>
