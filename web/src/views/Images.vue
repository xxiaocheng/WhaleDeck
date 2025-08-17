<template>
  <div class="images">
    <!-- 工具栏 -->
    <div class="toolbar">
      <el-button type="primary" @click="showPullDialog = true">
        <el-icon><Download /></el-icon>
        {{ $t('image.pull') }}
      </el-button>
      <el-button type="success" @click="showImportDialog = true">
        <el-icon><Upload /></el-icon>
        {{ $t('image.load') }}
      </el-button>
      <el-button @click="refreshImages" :loading="loading">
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
        <!-- 如果ID以pull-开头，则显示 - ，否则显示ID -->
        <el-table-column label="ID" prop="id" width="120">
          <template #default="scope">
            <span v-if="scope.row.id.startsWith('pull-')">
              -
            </span>
            <span v-else>
              {{ scope.row.id }}
            </span>
          </template>
        </el-table-column>
        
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

        <el-table-column :label="$t('common.status')" width="180">
          <template #default="scope">
            <template v-if="scope.row.status === 'pulling'">
              <el-tag type="info">{{ $t('image.pulling') }}</el-tag>
            </template>
            <template v-else-if="scope.row.status === 'updating'">
              <el-progress :percentage="scope.row.progress || 0" :text-inside="true" :stroke-width="16" status="warning" />
            </template>
            <template v-else-if="scope.row.status === 'failed'">
              <!-- 鼠标悬浮在失败标签上显示失败原因 -->
              <el-tooltip :content="scope.row.message" placement="top">
                <el-tag type="danger">{{ $t('common.failed') }}</el-tag>
              </el-tooltip>
            </template>
            <template v-else-if="scope.row.status === 'has-update'">
              <el-tag type="warning">{{ $t('image.hasUpdate') }}</el-tag>
            </template>
            <template v-else-if="scope.row.status === 'available'">
              <el-tag type="success">{{ $t('common.available') }}</el-tag>
            </template>
            <template v-else>
              <el-tag>{{ scope.row.status }}</el-tag>
            </template>
          </template>
        </el-table-column>
        
        <el-table-column :label="$t('common.actions')" width="360" fixed="right">
          <template #default="scope">
            <el-button-group>
              <el-button type="primary" size="small" @click="createContainerFromImage(scope.row)" :disabled="!isContainerCreatable(scope.row)">
                {{ $t('container.create') }}
              </el-button>
              <el-button type="info" size="small" @click="saveImage(scope.row)" :disabled="!isImageExportable(scope.row)">
                {{ $t('image.save') }}
              </el-button>
              <el-button type="success" size="small" @click="updateImage(scope.row)" :loading="updatingImages.includes(scope.row.id)" :disabled="!isImageUpdatable(scope.row)">
                {{ $t('image.update') }}
              </el-button>
              <el-button type="danger" size="small" @click="deleteImage(scope.row)" :disabled="!isImageDeletable(scope.row)">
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
        <!-- <el-form-item label="Registry">
          <el-select v-model="pullForm.registryId" :placeholder="$t('common.name')">
            <el-option label="Docker Hub" value="" />
          </el-select>
        </el-form-item> -->
      </el-form>
      
      <template #footer>
        <el-button @click="showPullDialog = false">{{ $t('common.cancel') }}</el-button>
        <el-button type="primary" @click="pullImage" :loading="pulling">
          {{ $t('image.pull') }}
        </el-button>
      </template>
    </el-dialog>

    <!-- 加载镜像对话框 -->
    <el-dialog v-model="showImportDialog" :title="$t('image.load')" width="600px">
      <el-form label-width="120px">
        <el-form-item :label="$t('image.file')">
          <el-upload
            ref="uploadRef"
            :auto-upload="false"
            :show-file-list="true"
            :limit="1"
            accept=".tar,.tar.gz"
            @change="handleFileChange"
          >
            <el-button type="primary">
              <el-icon><Upload /></el-icon>
              {{ $t('image.selectFile') }}
            </el-button>
            <template #tip>
              <div class="el-upload__tip">
                {{ $t('image.loadFileHint') }}
              </div>
            </template>
          </el-upload>
        </el-form-item>
      </el-form>
      
      <template #footer>
        <el-button @click="showImportDialog = false">{{ $t('common.cancel') }}</el-button>
        <el-button type="primary" @click="loadImage" :loading="importing">
          {{ $t('image.load') }}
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
import { pullImage as apiPullImage, deleteImage as apiDeleteImage, updateImage as apiUpdateImage, getUpdateTask, loadImage as apiLoadImage, saveImage as apiSaveImage } from '../api/docker.js'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Download, Refresh, Upload } from '@element-plus/icons-vue'
import { t as $t } from '../utils/i18n'

const dockerStore = useDockerStore()

