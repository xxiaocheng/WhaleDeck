<template>
  <div class="networks">
    <div class="toolbar">
      <el-button type="primary" @click="showCreateDialog = true">
        <el-icon><Plus /></el-icon>
        {{ $t('network.create') }}
      </el-button>
      <el-button @click="refreshNetworks" :loading="loading">
        <el-icon><Refresh /></el-icon>
        {{ $t('common.refresh') }}
      </el-button>
    </div>

    <el-card>
      <el-table :data="networks" v-loading="loading" style="width: 100%">
        <el-table-column :label="$t('network.name')" prop="name" min-width="200" />
        <el-table-column label="ID" prop="id" width="120" />
        <el-table-column :label="$t('network.driver')" prop="driver" width="100" />
        <el-table-column :label="$t('network.scope')" prop="scope" width="100" />
        <el-table-column :label="$t('network.createdAt')" width="200">
          <template #default="scope">
            {{ formatTime(scope.row.created) }}
          </template>
        </el-table-column>
        <el-table-column :label="$t('common.actions')" width="120" fixed="right">
          <template #default="scope">
            <el-button
              type="danger"
              size="small"
              @click="deleteNetwork(scope.row)"
              :disabled="['bridge', 'host', 'none'].includes(scope.row.name)"
            >
              {{ $t('common.delete') }}
            </el-button>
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
import { t as $t } from '../utils/i18n'


const loading = ref(false)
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
    const response = await getNetworks()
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

.toolbar {
  margin-bottom: 16px;
  display: flex;
  gap: 12px;
}
</style>