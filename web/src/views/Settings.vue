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
        <div class="system-section">
          <el-card class="system-card" v-loading="systemLoading">
            <el-descriptions :title="$t('system.versions')" :column="2" border>
              <el-descriptions-item :label="$t('system.dockerVersion')">
                {{ systemInfo.dockerVersion || '-' }}
              </el-descriptions-item>
              <el-descriptions-item :label="$t('system.apiVersion')">
                {{ systemInfo.apiVersion || '-' }}
              </el-descriptions-item>
              <el-descriptions-item :label="$t('system.goVersion')">
                {{ systemInfo.goVersion || '-' }}
              </el-descriptions-item>
            </el-descriptions>
          </el-card>

          <el-card class="system-card" v-loading="systemLoading">
            <el-descriptions :title="$t('system.hostInfo')" :column="2" border>
              <el-descriptions-item :label="$t('system.os')">
                {{ systemInfo.os || '-' }}
              </el-descriptions-item>
              <el-descriptions-item :label="$t('system.arch')">
                {{ systemInfo.arch || '-' }}
              </el-descriptions-item>
              <el-descriptions-item :label="$t('system.kernel')">
                {{ systemInfo.kernelVersion || '-' }}
              </el-descriptions-item>
              <el-descriptions-item :label="$t('system.cpus')">
                {{ systemInfo.cpus ?? '-' }}
              </el-descriptions-item>
              <el-descriptions-item :label="$t('system.totalMemory')">
                {{ formatBytes(systemInfo.totalMemory) }}
              </el-descriptions-item>
            </el-descriptions>
          </el-card>

          <el-card class="system-card" v-loading="systemLoading">
            <el-descriptions :title="$t('system.objects')" :column="3" border>
              <el-descriptions-item :label="$t('system.containersTotal')">
                {{ systemInfo.containerCount ?? '-' }}
              </el-descriptions-item>
              <el-descriptions-item :label="$t('system.running')">
                {{ systemInfo.runningCount ?? '-' }}
              </el-descriptions-item>
              <el-descriptions-item :label="$t('system.stopped')">
                {{ systemInfo.stoppedCount ?? '-' }}
              </el-descriptions-item>
              <el-descriptions-item :label="$t('system.images')">
                {{ systemInfo.imageCount ?? '-' }}
              </el-descriptions-item>
            </el-descriptions>
          </el-card>

          <el-card class="system-card" v-loading="systemLoading">
            <el-descriptions :title="$t('system.runtime')" :column="2" border>
              <el-descriptions-item :label="$t('system.defaultRegistry')">
                {{ systemInfo.registry || '-' }}
              </el-descriptions-item>
              <el-descriptions-item :label="$t('system.driver')">
                {{ systemInfo.driver || '-' }}
              </el-descriptions-item>
              <el-descriptions-item :label="$t('system.plugins')">
                <template #default>
                  <el-tag v-for="p in (systemInfo.plugins || [])" :key="p" size="small" style="margin-right:6px">{{ p }}</el-tag>
                  <span v-if="!systemInfo.plugins || systemInfo.plugins.length === 0">-</span>
                </template>
              </el-descriptions-item>
            </el-descriptions>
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
import { Plus, RefreshCw } from 'lucide-vue-next'
import { t as $t } from '@/utils/i18n'
import {
  getRegistries,
  createRegistry as apiCreateRegistry,
  updateRegistry as apiUpdateRegistry,
  deleteRegistry as apiDeleteRegistry,
  getSystemInfo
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
    refreshSystemInfo()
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
</style>