<template>
  <div class="images">
    <!-- 工具栏 -->
    <div class="toolbar">
      <el-button type="primary" @click="showPullDialog = true">
        <el-icon><Download /></el-icon>
        {{ $t('image.pull') }}
      </el-button>
      <el-button @click="refreshImages">
        <el-icon><Refresh /></el-icon>
        {{ $t('common.refresh') }}
      </el-button>
    </div>

    <!-- 镜像列表 -->
    <el-card>
      <el-table :data="images" v-loading="loading" style="width: 100%">
        <el-table-column :label="$t('image.name')" prop="repoTags" min-width="200">
          <template #default="scope">
            <div v-if="scope.row.repoTags && scope.row.repoTags.length > 0">
              <div v-for="tag in scope.row.repoTags" :key="tag">
                {{ tag }}
              </div>
            </div>
            <span v-else class="no-tag">&lt;none&gt;</span>
          </template>
        </el-table-column>
        
        <el-table-column label="ID" prop="id" width="120" />
        
        <el-table-column :label="$t('image.createdAt')" width="200">
          <template #default="scope">
            {{ formatTime(scope.row.created) }}
          </template>
        </el-table-column>
        
        <el-table-column :label="$t('image.size')" width="100">
          <template #default="scope">
            {{ formatBytes(scope.row.size) }}
          </template>
        </el-table-column>
        
        <el-table-column :label="$t('common.actions')" width="280" fixed="right">
          <template #default="scope">
            <el-button-group>
              <el-button type="primary" size="small" @click="createContainerFromImage(scope.row)">
                {{ $t('container.create') }}
              </el-button>
              <el-button type="success" size="small" @click="updateImage(scope.row)" :loading="updatingImages.includes(scope.row.id)">
                {{ $t('image.update') }}
              </el-button>
              <el-button type="danger" size="small" @click="deleteImage(scope.row)">
                {{ $t('image.delete') }}
              </el-button>
            </el-button-group>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- 拉取镜像对话框 -->
    <el-dialog v-model="showPullDialog" :title="$t('image.pull')" width="500px">
      <el-form :model="pullForm" label-width="100px">
        <el-form-item :label="$t('image.name')">
          <el-input
            v-model="pullForm.image"
            :placeholder="'e.g. nginx:latest'"
          />
        </el-form-item>
        <el-form-item label="Registry">
          <el-select v-model="pullForm.registryId" :placeholder="$t('common.name')">
            <el-option label="Docker Hub" value="" />
          </el-select>
        </el-form-item>
      </el-form>
      
      <template #footer>
        <el-button @click="showPullDialog = false">{{ $t('common.cancel') }}</el-button>
        <el-button type="primary" @click="pullImage" :loading="pulling">
          {{ $t('image.pull') }}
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
    ElMessage.success($t('image.pullSuccess'))
    showPullDialog.value = false
    pullForm.value = { image: '', registryId: '' }
    await refreshImages()
  } catch (error) {
    ElMessage.error($t('image.pullFailed', { msg: error.message }))
  } finally {
    pulling.value = false
  }
}

const deleteImage = async (image) => {
  try {
    const imageName = image.repoTags?.[0] || image.id
    await ElMessageBox.confirm(
      $t('image.confirmDelete', { name: imageName }),
      $t('common.confirm'),
      { type: 'warning' }
    )
    
    await apiDeleteImage(image.id)
    ElMessage.success($t('image.deleteSuccess'))
    await refreshImages()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error($t('image.deleteFailed', { msg: error.message }))
    }
  }
}

const updateImage = async (image) => {
  try {
    const imageName = image.repoTags?.[0]
    if (!imageName) {
      ElMessage.error($t('image.noTagUpdate'))
      return
    }
    
    await ElMessageBox.confirm(
      $t('image.confirmUpdate', { name: imageName }),
      $t('common.confirm'),
      { type: 'info' }
    )
    
    updatingImages.value.push(image.id)
    
    try {
      await apiUpdateImage(image.id)
      ElMessage.success($t('image.updateSuccess'))
      await refreshImages()
    } finally {
      const index = updatingImages.value.indexOf(image.id)
      if (index > -1) {
        updatingImages.value.splice(index, 1)
      }
    }
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error($t('image.updateFailed', { msg: error.message }))
    }
  }
}

const router = useRouter()

const createContainerFromImage = (image) => {
  const tag = image?.repoTags && image.repoTags.length > 0 ? image.repoTags[0] : null
  if (!tag) {
    ElMessage.error($t('image.noTagCreate'))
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