const loading = ref(false)
const pulling = ref(false)
const importing = ref(false)
const showPullDialog = ref(false)
const showImportDialog = ref(false)
const updatingImages = ref([])
const uploadRef = ref(null)
const selectedFile = ref(null)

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
    const resp = await apiPullImage({ image: pullForm.value.image })
    if (resp.data.code !== 200) throw new Error(resp.data.message || 'pull failed')
    const pullId = resp.data.data.pullId
    
    // 立刻显示一个临时拉取中条目
    dockerStore.images.unshift({ 
      id: 'pull-' + pullId, 
      repoTags: [pullForm.value.image], 
      created: new Date().toISOString(), 
      size: 0, 
      labels: {}, 
      status: 'pulling', 
      pullId 
    })

    ElMessage.info($t('image.pullStarted'))
    
    // 关闭输入窗口
    showPullDialog.value = false
    pullForm.value = { image: '', registryId: '' }
    
    // 定期刷新列表检查拉取状态
    setTimeout(() => {
      refreshImages()
    }, 2000)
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
    
    // 询问用户是否重启相关容器
    const restartContainers = await ElMessageBox.confirm(
      $t('image.updateConfirmWithRestart', { name: imageName }),
      $t('image.updateOptions'),
      {
        type: 'info',
        distinguishCancelAndClose: true,
        confirmButtonText: $t('image.updateAndRestart'),
        cancelButtonText: $t('image.updateOnly'),
        customClass: 'image-update-confirm'
      }
    ).then(() => true).catch((action) => {
      if (action === 'cancel') {
        return false // 用户选择只更新不重启
      }
      throw action // 用户关闭对话框
    })
    
    updatingImages.value.push(image.id)
    
    try {
      const response = await apiUpdateImage(image.id, { restartContainers })
      const updateResult = response.data.data
      
      if (updateResult.status === 'timeout' || updateResult.backgroundTask) {
        // 超时或后台任务，显示后台更新提示
        ElMessage.info($t('image.updateInBackground'))
        
        // 如果有任务ID，可以轮询状态
        if (updateResult.updateId) {
          pollUpdateStatus(updateResult.updateId, image.id)
        }
      } else if (updateResult.status === 'success') {
        ElMessage.success($t('image.updateSuccess'))
      } else if (updateResult.status === 'failed') {
        ElMessage.error($t('image.updateFailed', { msg: updateResult.message }))
      } else if (updateResult.status === 'updating') {
        ElMessage.info($t('image.updateStarted'))
      }
      
      await refreshImages()
    } finally {
      const index = updatingImages.value.indexOf(image.id)
      if (index > -1) {
        updatingImages.value.splice(index, 1)
      }
    }
  } catch (error) {
    if (error !== 'cancel' && error !== 'close') {
      ElMessage.error($t('image.updateFailed', { msg: error.message || error }))
    }
  }
}

// 轮询更新状态
const pollUpdateStatus = async (taskId, imageId) => {
  const pollInterval = setInterval(async () => {
    try {
      const response = await getUpdateTask(taskId)
      const task = response.data.data
      
      if (task.status === 'success') {
        ElMessage.success($t('image.updateSuccess'))
        clearInterval(pollInterval)
        await refreshImages()
      } else if (task.status === 'failed') {
        ElMessage.error($t('image.updateFailed', { msg: task.message }))
        clearInterval(pollInterval)
      }
      // 继续轮询如果状态还是 'updating'
    } catch (error) {
      console.error('轮询更新状态失败:', error)
      clearInterval(pollInterval)
    }
  }, 3000) // 每3秒轮询一次
  
  // 最多轮询5分钟
  setTimeout(() => {
    clearInterval(pollInterval)
  }, 5 * 60 * 1000)
}

const router = useRouter()

// 按钮状态判断函数
const isContainerCreatable = (image) => {
  // 只有可用状态或有更新状态的镜像才能创建容器
  return image.status === 'available' || image.status === 'has-update'
}

const isImageUpdatable = (image) => {
  // 只有有更新状态的镜像才能更新
  return image.status === 'has-update'
}

const isImageDeletable = (image) => {
  // 拉取中和更新中的镜像不能删除
  return image.status !== 'pulling' && image.status !== 'updating'
}

const isImageExportable = (image) => {
  // 只有可用状态或有更新状态的镜像才能导出
  return image.status === 'available' || image.status === 'has-update'
}

const createContainerFromImage = (image) => {
  const tag = image?.repoTags && image.repoTags.length > 0 ? image.repoTags[0] : null
  if (!tag) {
    ElMessage.error($t('image.noTagCreate'))
    return
  }
  router.push({ name: 'Containers', query: { fromImage: tag } })
}

// 保存镜像
const saveImage = async (image) => {
  try {
    ElMessage.info($t('image.saveStarted'))
    
    const response = await apiSaveImage(image.id)
    
    // 创建下载链接
    const blob = new Blob([response.data], { type: 'application/tar' })
    const url = window.URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    
    // 生成文件名
    let filename = 'image.tar'
    if (image.repoTags && image.repoTags.length > 0) {
      const tag = image.repoTags[0]
      filename = tag.replace(/[:/]/g, '-') + '.tar'
    } else {
      filename = image.id + '-image.tar'
    }
    
    link.download = filename
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
    window.URL.revokeObjectURL(url)
    
    ElMessage.success($t('image.saveSuccess'))
  } catch (error) {
    ElMessage.error($t('image.saveFailed', { msg: error.message }))
  }
}


// 处理文件选择
const handleFileChange = (file) => {
  selectedFile.value = file.raw
}

// 加载镜像
const loadImage = async () => {
  try {
    importing.value = true
    
    // 仅支持文件上传模式
    if (!selectedFile.value) {
      ElMessage.error($t('image.selectFileFirst'))
      return
    }
    
    const formData = new FormData()
    formData.append('file', selectedFile.value)
    
    const response = await apiLoadImage(formData)
    if (response.data.code !== 200) {
      throw new Error(response.data.message || 'load failed')
    }
    
    ElMessage.success($t('image.loadSuccess'))
    
    // 关闭对话框并刷新列表
    showImportDialog.value = false
    await refreshImages()
    
  } catch (error) {
    ElMessage.error($t('image.loadFailed', { msg: error.message }))
  } finally {
    importing.value = false
  }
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