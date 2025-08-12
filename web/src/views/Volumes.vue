<template>
  <div class="volumes">
    <div class="toolbar">
      <el-button type="primary" @click="showCreateDialog = true">
        <el-icon><Plus /></el-icon>
        {{ $t('volume.create') }}
      </el-button>
      <el-button @click="refreshVolumes" :loading="loading">
        <el-icon><Refresh /></el-icon>
        {{ $t('common.refresh') }}
      </el-button>
    </div>

    <el-card>
      <el-table :data="volumes" v-loading="loading" style="width: 100%">
        <el-table-column :label="$t('volume.name')" prop="name" min-width="200" />
        <el-table-column :label="$t('volume.driver')" prop="driver" width="100" />
        <el-table-column :label="$t('volume.mountpoint')" prop="mountpoint" min-width="300" />
        <el-table-column :label="$t('volume.createdAt')" width="200">
          <template #default="scope">
            {{ formatTime(scope.row.created) }}
          </template>
        </el-table-column>
        <el-table-column :label="$t('volume.inUse')" width="100">
          <template #default="scope">
            <el-tag :type="scope.row.inUse ? 'warning' : 'success'">
              {{ scope.row.inUse ? $t('volume.using') : $t('volume.notUsing') }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column :label="$t('common.actions')" width="120" fixed="right">
          <template #default="scope">
            <el-button
              type="danger"
              size="small"
              @click="deleteVolume(scope.row)"
              :disabled="scope.row.inUse"
            >
              {{ $t('common.delete') }}
            </el-button>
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

const loading = ref(false)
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
    const response = await getVolumes()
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

.toolbar {
  margin-bottom: 16px;
  display: flex;
  gap: 12px;
}
</style>