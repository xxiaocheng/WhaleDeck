<template>
  <div class="settings">
    <el-tabs v-model="activeTab" class="bg-white rounded-xl shadow-apple-sm p-4">
      <el-tab-pane :label="$t('registry.manage')" name="registries">
        <div class="registries-section mt-2">
          <div class="toolbar flex items-center gap-3 mb-6">
            <el-button type="primary" class="!rounded-lg !h-10" @click="showCreateRegistryDialog = true">
              <Plus :size="18" class="mr-2" />
              {{ $t('registry.add') }}
            </el-button>
            <el-button class="!rounded-lg !h-10" @click="refreshRegistries" :loading="loading">
              <RefreshCw :size="16" class="mr-2" :class="{'animate-spin': loading}" />
              {{ $t('common.refresh') }}
            </el-button>
          </div>

          <el-card shadow="never" class="!border-gray-100 !rounded-xl overflow-hidden">
            <el-table :data="registries" v-loading="loading" style="width: 100%" :header-cell-style="{ background: '#F5F5F7', color: '#86868B' }">
              <el-table-column :label="$t('registry.name')" prop="name" min-width="150" />
              <el-table-column :label="$t('registry.url')" prop="url" min-width="250" />
              <el-table-column :label="$t('registry.username')" prop="username" width="150" />
              <el-table-column :label="$t('registry.isDefault')" width="80">
                <template #default="scope">
                  <el-tag v-if="scope.row.isDefault" type="success">{{ $t('common.yes') }}</el-tag>
                  <span v-else>-</span>
                </template>
              </el-table-column>
              <el-table-column :label="$t('registry.createdAt')" width="200">
                <template #default="scope">
                  {{ formatTime(scope.row.created) }}
                </template>
              </el-table-column>
              <el-table-column :label="$t('common.actions')" width="160" fixed="right">
                <template #default="scope">
                  <el-button-group>
                    <el-button
                      type="primary"
                      size="small"
                      @click="editRegistry(scope.row)"
                    >
                      {{ $t('registry.edit') }}
                    </el-button>
                    <el-button
                      type="danger"
                      size="small"
                      @click="deleteRegistry(scope.row)"
                      :disabled="scope.row.id === '1'"
                    >
                      {{ $t('common.delete') }}
                    </el-button>
                  </el-button-group>
                </template>
              </el-table-column>
            </el-table>
          </el-card>
        </div>
      </el-tab-pane>
      
      <el-tab-pane :label="$t('system.tab')" name="system">
        <div class="system-section space-y-6">
          <section>
            <h3 class="text-sm font-bold text-gray-900 mb-3 flex items-center gap-2">
               <div class="w-1 h-4 bg-blue-500 rounded-full"></div>
               {{ $t('system.versions') }}
            </h3>
            <div class="border border-gray-200 rounded-lg overflow-hidden text-sm bg-white">
               <div class="grid grid-cols-[120px_1fr_120px_1fr] border-b border-gray-100 last:border-0">
                  <div class="bg-gray-50 px-4 py-2.5 text-gray-500 font-medium flex items-center border-r border-gray-100">{{ $t('system.dockerVersion') }}</div>
                  <div class="px-4 py-2.5 text-gray-900 flex items-center border-r border-gray-100">{{ systemInfo.dockerVersion || '-' }}</div>
                  <div class="bg-gray-50 px-4 py-2.5 text-gray-500 font-medium flex items-center border-r border-gray-100">{{ $t('system.apiVersion') }}</div>
                  <div class="px-4 py-2.5 text-gray-900 flex items-center">{{ systemInfo.apiVersion || '-' }}</div>
               </div>
               <div class="grid grid-cols-[120px_1fr] border-b border-gray-100 last:border-0">
                  <div class="bg-gray-50 px-4 py-2.5 text-gray-500 font-medium flex items-center border-r border-gray-100">{{ $t('system.goVersion') }}</div>
                  <div class="px-4 py-2.5 text-gray-900 flex items-center">{{ systemInfo.goVersion || '-' }}</div>
               </div>
            </div>
          </section>

          <section>
            <h3 class="text-sm font-bold text-gray-900 mb-3 flex items-center gap-2">
               <div class="w-1 h-4 bg-green-500 rounded-full"></div>
               {{ $t('system.hostInfo') }}
            </h3>
            <div class="border border-gray-200 rounded-lg overflow-hidden text-sm bg-white">
               <div class="grid grid-cols-[120px_1fr_120px_1fr] border-b border-gray-100 last:border-0">
                 <div class="bg-gray-50 px-4 py-2.5 text-gray-500 font-medium flex items-center border-r border-gray-100">{{ $t('system.os') }}</div>
                 <div class="px-4 py-2.5 text-gray-900 flex items-center border-r border-gray-100">{{ systemInfo.os || '-' }}</div>
                 <div class="bg-gray-50 px-4 py-2.5 text-gray-500 font-medium flex items-center border-r border-gray-100">{{ $t('system.arch') }}</div>
                 <div class="px-4 py-2.5 text-gray-900 flex items-center">{{ systemInfo.arch || '-' }}</div>
               </div>
               <div class="grid grid-cols-[120px_1fr_120px_1fr] border-b border-gray-100 last:border-0">
                 <div class="bg-gray-50 px-4 py-2.5 text-gray-500 font-medium flex items-center border-r border-gray-100">{{ $t('system.kernel') }}</div>
                 <div class="px-4 py-2.5 text-gray-900 flex items-center border-r border-gray-100">{{ systemInfo.kernelVersion || '-' }}</div>
                 <div class="bg-gray-50 px-4 py-2.5 text-gray-500 font-medium flex items-center border-r border-gray-100">{{ $t('system.cpus') }}</div>
                 <div class="px-4 py-2.5 text-gray-900 flex items-center">{{ systemInfo.cpus ?? '-' }}</div>
               </div>
               <div class="grid grid-cols-[120px_1fr] border-b border-gray-100 last:border-0">
                 <div class="bg-gray-50 px-4 py-2.5 text-gray-500 font-medium flex items-center border-r border-gray-100">{{ $t('system.totalMemory') }}</div>
                 <div class="px-4 py-2.5 text-gray-900 flex items-center">{{ formatBytes(systemInfo.totalMemory) }}</div>
               </div>
            </div>
          </section>

          <section>
            <h3 class="text-sm font-bold text-gray-900 mb-3 flex items-center gap-2">
               <div class="w-1 h-4 bg-yellow-500 rounded-full"></div>
               {{ $t('system.objects') }}
            </h3>
            <div class="border border-gray-200 rounded-lg overflow-hidden text-sm bg-white">
               <div class="grid grid-cols-[120px_1fr_120px_1fr] border-b border-gray-100 last:border-0">
                 <div class="bg-gray-50 px-4 py-2.5 text-gray-500 font-medium flex items-center border-r border-gray-100">{{ $t('system.containersTotal') }}</div>
                 <div class="px-4 py-2.5 text-gray-900 flex items-center border-r border-gray-100">{{ systemInfo.containerCount ?? '-' }}</div>
                 <div class="bg-gray-50 px-4 py-2.5 text-gray-500 font-medium flex items-center border-r border-gray-100">{{ $t('system.running') }}</div>
                 <div class="px-4 py-2.5 text-gray-900 flex items-center">{{ systemInfo.runningCount ?? '-' }}</div>
               </div>
               <div class="grid grid-cols-[120px_1fr_120px_1fr] border-b border-gray-100 last:border-0">
                 <div class="bg-gray-50 px-4 py-2.5 text-gray-500 font-medium flex items-center border-r border-gray-100">{{ $t('system.stopped') }}</div>
                 <div class="px-4 py-2.5 text-gray-900 flex items-center border-r border-gray-100">{{ systemInfo.stoppedCount ?? '-' }}</div>
                 <div class="bg-gray-50 px-4 py-2.5 text-gray-500 font-medium flex items-center border-r border-gray-100">{{ $t('system.images') }}</div>
                 <div class="px-4 py-2.5 text-gray-900 flex items-center">{{ systemInfo.imageCount ?? '-' }}</div>
               </div>
            </div>
          </section>

          <section>
            <h3 class="text-sm font-bold text-gray-900 mb-3 flex items-center gap-2">
               <div class="w-1 h-4 bg-purple-500 rounded-full"></div>
               {{ $t('system.runtime') }}
            </h3>
            <div class="border border-gray-200 rounded-lg overflow-hidden text-sm bg-white">
               <div class="grid grid-cols-[120px_1fr_120px_1fr] border-b border-gray-100 last:border-0">
                 <div class="bg-gray-50 px-4 py-2.5 text-gray-500 font-medium flex items-center border-r border-gray-100">{{ $t('system.defaultRegistry') }}</div>
                 <div class="px-4 py-2.5 text-gray-900 flex items-center border-r border-gray-100">{{ systemInfo.registry || '-' }}</div>
                 <div class="bg-gray-50 px-4 py-2.5 text-gray-500 font-medium flex items-center border-r border-gray-100">{{ $t('system.driver') }}</div>
                 <div class="px-4 py-2.5 text-gray-900 flex items-center">{{ systemInfo.driver || '-' }}</div>
               </div>
               <div class="grid grid-cols-[120px_1fr] border-b border-gray-100 last:border-0">
                 <div class="bg-gray-50 px-4 py-2.5 text-gray-500 font-medium flex items-center border-r border-gray-100">{{ $t('system.plugins') }}</div>
                  <div class="px-4 py-2.5 text-gray-900 flex flex-wrap gap-1 items-center">
                    <el-tag v-for="p in (systemInfo.plugins || [])" :key="p" size="small" effect="plain" type="info">{{ p }}</el-tag>
                    <span v-if="!systemInfo.plugins || systemInfo.plugins.length === 0">-</span>
                  </div>
               </div>
            </div>
          </section>
        </div>
      </el-tab-pane>

      <el-tab-pane :label="$t('cleanup.tab')" name="cleanup">
        <div class="cleanup-section">
          <!-- 磁盘使用概览 -->
          <el-card class="!border-gray-100 !rounded-xl mb-4" shadow="never" v-loading="diskUsageLoading">
            <template #header>
              <div class="flex items-center justify-between">
                <span class="font-semibold">{{ $t('cleanup.diskUsage') }}</span>
                <el-button size="small" class="!rounded-lg" @click="refreshDiskUsage" :loading="diskUsageLoading">
                  <RefreshCw :size="14" class="mr-1" />
                  {{ $t('common.refresh') }}
                </el-button>
              </div>
            </template>
            <div class="grid grid-cols-4 gap-4">
              <div class="disk-usage-item">
                <div class="flex items-center gap-2 mb-2">
                  <Layers :size="20" class="text-blue-500" />
                  <span class="font-medium">{{ $t('cleanup.images') }}</span>
                </div>
                <div class="text-2xl font-bold">{{ formatBytes(diskUsage.images?.size || 0) }}</div>
                <div class="text-sm text-gray-500">{{ diskUsage.images?.totalCount || 0 }} {{ $t('cleanup.total') }}, {{ diskUsage.images?.activeCount || 0 }} {{ $t('cleanup.active') }}</div>
                <div class="text-sm text-orange-500">{{ $t('cleanup.reclaimable') }}: {{ formatBytes(diskUsage.images?.reclaimable || 0) }}</div>
              </div>
              <div class="disk-usage-item">
                <div class="flex items-center gap-2 mb-2">
                  <Box :size="20" class="text-green-500" />
                  <span class="font-medium">{{ $t('cleanup.containers') }}</span>
                </div>
                <div class="text-2xl font-bold">{{ formatBytes(diskUsage.containers?.size || 0) }}</div>
                <div class="text-sm text-gray-500">{{ diskUsage.containers?.totalCount || 0 }} {{ $t('cleanup.total') }}, {{ diskUsage.containers?.activeCount || 0 }} {{ $t('cleanup.running') }}</div>
              </div>
              <div class="disk-usage-item">
                <div class="flex items-center gap-2 mb-2">
                  <HardDrive :size="20" class="text-purple-500" />
                  <span class="font-medium">{{ $t('cleanup.volumes') }}</span>
                </div>
                <div class="text-2xl font-bold">{{ formatBytes(diskUsage.volumes?.size || 0) }}</div>
                <div class="text-sm text-gray-500">{{ diskUsage.volumes?.totalCount || 0 }} {{ $t('cleanup.total') }}, {{ diskUsage.volumes?.activeCount || 0 }} {{ $t('cleanup.inUse') }}</div>
                <div class="text-sm text-orange-500">{{ $t('cleanup.reclaimable') }}: {{ formatBytes(diskUsage.volumes?.reclaimable || 0) }}</div>
              </div>
              <div class="disk-usage-item">
                <div class="flex items-center gap-2 mb-2">
                  <Cpu :size="20" class="text-amber-500" />
                  <span class="font-medium">{{ $t('cleanup.buildCache') }}</span>
                </div>
                <div class="text-2xl font-bold">{{ formatBytes(diskUsage.buildCache?.size || 0) }}</div>
                <div class="text-sm text-gray-500">{{ diskUsage.buildCache?.totalCount || 0 }} {{ $t('cleanup.entries') }}</div>
                <div class="text-sm text-orange-500">{{ $t('cleanup.reclaimable') }}: {{ formatBytes(diskUsage.buildCache?.reclaimable || 0) }}</div>
              </div>
            </div>
          </el-card>

          <!-- 清理操作 -->
          <el-card class="!border-gray-100 !rounded-xl" shadow="never">
            <template #header>
              <span class="font-semibold">{{ $t('cleanup.actions') }}</span>
            </template>
            <div class="grid grid-cols-2 gap-4">
              <el-card class="prune-card" shadow="hover">
                <div class="flex items-center gap-3 mb-3">
                  <div class="p-2 bg-red-50 rounded-lg">
                    <Trash2 :size="24" class="text-red-500" />
                  </div>
                  <div>
                    <h4 class="font-semibold">{{ $t('cleanup.pruneAll') }}</h4>
                    <p class="text-sm text-gray-500">{{ $t('cleanup.pruneAllDesc') }}</p>
                  </div>
                </div>
                <div class="flex items-center gap-3">
                  <el-checkbox v-model="pruneVolumesToo">{{ $t('cleanup.includeVolumes') }}</el-checkbox>
                </div>
                <el-button 
                  type="danger" 
                  class="w-full mt-4 !rounded-lg"
                  @click="handlePruneAll"
                  :loading="pruning"
                >
                  <Trash2 :size="16" class="mr-2" />
                  {{ $t('cleanup.pruneAll') }}
                </el-button>
              </el-card>

              <div class="grid grid-cols-1 gap-3">
                <el-button 
                  class="!rounded-lg !h-12" 
                  @click="handlePruneImages"
                  :loading="pruningImages"
                >
                  <Layers :size="16" class="mr-2" />
                  {{ $t('cleanup.pruneImages') }}
                </el-button>
                <el-button 
                  class="!rounded-lg !h-12" 
                  @click="handlePruneContainers"
                  :loading="pruningContainers"
                >
                  <Box :size="16" class="mr-2" />
                  {{ $t('cleanup.pruneContainers') }}
                </el-button>
                <el-button 
                  class="!rounded-lg !h-12" 
                  @click="handlePruneNetworks"
                  :loading="pruningNetworks"
                >
                  <Network :size="16" class="mr-2" />
                  {{ $t('cleanup.pruneNetworks') }}
                </el-button>
                <el-button 
                  class="!rounded-lg !h-12" 
                  @click="handlePruneVolumes"
                  :loading="pruningVolumes"
                >
                  <HardDrive :size="16" class="mr-2" />
                  {{ $t('cleanup.pruneVolumes') }}
                </el-button>
              </div>
            </div>
          </el-card>
        </div>
      </el-tab-pane>
    </el-tabs>

    <!-- 创建/编辑镜像源对话框 -->
    <el-dialog
      v-model="showCreateRegistryDialog"
      :title="isEditing ? $t('registry.edit') : $t('registry.add')"
      width="500px"
    >
      <el-form :model="registryForm" :rules="registryRules" ref="registryFormRef" label-width="100px">
        <el-form-item :label="$t('registry.name')" prop="name">
          <el-input v-model="registryForm.name" :placeholder="$t('registry.name')" />
        </el-form-item>
        <el-form-item :label="$t('registry.url')" prop="url">
          <el-input v-model="registryForm.url" placeholder="https://registry-1.docker.io" />
        </el-form-item>
        <el-form-item :label="$t('registry.username')">
          <el-input v-model="registryForm.username" :placeholder="$t('registry.username') + ' (' + $t('common.optional') + ')'"></el-input>
        </el-form-item>
        <el-form-item :label="$t('registry.password')">
          <el-input
            v-model="registryForm.password"
            type="password"
            :placeholder="$t('registry.password') + ' (' + $t('common.optional') + ')'"
          />
        </el-form-item>
        <el-form-item :label="$t('registry.isDefault')">
          <el-switch v-model="registryForm.isDefault" />
        </el-form-item>
      </el-form>
      
      <template #footer>
        <el-button @click="showCreateRegistryDialog = false">{{ $t('common.cancel') }}</el-button>
        <el-button
          type="primary"
          @click="saveRegistry"
          :loading="saving"
        >
          {{ $t('common.save') }}
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { Plus, RefreshCw, Layers, Box, HardDrive, Cpu, Trash2, Network } from 'lucide-vue-next'
import { t as $t } from '@/utils/i18n'
import {
  getRegistries,
  createRegistry as apiCreateRegistry,
  updateRegistry as apiUpdateRegistry,
  deleteRegistry as apiDeleteRegistry,
  getSystemInfo,
  getDiskUsage,
  pruneAll as apiPruneAll,
  pruneImages as apiPruneImages,
  pruneContainers as apiPruneContainers,
  pruneNetworks as apiPruneNetworks,
  pruneVolumes as apiPruneVolumes
} from '../api/docker.js'
import { ElMessage, ElMessageBox } from 'element-plus'
import { formatTime as fmtTime } from '../utils/format.js'

