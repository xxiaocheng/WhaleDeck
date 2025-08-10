<template>
  <div class="settings">
    <el-tabs v-model="activeTab">
      <el-tab-pane label="镜像源管理" name="registries">
        <div class="registries-section">
          <div class="toolbar">
            <el-button type="primary" @click="showCreateRegistryDialog = true">
              <el-icon><Plus /></el-icon>
              添加镜像源
            </el-button>
            <el-button @click="refreshRegistries">
              <el-icon><Refresh /></el-icon>
              刷新
            </el-button>
          </div>

          <el-card>
            <el-table :data="registries" v-loading="loading" style="width: 100%">
              <el-table-column label="名称" prop="name" min-width="150" />
              <el-table-column label="地址" prop="url" min-width="250" />
              <el-table-column label="用户名" prop="username" width="150" />
              <el-table-column label="默认" width="80">
                <template #default="scope">
                  <el-tag v-if="scope.row.isDefault" type="success">是</el-tag>
                  <span v-else>-</span>
                </template>
              </el-table-column>
              <el-table-column label="创建时间" width="200">
                <template #default="scope">
                  {{ formatTime(scope.row.created) }}
                </template>
              </el-table-column>
              <el-table-column label="操作" width="160" fixed="right">
                <template #default="scope">
                  <el-button-group>
                    <el-button
                      type="primary"
                      size="small"
                      @click="editRegistry(scope.row)"
                    >
                      编辑
                    </el-button>
                    <el-button
                      type="danger"
                      size="small"
                      @click="deleteRegistry(scope.row)"
                      :disabled="scope.row.id === '1'"
                    >
                      删除
                    </el-button>
                  </el-button-group>
                </template>
              </el-table-column>
            </el-table>
          </el-card>
        </div>
      </el-tab-pane>
      
      <el-tab-pane label="系统信息" name="system">
        <div class="system-section">
          <el-card class="system-card" v-loading="systemLoading">
            <el-descriptions title="版本信息" :column="2" border>
              <el-descriptions-item label="Docker 版本">
                {{ systemInfo.dockerVersion || '-' }}
              </el-descriptions-item>
              <el-descriptions-item label="API 版本">
                {{ systemInfo.apiVersion || '-' }}
              </el-descriptions-item>
              <el-descriptions-item label="Go 版本">
                {{ systemInfo.goVersion || '-' }}
              </el-descriptions-item>
            </el-descriptions>
          </el-card>

          <el-card class="system-card" v-loading="systemLoading">
            <el-descriptions title="宿主信息" :column="2" border>
              <el-descriptions-item label="操作系统">
                {{ systemInfo.os || '-' }}
              </el-descriptions-item>
              <el-descriptions-item label="架构">
                {{ systemInfo.arch || '-' }}
              </el-descriptions-item>
              <el-descriptions-item label="内核版本">
                {{ systemInfo.kernelVersion || '-' }}
              </el-descriptions-item>
              <el-descriptions-item label="CPU 核心数">
                {{ systemInfo.cpus ?? '-' }}
              </el-descriptions-item>
              <el-descriptions-item label="内存总量">
                {{ formatBytes(systemInfo.totalMemory) }}
              </el-descriptions-item>
            </el-descriptions>
          </el-card>

          <el-card class="system-card" v-loading="systemLoading">
            <el-descriptions title="对象数量" :column="3" border>
              <el-descriptions-item label="容器总数">
                {{ systemInfo.containerCount ?? '-' }}
              </el-descriptions-item>
              <el-descriptions-item label="运行中">
                {{ systemInfo.runningCount ?? '-' }}
              </el-descriptions-item>
              <el-descriptions-item label="已停止">
                {{ systemInfo.stoppedCount ?? '-' }}
              </el-descriptions-item>
              <el-descriptions-item label="镜像数量">
                {{ systemInfo.imageCount ?? '-' }}
              </el-descriptions-item>
            </el-descriptions>
          </el-card>

          <el-card class="system-card" v-loading="systemLoading">
            <el-descriptions title="运行时" :column="2" border>
              <el-descriptions-item label="默认 Registry">
                {{ systemInfo.registry || '-' }}
              </el-descriptions-item>
              <el-descriptions-item label="存储驱动">
                {{ systemInfo.driver || '-' }}
              </el-descriptions-item>
              <el-descriptions-item label="插件">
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
      :title="isEditing ? '编辑镜像源' : '添加镜像源'"
      width="500px"
    >
      <el-form :model="registryForm" :rules="registryRules" ref="registryFormRef" label-width="100px">
        <el-form-item label="名称" prop="name">
          <el-input v-model="registryForm.name" placeholder="输入镜像源名称" />
        </el-form-item>
        <el-form-item label="地址" prop="url">
          <el-input v-model="registryForm.url" placeholder="例如: https://registry-1.docker.io" />
        </el-form-item>
        <el-form-item label="用户名">
          <el-input v-model="registryForm.username" placeholder="用户名（可选）" />
        </el-form-item>
        <el-form-item label="密码">
          <el-input
            v-model="registryForm.password"
            type="password"
            placeholder="密码（可选）"
          />
        </el-form-item>
        <el-form-item label="设为默认">
          <el-switch v-model="registryForm.isDefault" />
        </el-form-item>
      </el-form>
      
      <template #footer>
        <el-button @click="showCreateRegistryDialog = false">取消</el-button>
        <el-button
          type="primary"
          @click="saveRegistry"
          :loading="saving"
        >
          {{ isEditing ? '更新' : '添加' }}
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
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
    { required: true, message: '请输入镜像源名称', trigger: 'blur' }
  ],
  url: [
    { required: true, message: '请输入镜像源地址', trigger: 'blur' }
  ]
}

const refreshRegistries = async () => {
  loading.value = true
  try {
    const response = await getRegistries()
    if (response.data.code === 200) {
      registries.value = response.data.data
    } else {
      throw new Error(response.data.message || '获取镜像源列表失败')
    }
  } catch (error) {
    ElMessage.error('获取镜像源列表失败')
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
      throw new Error(response.data.message || '获取系统信息失败')
    }
  } catch (error) {
    ElMessage.error('获取系统信息失败')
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
      ElMessage.success('镜像源更新成功')
    } else {
      await apiCreateRegistry(registryForm.value)
      ElMessage.success('镜像源添加成功')
    }
    
    showCreateRegistryDialog.value = false
    resetRegistryForm()
    await refreshRegistries()
  } catch (error) {
    ElMessage.error(`保存镜像源失败: ${error.message}`)
  } finally {
    saving.value = false
  }
}

const deleteRegistry = async (registry) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除镜像源 "${registry.name}" 吗？`,
      '确认删除',
      { type: 'warning' }
    )
    
    await apiDeleteRegistry(registry.id)
    ElMessage.success('镜像源删除成功')
    await refreshRegistries()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error(`删除镜像源失败: ${error.message}`)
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