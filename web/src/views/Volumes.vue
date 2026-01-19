<template>
  <div class="volumes">
    <div class="toolbar flex items-center justify-between mb-6">
      <div class="flex gap-3">
        <el-button type="primary" class="!rounded-lg !h-10" @click="showCreateDialog = true">
          <Plus :size="18" class="mr-2" />
          {{ $t('volume.create') }}
        </el-button>
        <el-button class="!rounded-lg !h-10" @click="refreshVolumes" :loading="loading">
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
          @clear="refreshVolumes"
          @keyup.enter="refreshVolumes"
        >
          <template #prefix>
            <Search :size="14" class="text-gray-400" />
          </template>
        </el-input>
      </div>
    </div>

    <el-card shadow="never" class="!border-gray-100 !rounded-xl overflow-hidden shadow-apple-sm">
      <el-table :data="volumes" v-loading="loading" style="width: 100%" :header-cell-style="{ background: '#F5F5F7', color: '#86868B', fontWeight: '600' }">
        <el-table-column :label="$t('volume.name')" min-width="200">
           <template #default="scope">
              <div class="flex flex-col gap-1">
                 <span class="font-medium text-gray-900 truncate" :title="scope.row.name">{{ scope.row.name }}</span>
              </div>
           </template>
        </el-table-column>
        
        <el-table-column :label="$t('volume.driver')" width="120">
           <template #default="scope">
              <el-tag size="small" effect="plain" type="info">{{ scope.row.driver }}</el-tag>
           </template>
        </el-table-column>

        <el-table-column :label="$t('volume.mountpoint')" min-width="300">
           <template #default="scope">
              <div class="font-mono text-xs text-gray-500 truncate" :title="scope.row.mountpoint">
                 {{ scope.row.mountpoint }}
              </div>
           </template>
        </el-table-column>

        <el-table-column :label="$t('volume.createdAt')" width="200">
          <template #default="scope">
            <el-tooltip :content="formatTime(scope.row.created, { format: { dateStyle: 'medium', timeStyle: 'medium' } })">
               <span class="text-sm text-gray-500">{{ formatFromNow(scope.row.created) }}</span>
            </el-tooltip>
          </template>
        </el-table-column>

        <el-table-column :label="$t('volume.inUse')" width="140">
          <template #default="scope">
            <div v-if="scope.row.inUse" class="flex items-center gap-1.5">
               <div class="w-2 h-2 rounded-full bg-orange-400"></div>
               <span class="text-sm text-gray-700">{{ $t('volume.using') }}</span>
            </div>
            <div v-else class="flex items-center gap-1.5">
               <div class="w-2 h-2 rounded-full bg-green-400"></div>
               <span class="text-sm text-gray-700">{{ $t('volume.notUsing') }}</span>
            </div>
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
                  @click="deleteVolume(scope.row)"
                  :disabled="scope.row.inUse"
               >
                  <Trash2 :size="16" />
               </button>
            </el-tooltip>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- 创建数据卷对话框 -->
    <el-dialog v-model="showCreateDialog" :title="$t('volume.create')" width="500px">
      <el-form :model="createForm" label-width="100px">
        <el-form-item :label="$t('volume.name')">
          <el-input v-model="createForm.name" :placeholder="$t('volume.name')" />
        </el-form-item>
        <el-form-item :label="$t('volume.driver')">
          <el-select v-model="createForm.driver">
            <el-option label="local" value="local" />
          </el-select>
        </el-form-item>
      </el-form>
      
      <template #footer>
        <el-button @click="showCreateDialog = false">{{ $t('common.cancel') }}</el-button>
        <el-button type="primary" @click="createVolume" :loading="creating">
          {{ $t('common.ok') }}
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { getVolumes, createVolume as apiCreateVolume, deleteVolume as apiDeleteVolume } from '../api/docker.js'
import { ElMessage, ElMessageBox } from 'element-plus'
import { formatTime as fmtTime } from '../utils/format.js'
import { Plus, RefreshCw, Trash2, HardDrive, Search } from 'lucide-vue-next'
import { t as $t } from '@/utils/i18n'

const loading = ref(false)
const searchKeyword = ref('')
const creating = ref(false)
const showCreateDialog = ref(false)
const volumes = ref([])

const createForm = ref({
  name: '',
  driver: 'local'
})

const refreshVolumes = async () => {
  loading.value = true
  try {
    const params = {}
    if (searchKeyword.value) params.name = searchKeyword.value
    const response = await getVolumes(params)
    if (response.data.code === 200) {
      volumes.value = response.data.data
    } else {
      throw new Error(response.data.message || '获取数据卷列表失败')
    }
  } catch (error) {
    ElMessage.error($t('volume.listFailed'))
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

const createVolume = async () => {
  try {
    creating.value = true
    await apiCreateVolume(createForm.value)
    ElMessage.success($t('volume.createSuccess'))
    showCreateDialog.value = false
    createForm.value = { name: '', driver: 'local' }
    await refreshVolumes()
  } catch (error) {
    ElMessage.error($t('volume.createFailed', { msg: error.message }))
  } finally {
    creating.value = false
  }
}

const deleteVolume = async (volume) => {
  try {
    await ElMessageBox.confirm(
      $t('volume.confirmDelete', { name: volume.name }),
      $t('common.confirm'),
      { type: 'warning' }
    )
    
    await apiDeleteVolume(volume.name)
    ElMessage.success($t('volume.deleteSuccess'))
    await refreshVolumes()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error($t('volume.deleteFailed', { msg: error.message }))
    }
  }
}

onMounted(async () => {
  await refreshVolumes()
})
</script>

<style scoped>
.volumes {
  padding: 0;
}
</style>