const activeTab = ref('registries')
const loading = ref(false)
const saving = ref(false)
const showCreateRegistryDialog = ref(false)
const isEditing = ref(false)
const registries = ref([])
const systemInfo = ref({})
const systemLoading = ref(false)

// 系统清理相关状态
const diskUsage = ref({})
const diskUsageLoading = ref(false)
const pruneVolumesToo = ref(false)
const pruning = ref(false)
const pruningImages = ref(false)
const pruningContainers = ref(false)
const pruningNetworks = ref(false)
const pruningVolumes = ref(false)

const registryForm = ref({
  id: '',
  name: '',
  url: '',
  username: '',
  password: '',
  isDefault: false
})

const registryFormRef = ref()

const registryRules = {
  name: [
    { required: true, message: $t('form.required'), trigger: 'blur' }
  ],
  url: [
    { required: true, message: $t('form.required'), trigger: 'blur' }
  ]
}

const refreshRegistries = async () => {
  loading.value = true
  try {
    const response = await getRegistries()
    if (response.data.code === 200) {
      registries.value = response.data.data
    } else {
      throw new Error(response.data.message || $t('registry.listFailed'))
    }
  } catch (error) {
    ElMessage.error($t('registry.listFailed'))
  } finally {
    loading.value = false
  }
}

