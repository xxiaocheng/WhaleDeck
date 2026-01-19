<template>
  <div class="images">
    <!-- 工具栏 -->
    <div class="toolbar flex items-center justify-between mb-6">
      <div class="flex gap-3">
        <el-button type="primary" class="!rounded-lg !h-10" @click="showPullDialog = true">
          <Download :size="18" class="mr-2" />
          {{ $t('image.pull') }}
        </el-button>
        <el-button class="!rounded-lg !h-10" @click="showImportDialog = true">
          <Upload :size="18" class="mr-2" />
          {{ $t('image.load') }}
        </el-button>
        <el-button class="!rounded-lg !h-10" @click="refreshImages" :loading="loading">
          <RefreshCw :size="16" class="mr-2" :class="{'animate-spin': loading}" />
          {{ $t('common.refresh') }}
        </el-button>
      </div>
      <div class="flex items-center gap-3">
         <el-input 
          v-model="searchKeyword" 
          :placeholder="$t('common.search')" 
          class="!w-64"
          clearable
          @clear="refreshImages"
          @keyup.enter="refreshImages"
        >
          <template #prefix>
            <Search :size="14" class="text-gray-400" />
          </template>
        </el-input>
      </div>
    </div>

    <!-- 镜像列表 -->
    <el-card shadow="never" class="!border-gray-100 !rounded-xl overflow-hidden shadow-apple-sm">
      <el-table :data="images" v-loading="loading" style="width: 100%" :header-cell-style="{ background: '#F5F5F7', color: '#86868B', fontWeight: '600' }">
        <!-- 镜像名称与 Tag -->
        <el-table-column :label="$t('image.name')" min-width="320">
          <template #default="scope">
            <div class="flex flex-col gap-1">
              <div v-if="scope.row.repoTags && scope.row.repoTags.length > 0">
                 <div v-for="tag in scope.row.repoTags" :key="tag" 
                    class="flex items-center gap-2 cursor-pointer hover:bg-gray-50 rounded -ml-1 pl-1 py-0.5 transition-colors group"
                    @click="inspectImage(scope.row)">
                    <span class="font-medium text-gray-900 truncate group-hover:text-blue-600 transition-colors" :title="tag">{{ formatImageRepo(tag) }}</span>
                    <span class="px-1.5 py-0.5 rounded text-xs font-medium bg-blue-50 text-blue-600 border border-blue-100 font-mono">{{ formatImageTag(tag) }}</span>
                 </div>
              </div>
              <span v-else class="text-gray-400 italic text-sm">&lt;none&gt;</span>
              
              <div class="flex items-center gap-2 mt-0.5">
                <span class="text-xs font-mono text-gray-400 bg-gray-50 px-1.5 py-0.5 rounded border border-gray-100 select-all">
                   {{ scope.row.id.startsWith('sha256:') ? scope.row.id.substring(7, 19) : scope.row.id.substring(0, 12) }}
                </span>
                <el-tooltip v-if="scope.row.status === 'pulling'" content="Pulling..." placement="right">
                   <div class="w-2 h-2 rounded-full bg-blue-500 animate-pulse"></div>
                </el-tooltip>
              </div>
            </div>
          </template>
        </el-table-column>

        <!-- 状态 -->
        <el-table-column :label="$t('common.status')" width="140">
           <template #default="scope">
              <div v-if="scope.row.status === 'pulling'" class="flex items-center gap-2 text-blue-600 text-sm">
                 <RefreshCw :size="14" class="animate-spin" />
                 <span>{{ $t('image.pulling') }}</span>
              </div>
              <div v-else-if="scope.row.status === 'updating'" class="flex items-center gap-2 text-orange-500 text-sm">
                 <RefreshCw :size="14" class="animate-spin" />
                 <span>Running update...</span>
              </div>
              <div v-else-if="scope.row.status === 'failed'" class="flex items-center gap-1 text-red-500 text-sm cursor-help" :title="scope.row.message">
                 <AlertCircle :size="14" />
                 <span>{{ $t('common.failed') }}</span>
              </div>
              <div v-else-if="scope.row.status === 'has-update'" class="flex items-center gap-1 text-orange-500 text-sm">
                 <ArrowUpCircle :size="14" />
                 <span>{{ $t('image.hasUpdate') }}</span>
              </div>
              <div v-else-if="scope.row.status === 'available'" class="flex items-center gap-1 text-green-600 text-sm">
                 <CheckCircle2 :size="14" />
                 <span>{{ $t('common.available') }}</span>
              </div>
               <div v-else class="text-gray-500 text-sm">
                 {{ scope.row.status }}
              </div>
           </template>
        </el-table-column>
        
        <!-- 大小 -->
        <el-table-column :label="$t('image.size')" width="120">
          <template #default="scope">
             <span class="font-mono text-sm text-gray-600">{{ formatBytes(scope.row.size) }}</span>
          </template>
        </el-table-column>

        <!-- 创建时间 -->
        <el-table-column :label="$t('image.createdAt')" width="160">
          <template #default="scope">
            <el-tooltip :content="formatTime(scope.row.created, { format: { dateStyle: 'medium', timeStyle: 'medium' } })">
              <span class="text-sm text-gray-500">{{ formatFromNow(scope.row.created) }}</span>
            </el-tooltip>
          </template>
        </el-table-column>
        
        <!-- 操作 -->
        <el-table-column width="120" fixed="right">
          <template #header>
             <span class="sr-only">{{ $t('common.actions') }}</span>
          </template>
          <template #default="scope">
             <div class="flex items-center justify-end gap-1">
                <el-tooltip :content="$t('container.create')" :enterable="false">
                   <button class="p-1.5 text-blue-600 hover:bg-blue-50 rounded-lg transition-colors" 
                   @click="createContainerFromImage(scope.row)" :disabled="!isContainerCreatable(scope.row)">
                      <Play :size="16" />
                   </button>
                </el-tooltip>

                <el-dropdown trigger="click" @command="(cmd) => handleCommand(cmd, scope.row)">
                   <button class="p-1.5 text-gray-400 hover:text-gray-600 hover:bg-gray-100 rounded-lg transition-colors">
                      <MoreHorizontal :size="18" />
                   </button>
                   <template #dropdown>
                      <el-dropdown-menu class="min-w-[140px]">
                         <!-- Inspect -->
                         <el-dropdown-item command="inspect">
                            <div class="flex items-center gap-2">
                               <Eye :size="14" />
                               <span>{{ $t('image.inspect') }}</span>
                            </div>
                         </el-dropdown-item>
                         <!-- Update -->
                         <el-dropdown-item command="update" :disabled="!isImageUpdatable(scope.row)">
                            <div class="flex items-center gap-2">
                               <RefreshCw :size="14" :class="{'animate-spin': updatingImages.includes(scope.row.id)}" />
                               <span>{{ $t('image.update') }}</span>
                            </div>
                         </el-dropdown-item>
                         <!-- Save -->
                         <el-dropdown-item command="save" :disabled="!isImageExportable(scope.row)">
                            <div class="flex items-center gap-2">
                               <Save :size="14" />
                               <span>{{ $t('image.save') }}</span>
                            </div>
                         </el-dropdown-item>
                         <!-- Delete -->
                         <el-dropdown-item command="delete" :disabled="!isImageDeletable(scope.row)" divided class="!text-red-500">
                            <div class="flex items-center gap-2">
                               <Trash2 :size="14" />
                               <span>{{ $t('image.delete') }}</span>
                            </div>
                         </el-dropdown-item>
                      </el-dropdown-menu>
                   </template>
                </el-dropdown>
             </div>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- 镜像详情对话框 -->
    <el-dialog v-model="showDetailsDialog" :title="$t('image.inspect')" width="800px">
       <div v-if="imageDetails" class="space-y-6">
          <!-- 基础信息 -->
          <section>
            <h3 class="text-sm font-bold text-gray-900 mb-3 flex items-center gap-2">
               <div class="w-1 h-4 bg-blue-500 rounded-full"></div>
               {{ $t('common.info') }}
            </h3>
            <div class="border border-gray-200 rounded-lg overflow-hidden text-sm bg-white">
               <div class="grid grid-cols-[120px_1fr] border-b border-gray-100 last:border-0">
                  <div class="bg-gray-50 px-4 py-2.5 text-gray-500 font-medium flex items-center border-r border-gray-100">ID</div>
                  <div class="px-4 py-2.5 text-gray-900 font-mono break-all">{{ imageDetails.Id }}</div>
               </div>
               <div class="grid grid-cols-[120px_1fr_120px_1fr] border-b border-gray-100 last:border-0">
                  <div class="bg-gray-50 px-4 py-2.5 text-gray-500 font-medium flex items-center border-r border-gray-100">{{ $t('image.createdAt') }}</div>
                  <div class="px-4 py-2.5 text-gray-900">{{ formatTime(imageDetails.Created) }}</div>
                  <div class="bg-gray-50 px-4 py-2.5 text-gray-500 font-medium flex items-center border-r border-gray-100">{{ $t('image.size') }}</div>
                  <div class="px-4 py-2.5 text-gray-900 font-mono">{{ formatBytes(imageDetails.Size) }}</div>
               </div>
               <div class="grid grid-cols-[120px_1fr_120px_1fr] border-b border-gray-100 last:border-0">
                  <div class="bg-gray-50 px-4 py-2.5 text-gray-500 font-medium flex items-center border-r border-gray-100">OS/Arch</div>
                  <div class="px-4 py-2.5 text-gray-900">{{ imageDetails.Os }}/{{ imageDetails.Architecture }}</div>
                  <div class="bg-gray-50 px-4 py-2.5 text-gray-500 font-medium flex items-center border-r border-gray-100">Docker Version</div>
                  <div class="px-4 py-2.5 text-gray-900">{{ imageDetails.DockerVersion || '-' }}</div>
               </div>
                <div class="grid grid-cols-[120px_1fr] border-b border-gray-100 last:border-0">
                  <div class="bg-gray-50 px-4 py-2.5 text-gray-500 font-medium flex items-center border-r border-gray-100">Author</div>
                  <div class="px-4 py-2.5 text-gray-900">{{ imageDetails.Author || '-' }}</div>
               </div>
            </div>
          </section>

          <!-- 运行配置 -->
          <section>
             <h3 class="text-sm font-bold text-gray-900 mb-3 flex items-center gap-2">
               <div class="w-1 h-4 bg-purple-500 rounded-full"></div>
               {{ $t('image.config') }}
            </h3>
            <div class="border border-gray-200 rounded-lg overflow-hidden text-sm bg-white">
               <div class="grid grid-cols-[120px_1fr] border-b border-gray-100 last:border-0">
                  <div class="bg-gray-50 px-4 py-2.5 text-gray-500 font-medium flex items-center border-r border-gray-100">Cmd</div>
                  <div class="px-4 py-2.5 text-gray-900 font-mono flex flex-wrap gap-1">
                     <span v-if="imageDetails.Config?.Cmd?.length" class="flex flex-wrap gap-1">
                        <code v-for="(cmd, i) in imageDetails.Config.Cmd" :key="i" class="bg-gray-100 px-1.5 py-0.5 rounded text-xs border border-gray-200 text-purple-600">{{ cmd }}</code>
                     </span>
                     <span v-else>-</span>
                  </div>
               </div>
               <div class="grid grid-cols-[120px_1fr] border-b border-gray-100 last:border-0">
                  <div class="bg-gray-50 px-4 py-2.5 text-gray-500 font-medium flex items-center border-r border-gray-100">Entrypoint</div>
                  <div class="px-4 py-2.5 text-gray-900 font-mono flex flex-wrap gap-1">
                     <span v-if="imageDetails.Config?.Entrypoint?.length" class="flex flex-wrap gap-1">
                        <code v-for="(entry, i) in imageDetails.Config.Entrypoint" :key="i" class="bg-gray-100 px-1.5 py-0.5 rounded text-xs border border-gray-200 text-blue-600">{{ entry }}</code>
                     </span>
                     <span v-else>-</span>
                  </div>
               </div>
               <div class="grid grid-cols-[120px_1fr] border-b border-gray-100 last:border-0">
                  <div class="bg-gray-50 px-4 py-2.5 text-gray-500 font-medium flex items-center border-r border-gray-100">WorkingDir</div>
                  <div class="px-4 py-2.5 text-gray-900 font-mono">{{ imageDetails.Config?.WorkingDir || '-' }}</div>
               </div>
                <div class="grid grid-cols-[120px_1fr] border-b border-gray-100 last:border-0">
                  <div class="bg-gray-50 px-4 py-2.5 text-gray-500 font-medium flex items-center border-r border-gray-100">User</div>
                  <div class="px-4 py-2.5 text-gray-900 font-mono">{{ imageDetails.Config?.User || '-' }}</div>
               </div>
            </div>
          </section>

          <!-- 环境变量 -->
          <section>
            <h3 class="text-sm font-bold text-gray-900 mb-3 flex items-center gap-2">
               <div class="w-1 h-4 bg-green-500 rounded-full"></div>
               {{ $t('image.env') }}
            </h3>
            <div class="bg-gray-50 border border-gray-200 rounded-lg p-3 max-h-[200px] overflow-y-auto custom-scrollbar">
                <div v-if="imageDetails.Config?.Env?.length" class="grid grid-cols-1 gap-2">
                  <div v-for="(env, index) in imageDetails.Config.Env" :key="index" 
                    class="text-xs font-mono bg-white px-3 py-2 rounded border border-gray-200 break-all flex group hover:border-blue-300 transition-colors">
                    <span class="text-blue-600 font-semibold mr-1 select-all">{{ env.split('=')[0] }}</span>
                    <span class="text-gray-400 mr-1">=</span>
                    <span class="text-gray-700 select-all">{{ env.split('=').slice(1).join('=') }}</span>
                  </div>
                </div>
                <div v-else class="text-gray-400 text-sm py-2 text-center">
                  -
                </div>
            </div>
          </section>

           <!-- 暴露端口 -->
          <section>
            <h3 class="text-sm font-bold text-gray-900 mb-3 flex items-center gap-2">
               <div class="w-1 h-4 bg-orange-500 rounded-full"></div>
               {{ $t('image.ports') }}
            </h3>
            <div class="bg-white border border-gray-200 rounded-lg p-4">
               <div v-if="imageDetails.Config?.ExposedPorts && Object.keys(imageDetails.Config.ExposedPorts).length > 0" class="flex flex-wrap gap-2">
                  <el-tag v-for="(val, port) in imageDetails.Config.ExposedPorts" :key="port" type="warning" effect="light" class="font-mono">
                     {{ port }}
                  </el-tag>
               </div>
               <div v-else class="text-gray-400 text-sm py-2 text-center bg-gray-50 rounded border border-dashed border-gray-200">
                  No exposed ports
               </div>
            </div>
          </section>

           <!-- 历史记录 -->
           <section v-if="imageHistory && imageHistory.length">
             <h3 class="text-sm font-bold text-gray-900 mb-3 flex items-center gap-2">
                <div class="w-1 h-4 bg-gray-500 rounded-full"></div>
                {{ $t('image.history') }}
             </h3>
             <div class="border border-gray-200 rounded-lg overflow-hidden bg-white">
                <el-table :data="imageHistory" size="small" :max-height="400" border :header-cell-style="{ background: '#F9FAFB' }">
                   <el-table-column prop="id" label="Layer ID" width="140">
                      <template #default="scope">
                         <span class="font-mono text-xs text-gray-500" :title="scope.row.id">
                            {{ (scope.row.id && scope.row.id !== '<missing>') ? scope.row.id.substring(7, 19) : '-' }}
                         </span>
                      </template>
                   </el-table-column>
                   <el-table-column prop="createdBy" label="Command" min-width="300">
                      <template #default="scope">
                         <div class="font-mono text-xs text-gray-700 break-all whitespace-pre-wrap max-h-[60px] overflow-y-auto custom-scrollbar" :title="scope.row.createdBy">
                            {{ formatImageCommand(scope.row.createdBy) }}
                         </div>
                      </template>
                   </el-table-column>
                    <el-table-column prop="size" :label="$t('image.size')" width="100">
                      <template #default="scope">
                         <span class="text-xs">{{ scope.row.size > 0 ? formatBytes(scope.row.size) : '-' }}</span>
                      </template>
                   </el-table-column>
                   <el-table-column prop="createdAt" :label="$t('image.createdAt')" width="140">
                      <template #default="scope">
                         <span class="text-xs text-gray-500">{{ formatFromNow(scope.row.createdAt) }}</span>
                      </template>
                   </el-table-column>
                </el-table>
             </div>
           </section>
       </div>
    </el-dialog>

    <!-- 拉取镜像对话框 -->
    <el-dialog v-model="showPullDialog" :title="$t('image.pull')" width="500px">
      <el-form :model="pullForm" label-width="100px">
        <el-form-item :label="$t('image.name')">
          <el-input
            v-model="pullForm.image"
            :placeholder="'e.g. nginx:latest'"
          />
        </el-form-item>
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
            <el-button>
              <Upload :size="14" class="mr-2" />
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
import { pullImage as apiPullImage, deleteImage as apiDeleteImage, updateImage as apiUpdateImage, getUpdateTask, loadImage as apiLoadImage, saveImage as apiSaveImage, getImageInspect, getImageHistory } from '../api/docker.js'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Download, RefreshCw, Upload, MoreHorizontal, Play, Save, Trash2, AlertCircle, ArrowUpCircle, CheckCircle2, Eye, Layers, Search } from 'lucide-vue-next'
import { t as $t } from '../utils/i18n'

