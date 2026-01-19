<template>
  <div class="networks">
    <div class="toolbar flex items-center justify-between mb-6">
      <div class="flex gap-3">
        <el-button type="primary" class="!rounded-lg !h-10" @click="showCreateDialog = true">
          <Plus :size="18" class="mr-2" />
          {{ $t('network.create') }}
        </el-button>
        <el-button class="!rounded-lg !h-10" @click="refreshNetworks" :loading="loading">
          <RefreshCw :size="16" class="mr-2" :class="{'animate-spin': loading}" />
          {{ $t('common.refresh') }}
        </el-button>
      </div>
      <div class="flex items-center gap-3">
         <el-input 
          v-model="searchKeyword" 
          :placeholder="$t('common.search')" 
          class="!w-64"
          clearable
          @clear="refreshNetworks"
          @keyup.enter="refreshNetworks"
        >
          <template #prefix>
            <Search :size="14" class="text-gray-400" />
          </template>
        </el-input>
      </div>
    </div>

    <el-card shadow="never" class="!border-gray-100 !rounded-xl overflow-hidden shadow-apple-sm">
      <el-table :data="networks" v-loading="loading" style="width: 100%" :header-cell-style="{ background: '#F5F5F7', color: '#86868B', fontWeight: '600' }">
        <el-table-column :label="$t('network.name')" min-width="240">
          <template #default="scope">
             <div class="flex flex-col gap-1">
                <span class="font-medium text-gray-900">{{ scope.row.name }}</span>
                <span class="text-xs font-mono text-gray-400 bg-gray-50 px-1.5 py-0.5 rounded border border-gray-100 w-fit select-all">
                   {{ scope.row.id.substring(0, 12) }}
                </span>
             </div>
          </template>
        </el-table-column>
        
        <el-table-column :label="$t('network.driver')" width="140">
           <template #default="scope">
              <div class="flex items-center gap-2">
                 <Settings2 :size="14" class="text-gray-400" />
                 <span class="text-sm font-medium text-gray-700">{{ scope.row.driver }}</span>
              </div>
           </template>
        </el-table-column>

        <el-table-column :label="$t('network.subnet')" min-width="160">
           <template #default="scope">
              <div v-if="scope.row.ipam?.Config?.length" class="flex flex-col gap-1">
                 <span v-for="(config, idx) in scope.row.ipam.Config" :key="idx" class="text-xs font-mono text-gray-600 bg-gray-50 px-1.5 py-0.5 rounded w-fit">
                    {{ config.Subnet }}
                 </span>
              </div>
              <span v-else class="text-gray-400">-</span>
           </template>
        </el-table-column>

        <el-table-column :label="$t('network.gateway')" min-width="140">
           <template #default="scope">
              <div v-if="scope.row.ipam?.Config?.length" class="flex flex-col gap-1">
                 <span v-for="(config, idx) in scope.row.ipam.Config" :key="idx" class="text-sm text-gray-600">
                    {{ config.Gateway || '-' }}
                 </span>
              </div>
              <span v-else class="text-gray-400">-</span>
           </template>
        </el-table-column>
        
        <el-table-column :label="$t('network.containers')" width="100" align="center">
           <template #default="scope">
              <el-tag :type="scope.row.containersCount > 0 ? 'success' : 'info'" effect="light" size="small" class="font-mono">
                 {{ scope.row.containersCount }}
              </el-tag>
           </template>
        </el-table-column>

        <el-table-column :label="$t('network.scope')" width="120">
           <template #default="scope">
              <el-tag size="small" effect="plain" type="info" class="capitalize">{{ scope.row.scope }}</el-tag>
           </template>
        </el-table-column>

        <el-table-column :label="$t('network.createdAt')" width="200">
          <template #default="scope">
            <el-tooltip :content="formatTime(scope.row.created, { format: { dateStyle: 'medium', timeStyle: 'medium' } })">
               <span class="text-sm text-gray-500">{{ formatFromNow(scope.row.created) }}</span>
            </el-tooltip>
          </template>
        </el-table-column>

        <el-table-column width="100" fixed="right">
          <template #header>
             <span class="sr-only">{{ $t('common.actions') }}</span>
          </template>
          <template #default="scope">
            <el-tooltip :content="$t('common.delete')" :enterable="false">
               <button 
                  class="p-1.5 text-red-500 hover:bg-red-50 rounded-lg transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
                  @click="deleteNetwork(scope.row)"
                  :disabled="['bridge', 'host', 'none'].includes(scope.row.name)"
               >
                  <Trash2 :size="16" />
               </button>
            </el-tooltip>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- 创建网络对话框 -->
    <el-dialog v-model="showCreateDialog" :title="$t('network.create')" width="500px">
      <el-form :model="createForm" label-width="100px">
        <el-form-item :label="$t('network.name')">
          <el-input v-model="createForm.name" :placeholder="$t('network.name')" />
        </el-form-item>
        <el-form-item :label="$t('network.driver')">
          <el-select v-model="createForm.driver">
            <el-option label="bridge" value="bridge" />
            <el-option label="host" value="host" />
            <el-option label="overlay" value="overlay" />
          </el-select>
        </el-form-item>
      </el-form>
      
      <template #footer>
        <el-button @click="showCreateDialog = false">{{ $t('common.cancel') }}</el-button>
        <el-button type="primary" @click="createNetwork" :loading="creating">
          {{ $t('common.ok') }}
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { getNetworks, createNetwork as apiCreateNetwork, deleteNetwork as apiDeleteNetwork } from '../api/docker.js'
import { ElMessage, ElMessageBox } from 'element-plus'
import { formatTime as fmtTime } from '../utils/format.js'
import { Plus, RefreshCw, Trash2, Settings2, Network, Search } from 'lucide-vue-next'
import { t as $t } from '../utils/i18n'