const formatTime = (timestamp) => fmtTime(timestamp)

const formatBytes = (bytes) => {
  if (!bytes && bytes !== 0) return '-'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let size = Number(bytes)
  let unit = 0
  while (size >= 1024 && unit < units.length - 1) {
    size /= 1024
    unit++
  }
  return `${size.toFixed(2)} ${units[unit]}`
}

const refreshSystemInfo = async () => {
  systemLoading.value = true
  try {
    const response = await getSystemInfo()
    if (response.data.code === 200) {
      systemInfo.value = response.data.data || {}
    } else {
      throw new Error(response.data.message || $t('system.getFailed'))
    }
  } catch (error) {
    ElMessage.error($t('system.getFailed'))
  } finally {
    systemLoading.value = false
  }
}

const refreshDiskUsage = async () => {
  diskUsageLoading.value = true
  try {
    const response = await getDiskUsage()
    if (response.data.code === 200) {
      diskUsage.value = response.data.data || {}
    }
  } catch (error) {
    ElMessage.error($t('cleanup.getFailed'))
  } finally {
    diskUsageLoading.value = false
  }
}

const handlePruneAll = async () => {
  try {
    await ElMessageBox.confirm(
      $t('cleanup.confirmPruneAll'),
      $t('common.confirm'),
      { type: 'warning' }
    )
    pruning.value = true
    const response = await apiPruneAll(pruneVolumesToo.value)
    if (response.data.code === 200) {
      const data = response.data.data
      ElMessage.success($t('cleanup.pruneSuccess', { 
        space: formatBytes((data.containerSpaceReclaimed || 0) + (data.imageSpaceReclaimed || 0) + (data.volumeSpaceReclaimed || 0))
      }))
      await refreshDiskUsage()
    }
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error($t('cleanup.pruneFailed'))
    }
  } finally {
    pruning.value = false
  }
}