const dockerStore = useDockerStore()

const loading = ref(false)
const searchKeyword = ref('')
const pulling = ref(false)
const importing = ref(false)
const showPullDialog = ref(false)
const showImportDialog = ref(false)
const updatingImages = ref([])
const uploadRef = ref(null)
const selectedFile = ref(null)

// Image Inspect
const showDetailsDialog = ref(false)
const imageDetails = ref(null)
const imageHistory = ref([])

const pullForm = ref({
  image: '',
  registryId: ''
})

const images = computed(() => dockerStore.images)

const refreshImages = async () => {
  loading.value = true
  try {
    const params = {}
    if (searchKeyword.value) params.name = searchKeyword.value
    await dockerStore.fetchImages(params)
  } finally {
    loading.value = false
  }
}

// Formatting
const formatImageRepo = (fullTag) => {
  if (!fullTag) return '-'
  return fullTag.split(':')[0]
}

const formatImageTag = (fullTag) => {
  if (!fullTag) return ''
  const parts = fullTag.split(':')
  return parts.length > 1 ? parts[1] : 'latest'
}

const formatTime = (timestamp) => fmtTime(timestamp)

const formatFromNow = (timestamp) => {
  if (!timestamp) return '-'
  const date = new Date(timestamp)
  const now = new Date()
  const diff = (now - date) / 1000

  if (diff < 60) return 'Just now'
  if (diff < 3600) return `${Math.floor(diff / 60)} mins ago`
  if (diff < 86400) return `${Math.floor(diff / 3600)} hours ago`
  if (diff < 604800) return `${Math.floor(diff / 86400)} days ago`
  return fmtTime(date)
}