const loading = ref(false)
const searchKeyword = ref('')
const creating = ref(false)
const showCreateDialog = ref(false)
const networks = ref([])

const createForm = ref({
  name: '',
  driver: 'bridge'
})

const refreshNetworks = async () => {
  loading.value = true
  try {
    const params = {}
    if (searchKeyword.value) params.name = searchKeyword.value
    const response = await getNetworks(params)
    if (response.data.code === 200) {
      networks.value = response.data.data
    } else {
      throw new Error(response.data.message || '获取网络列表失败')
    }
  } catch (error) {
    ElMessage.error($t('network.listFailed'))
  } finally {
    loading.value = false
  }
}

const formatTime = (timestamp) => fmtTime(timestamp)

const formatFromNow = (timestamp) => {
  if (!timestamp) return '-'
  const date = new Date(timestamp)
  const now = new Date()
  const diff = (now - date) / 1000

  if (diff < 60) return 'Just now'
  if (diff < 3600) return `${Math.floor(diff / 60)} mins ago`
  if (diff < 86400) return `${Math.floor(diff / 3600)} hours ago`
  if (diff < 604800) return `${Math.floor(diff / 86400)} days ago`
  return fmtTime(date)
}

const createNetwork = async () => {
  try {
    creating.value = true
    await apiCreateNetwork(createForm.value)
    ElMessage.success($t('network.createSuccess'))
    showCreateDialog.value = false
    createForm.value = { name: '', driver: 'bridge' }
    await refreshNetworks()
  } catch (error) {
    ElMessage.error($t('network.createFailed', { msg: error.message }))
  } finally {
    creating.value = false
  }
}

const deleteNetwork = async (network) => {
  try {
    await ElMessageBox.confirm(
      $t('network.confirmDelete', { name: network.name }),
      $t('common.confirm'),
      { type: 'warning' }
    )
    
    await apiDeleteNetwork(network.id)
    ElMessage.success($t('network.deleteSuccess'))
    await refreshNetworks()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error($t('network.deleteFailed', { msg: error.message }))
    }
  }
}

onMounted(async () => {
  await refreshNetworks()
})
</script>

<style scoped>
.networks {
  padding: 0;
}
</style>