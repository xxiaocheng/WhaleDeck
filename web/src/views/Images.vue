<template>
  <div class="images">
    <!-- 工具栏 -->
    <div class="toolbar">
      <el-button type="primary" @click="showPullDialog = true">
        <el-icon><Download /></el-icon>
        拉取镜像
      </el-button>
      <el-button @click="refreshImages">
        <el-icon><Refresh /></el-icon>
        刷新
      </el-button>
    </div>

    <!-- 镜像列表 -->
    <el-card>
      <el-table :data="images" v-loading="loading" style="width: 100%">
        <el-table-column label="镜像名" prop="repoTags" min-width="200">
          <template #default="scope">
            <div v-if="scope.row.repoTags && scope.row.repoTags.length > 0">
              <div v-for="tag in scope.row.repoTags" :key="tag">
                {{ tag }}
              </div>
            </div>
            <span v-else class="no-tag">&lt;none&gt;</span>
          </template>
        </el-table-column>
        
        <el-table-column label="镜像 ID" prop="id" width="120" />
        
        <el-table-column label="创建时间" width="200">
          <template #default="scope">
            {{ formatTime(scope.row.created) }}
          </template>
        </el-table-column>
        
        <el-table-column label="大小" width="100">
          <template #default="scope">
            {{ formatBytes(scope.row.size) }}
          </template>
        </el-table-column>
        
        <el-table-column label="操作" width="280" fixed="right">
          <template #default="scope">
            <el-button-group>
              <el-button type="primary" size="small" @click="createContainerFromImage(scope.row)">
                创建容器
              </el-button>
              <el-button type="success" size="small" @click="updateImage(scope.row)" :loading="updatingImages.includes(scope.row.id)">
                更新
              </el-button>
              <el-button type="danger" size="small" @click="deleteImage(scope.row)">
                删除
              </el-button>
            </el-button-group>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- 拉取镜像对话框 -->
    <el-dialog v-model="showPullDialog" title="拉取镜像" width="500px">
      <el-form :model="pullForm" label-width="100px">
        <el-form-item label="镜像名称">
          <el-input
            v-model="pullForm.image"
            placeholder="例如: nginx:latest"
          />
        </el-form-item>
        <el-form-item label="镜像源">
          <el-select v-model="pullForm.registryId" placeholder="选择镜像源">
            <el-option label="Docker Hub" value="" />
          </el-select>
        </el-form-item>
      </el-form>
      
      <template #footer>
        <el-button @click="showPullDialog = false">取消</el-button>
        <el-button type="primary" @click="pullImage" :loading="pulling">
          拉取
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { formatTime as fmtTime } from '../utils/format.js'
import { useDockerStore } from '../stores/docker.js'
import { pullImage as apiPullImage, deleteImage as apiDeleteImage, updateImage as apiUpdateImage } from '../api/docker.js'
import { ElMessage, ElMessageBox } from 'element-plus'

const dockerStore = useDockerStore()

const loading = ref(false)
const pulling = ref(false)
const showPullDialog = ref(false)
const updatingImages = ref([])

const pullForm = ref({
  image: '',
  registryId: ''
})

const images = computed(() => dockerStore.images)

const refreshImages = async () => {
  loading.value = true
  try {
    await dockerStore.fetchImages()
  } finally {
    loading.value = false
  }
}

const formatTime = (timestamp) => fmtTime(timestamp)

const formatBytes = (bytes) => {
  if (!bytes) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i]
}

const pullImage = async () => {
  try {
    pulling.value = true
    await apiPullImage({ image: pullForm.value.image })
    ElMessage.success('镜像拉取成功')
    showPullDialog.value = false
    pullForm.value = { image: '', registryId: '' }
    await refreshImages()
  } catch (error) {
    ElMessage.error(`拉取镜像失败: ${error.message}`)
  } finally {
    pulling.value = false
  }
}

const deleteImage = async (image) => {
  try {
    const imageName = image.repoTags?.[0] || image.id
    await ElMessageBox.confirm(
      `确定要删除镜像 "${imageName}" 吗？`,
      '确认删除',
      { type: 'warning' }
    )
    
    await apiDeleteImage(image.id)
    ElMessage.success('镜像删除成功')
    await refreshImages()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error(`删除镜像失败: ${error.message}`)
    }
  }
}

const updateImage = async (image) => {
  try {
    const imageName = image.repoTags?.[0]
    if (!imageName) {
      ElMessage.error('无法更新没有标签的镜像')
      return
    }
    
    await ElMessageBox.confirm(
      `确定要更新镜像 "${imageName}" 吗？这将拉取最新版本。`,
      '确认更新',
      { type: 'info' }
    )
    
    updatingImages.value.push(image.id)
    
    try {
      await apiUpdateImage(image.id)
      ElMessage.success('镜像更新成功')
      await refreshImages()
    } finally {
      const index = updatingImages.value.indexOf(image.id)
      if (index > -1) {
        updatingImages.value.splice(index, 1)
      }
    }
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error(`更新镜像失败: ${error.message}`)
    }
  }
}

const router = useRouter()

const createContainerFromImage = (image) => {
  const tag = image?.repoTags && image.repoTags.length > 0 ? image.repoTags[0] : null
  if (!tag) {
    ElMessage.error('该镜像没有标签，无法预填创建，请先为镜像打标签')
    return
  }
  router.push({ name: 'Containers', query: { fromImage: tag } })
}

onMounted(async () => {
  await refreshImages()
})
</script>

<style scoped>
.images {
  padding: 0;
}

.toolbar {
  margin-bottom: 16px;
  display: flex;
  gap: 12px;
}

.no-tag {
  color: #c0c4cc;
  font-style: italic;
}

.el-button-group {
  display: flex;
  gap: 4px;
}
</style>