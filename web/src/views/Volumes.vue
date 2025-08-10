<template>
  <div class="volumes">
    <div class="toolbar">
      <el-button type="primary" @click="showCreateDialog = true">
        <el-icon><Plus /></el-icon>
        创建数据卷
      </el-button>
      <el-button @click="refreshVolumes">
        <el-icon><Refresh /></el-icon>
        刷新
      </el-button>
    </div>

    <el-card>
      <el-table :data="volumes" v-loading="loading" style="width: 100%">
        <el-table-column label="数据卷名称" prop="name" min-width="200" />
        <el-table-column label="驱动" prop="driver" width="100" />
        <el-table-column label="挂载点" prop="mountpoint" min-width="300" />
        <el-table-column label="创建时间" width="200">
          <template #default="scope">
            {{ formatTime(scope.row.created) }}
          </template>
        </el-table-column>
        <el-table-column label="使用状态" width="100">
          <template #default="scope">
            <el-tag :type="scope.row.inUse ? 'warning' : 'success'">
              {{ scope.row.inUse ? '使用中' : '未使用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="120" fixed="right">
          <template #default="scope">
            <el-button
              type="danger"
              size="small"
              @click="deleteVolume(scope.row)"
              :disabled="scope.row.inUse"
            >
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- 创建数据卷对话框 -->
    <el-dialog v-model="showCreateDialog" title="创建数据卷" width="500px">
      <el-form :model="createForm" label-width="100px">
        <el-form-item label="数据卷名称">
          <el-input v-model="createForm.name" placeholder="输入数据卷名称" />
        </el-form-item>
        <el-form-item label="驱动">
          <el-select v-model="createForm.driver">
            <el-option label="local" value="local" />
          </el-select>
        </el-form-item>
      </el-form>
      
      <template #footer>
        <el-button @click="showCreateDialog = false">取消</el-button>
        <el-button type="primary" @click="createVolume" :loading="creating">
          创建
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
    ElMessage.error('获取数据卷列表失败')
  } finally {
    loading.value = false
  }
}

const formatTime = (timestamp) => fmtTime(timestamp)

const createVolume = async () => {
  try {
    creating.value = true
    await apiCreateVolume(createForm.value)
    ElMessage.success('数据卷创建成功')
    showCreateDialog.value = false
    createForm.value = { name: '', driver: 'local' }
    await refreshVolumes()
  } catch (error) {
    ElMessage.error(`创建数据卷失败: ${error.message}`)
  } finally {
    creating.value = false
  }
}

const deleteVolume = async (volume) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除数据卷 "${volume.name}" 吗？`,
      '确认删除',
      { type: 'warning' }
    )
    
    await apiDeleteVolume(volume.name)
    ElMessage.success('数据卷删除成功')
    await refreshVolumes()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error(`删除数据卷失败: ${error.message}`)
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