const formatBytes = (bytes) => {
  if (!bytes) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i]
}

const formatImageCommand = (cmd) => {
  if (!cmd) return ''
  // 移除常见的 Docker 构建前缀，使命令更易读
  let cleanCmd = cmd
    .replace(/^\/bin\/sh\s+-c\s+#\(nop\)\s+/, '') // 移除 /bin/sh -c #(nop)
    .replace(/^\/bin\/sh\s+-c\s+/, '')           // 移除 /bin/sh -c
    .trim()
  
  // 处理一些特殊的情况，比如多余的空格
  return cleanCmd || cmd
}

const inspectImage = async (image) => {
  try {
    imageDetails.value = null
    imageHistory.value = []
    showDetailsDialog.value = true
    
    const [resInspect, resHistory] = await Promise.all([
      getImageInspect(image.id),
      getImageHistory(image.id)
    ])
    
    if (resInspect.data.code === 200) {
      imageDetails.value = resInspect.data.data
    }
    if (resHistory.data.code === 200) {
      imageHistory.value = resHistory.data.data
    }
  } catch (error) {
    ElMessage.error('Failed to inspect image: ' + error.message)
  }
}

const handleCommand = (command, image) => {
   switch (command) {
      case 'inspect':
         inspectImage(image)
         break
      case 'update':
         updateImage(image)
         break
      case 'save':
         saveImage(image)
         break
      case 'delete':
         deleteImage(image)
         break
   }
}

// ... existing logic ...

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
    
    // 询问用户确认更新（默认重启容器）
    await ElMessageBox.confirm(
      $t('image.updateConfirmWithRestart', { name: imageName }),
      $t('image.update'),
      {
        type: 'warning',
        confirmButtonText: $t('common.confirm'),
        cancelButtonText: $t('common.cancel')
      }
    )
    
    
    updatingImages.value.push(image.id)
    let pollingStarted = false

    try {
      const response = await apiUpdateImage(image.id, {})
      const updateResult = response.data.data
      
      if (updateResult.status === 'timeout' || updateResult.backgroundTask) {
        // 超时或后台任务，显示后台更新提示
        ElMessage.info($t('image.updateInBackground'))
        
        // 如果有任务ID，可以轮询状态
        if (updateResult.updateId) {
          pollingStarted = true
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
      // 只有在没有开始轮询的情况下才清除 loading
      if (!pollingStarted) {
        const index = updatingImages.value.indexOf(image.id)
        if (index > -1) {
          updatingImages.value.splice(index, 1)
        }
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
  const clearLoading = () => {
    const index = updatingImages.value.indexOf(imageId)
    if (index > -1) {
      updatingImages.value.splice(index, 1)
    }
  }

  const pollInterval = setInterval(async () => {
    try {
      const response = await getUpdateTask(taskId)
      const task = response.data.data
      
      if (task.status === 'success') {
        ElMessage.success($t('image.updateSuccess'))
        clearInterval(pollInterval)
        clearLoading()
        await refreshImages()
      } else if (task.status === 'failed') {
        ElMessage.error($t('image.updateFailed', { msg: task.message }))
        clearInterval(pollInterval)
        clearLoading()
      }
      // 继续轮询如果状态还是 'updating'
    } catch (error) {
      console.error('轮询更新状态失败:', error)
      clearInterval(pollInterval)
      clearLoading()
    }
  }, 3000) // 每3秒轮询一次
  
  // 最多轮询5分钟
  setTimeout(() => {
    clearInterval(pollInterval)
    clearLoading() // 超时也清除 loading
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