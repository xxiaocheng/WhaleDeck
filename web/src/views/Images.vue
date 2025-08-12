<template>
  <div class="images">
    <!-- 工具栏 -->
    <div class="toolbar">
      <el-button type="primary" @click="showPullDialog = true">
        <el-icon><Download /></el-icon>
        {{ $t('image.pull') }}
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

        <el-table-column :label="$t('common.status')" width="180">
          <template #default="scope">
            <template v-if="scope.row.status === 'pulling'">
              <el-progress :percentage="scope.row.progress || 0" :text-inside="true" :stroke-width="16" status="success" />
            </template>
            <template v-else-if="scope.row.status === 'failed'">
              <!-- <el-tag type="danger">{{ $t('common.failed') }}</el-tag> -->
              <!-- 鼠标悬浮在失败标签上显示失败原因 -->
              <el-tooltip :content="scope.row.message" placement="top">
                <el-tag type="danger">{{ $t('common.failed') }}</el-tag>
              </el-tooltip>
            </template>
            <template v-else>
              <el-tag type="success">{{ $t('common.available') }}</el-tag>
            </template>
          </template>
        </el-table-column>
        
        <el-table-column :label="$t('common.actions')" width="280" fixed="right">
          <template #default="scope">
            <el-button-group>
              <el-button type="primary" size="small" @click="createContainerFromImage(scope.row)" :disabled="scope.row.status === 'pulling'">
                {{ $t('container.create') }}
              </el-button>
              <el-button type="success" size="small" @click="updateImage(scope.row)" :loading="updatingImages.includes(scope.row.id)" :disabled="scope.row.status === 'pulling'">
                {{ $t('image.update') }}
              </el-button>
              <el-button type="danger" size="small" @click="deleteImage(scope.row)" :disabled="scope.row.status === 'pulling'">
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

    <!-- 拉取进度小窗口：关闭不影响后端拉取 -->
    <el-dialog
      v-model="showPullProgress"
      :title="$t('image.pull')"
      width="420px"
      :close-on-click-modal="false"
      :close-on-press-escape="true"
    >
      <div class="pull-progress">
        <div class="line"><span>{{ $t('image.name') }}:</span> <b>{{ pullProgressState.image }}</b></div>
        <el-progress
          :percentage="pullProgressState.progress || 0"
          :text-inside="true"
          :stroke-width="16"
          :status="pullProgressState.status === 'failed' ? 'exception' : (pullProgressState.progress === 100 ? 'success' : undefined)"
        />
        <div v-if="pullProgressState.message" class="msg">{{ pullProgressState.message }}</div>
      </div>

      <template #footer>
        <el-button @click="showPullProgress = false">{{ $t('image.backgroundPull') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { formatTime as fmtTime } from '../utils/format.js'
import { useDockerStore } from '../stores/docker.js'
import { pullImage as apiPullImage, deleteImage as apiDeleteImage, updateImage as apiUpdateImage, streamImagePull, getImagePull } from '../api/docker.js'
import { ElMessage, ElMessageBox } from 'element-plus'
import { t as $t } from '../utils/i18n'

const dockerStore = useDockerStore()

const loading = ref(false)
const pulling = ref(false)
const showPullDialog = ref(false)
const showPullProgress = ref(false)
const updatingImages = ref([])
const pullProgressState = ref({ image: '', progress: 0, status: 'pulling', message: '' })
const activePullId = ref('')
const pullWs = ref(null)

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
    activePullId.value = pullId
    // 立刻显示一个临时拉取中条目（避免等待下一次刷新）
    dockerStore.images.unshift({ id: '-', repoTags: [pullForm.value.image], created: new Date().toISOString(), size: 0, labels: {}, status: 'pulling', progress: 0, pullId })

    // 打开进度窗口并订阅 WS
    showPullProgress.value = true
    pullProgressState.value = { image: pullForm.value.image, progress: 0, status: 'pulling', message: '' }
    const ws = streamImagePull(pullId, (msg) => {
      if (msg.type === 'progress') {
        // 更新小窗口
        pullProgressState.value = { image: msg.image || pullProgressState.value.image, progress: msg.progress ?? pullProgressState.value.progress, status: msg.status || pullProgressState.value.status, message: msg.message || '' }
        const idx = dockerStore.images.findIndex(im => (im.pullId === pullId) || (im.repoTags?.[0] === pullForm.value.image && im.status === 'pulling'))
        if (idx > -1) {
          dockerStore.images[idx] = { ...dockerStore.images[idx], progress: msg.progress, status: msg.status, message: msg.message }
        }
      } else if (msg.type === 'end') {
        // 完成后刷新列表，获取真实镜像
        const status = pullProgressState.value.status
        if (status === 'success') {
          ElMessage.success($t('image.pullSuccess'))
          showPullProgress.value = false
        } else if (status === 'failed') {
          ElMessage.error($t('image.pullFailed', { msg: pullProgressState.value.message || 'failed' }))
          // 失败时保留窗口，便于查看原因；用户可自行关闭
        }
        refreshImages()
        // 主动关闭本次 WS
        try { ws.close() } catch (e) {}
        pullWs.value = null
      }
    }, (err) => {
      // WS 出错时回退到 HTTP 轮询一次
      setTimeout(async () => {
        try {
          const r = await getImagePull(pullId)
          const data = r.data.data
          const idx = dockerStore.images.findIndex(im => im.pullId === pullId)
          if (idx > -1) dockerStore.images[idx] = { ...dockerStore.images[idx], progress: data.progress, status: data.status, message: data.message }
          // 同步到小窗口
          pullProgressState.value = { image: pullProgressState.value.image, progress: data.progress ?? pullProgressState.value.progress, status: data.status || pullProgressState.value.status, message: data.message || '' }
        } catch (e) {}
      }, 1000)
    }, () => {/* ignore */})

    pullWs.value = ws
    // 关闭输入窗口，转到进度小窗
    showPullDialog.value = false
    pullForm.value = { image: '', registryId: '' }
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