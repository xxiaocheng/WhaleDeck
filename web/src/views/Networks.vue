<template>
  <div class="networks">
    <div class="toolbar">
      <el-button type="primary" @click="showCreateDialog = true">
        <el-icon><Plus /></el-icon>
        创建网络
      </el-button>
      <el-button @click="refreshNetworks">
        <el-icon><Refresh /></el-icon>
        刷新
      </el-button>
    </div>

    <el-card>
      <el-table :data="networks" v-loading="loading" style="width: 100%">
        <el-table-column label="网络名称" prop="name" min-width="200" />
        <el-table-column label="网络 ID" prop="id" width="120" />
        <el-table-column label="驱动" prop="driver" width="100" />
        <el-table-column label="范围" prop="scope" width="100" />
        <el-table-column label="创建时间" width="200">
          <template #default="scope">
            {{ formatTime(scope.row.created) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="120" fixed="right">
          <template #default="scope">
            <el-button
              type="danger"
              size="small"
              @click="deleteNetwork(scope.row)"
              :disabled="['bridge', 'host', 'none'].includes(scope.row.name)"
            >
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- 创建网络对话框 -->
    <el-dialog v-model="showCreateDialog" title="创建网络" width="500px">
      <el-form :model="createForm" label-width="100px">
        <el-form-item label="网络名称">
          <el-input v-model="createForm.name" placeholder="输入网络名称" />
        </el-form-item>
        <el-form-item label="驱动">
          <el-select v-model="createForm.driver">
            <el-option label="bridge" value="bridge" />
            <el-option label="host" value="host" />
            <el-option label="overlay" value="overlay" />
          </el-select>
        </el-form-item>
      </el-form>
      
      <template #footer>
        <el-button @click="showCreateDialog = false">取消</el-button>
        <el-button type="primary" @click="createNetwork" :loading="creating">
          创建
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
    ElMessage.error('获取网络列表失败')
  } finally {
    loading.value = false
  }
}

const formatTime = (timestamp) => fmtTime(timestamp)

const createNetwork = async () => {
  try {
    creating.value = true
    await apiCreateNetwork(createForm.value)
    ElMessage.success('网络创建成功')
    showCreateDialog.value = false
    createForm.value = { name: '', driver: 'bridge' }
    await refreshNetworks()
  } catch (error) {
    ElMessage.error(`创建网络失败: ${error.message}`)
  } finally {
    creating.value = false
  }
}

const deleteNetwork = async (network) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除网络 "${network.name}" 吗？`,
      '确认删除',
      { type: 'warning' }
    )
    
    await apiDeleteNetwork(network.id)
    ElMessage.success('网络删除成功')
    await refreshNetworks()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error(`删除网络失败: ${error.message}`)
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