const handlePruneImages = async () => {
  pruningImages.value = true
  try {
    const response = await apiPruneImages()
    if (response.data.code === 200) {
      ElMessage.success($t('cleanup.imagesCleared'))
      await refreshDiskUsage()
    }
  } catch (error) {
    ElMessage.error($t('cleanup.pruneFailed'))
  } finally {
    pruningImages.value = false
  }
}

const handlePruneContainers = async () => {
  pruningContainers.value = true
  try {
    const response = await apiPruneContainers()
    if (response.data.code === 200) {
      ElMessage.success($t('cleanup.containersCleared'))
      await refreshDiskUsage()
    }
  } catch (error) {
    ElMessage.error($t('cleanup.pruneFailed'))
  } finally {
    pruningContainers.value = false
  }
}

const handlePruneNetworks = async () => {
  pruningNetworks.value = true
  try {
    const response = await apiPruneNetworks()
    if (response.data.code === 200) {
      ElMessage.success($t('cleanup.networksCleared'))
      await refreshDiskUsage()
    }
  } catch (error) {
    ElMessage.error($t('cleanup.pruneFailed'))
  } finally {
    pruningNetworks.value = false
  }
}

const handlePruneVolumes = async () => {
  try {
    await ElMessageBox.confirm(
      $t('cleanup.confirmPruneVolumes'),
      $t('common.confirm'),
      { type: 'warning' }
    )
    pruningVolumes.value = true
    const response = await apiPruneVolumes()
    if (response.data.code === 200) {
      ElMessage.success($t('cleanup.volumesCleared'))
      await refreshDiskUsage()
    }
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error($t('cleanup.pruneFailed'))
    }
  } finally {
    pruningVolumes.value = false
  }
}

const editRegistry = (registry) => {
  isEditing.value = true
  registryForm.value = { ...registry, password: '' }
  showCreateRegistryDialog.value = true
}

const saveRegistry = async () => {
  try {
    await registryFormRef.value.validate()
    saving.value = true
    
    if (isEditing.value) {
      await apiUpdateRegistry(registryForm.value.id, registryForm.value)
      ElMessage.success($t('registry.updateSuccess'))
    } else {
      await apiCreateRegistry(registryForm.value)
      ElMessage.success($t('registry.createSuccess'))
    }
    
    showCreateRegistryDialog.value = false
    resetRegistryForm()
    await refreshRegistries()
  } catch (error) {
    ElMessage.error($t('registry.saveFailed', { msg: error.message }))
  } finally {
    saving.value = false
  }
}

const deleteRegistry = async (registry) => {
  try {
    await ElMessageBox.confirm(
      $t('registry.confirmDelete', { name: registry.name }),
      $t('common.confirm'),
      { type: 'warning' }
    )
    
    await apiDeleteRegistry(registry.id)
    ElMessage.success($t('registry.deleteSuccess'))
    await refreshRegistries()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error($t('registryDelete.deleteFailed', { msg: error.message }))
    }
  }
}

const resetRegistryForm = () => {
  isEditing.value = false
  registryForm.value = {
    id: '',
    name: '',
    url: '',
    username: '',
    password: '',
    isDefault: false
  }
  registryFormRef.value?.resetFields()
}

onMounted(async () => {
  await Promise.all([
    refreshRegistries(),
    refreshSystemInfo(),
    refreshDiskUsage()
  ])
})
</script>

<style scoped>
.settings {
  padding: 0;
}

.registries-section {
  padding: 0;
}

.toolbar {
  margin-bottom: 16px;
  display: flex;
  gap: 12px;
}

.el-button-group {
  display: flex;
  gap: 4px;
}

.system-section {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.system-card :deep(.el-descriptions__title) {
  font-weight: 600;
}

.cleanup-section {
  padding: 0;
}

.disk-usage-item {
  padding: 16px;
  background: #f9fafb;
  border-radius: 12px;
}

.prune-card {
  border-radius: 12px;
}
</style>