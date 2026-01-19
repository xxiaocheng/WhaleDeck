<template>
  <div class="file-browser h-full flex flex-col">
    <!-- Toolbar -->
    <div class="flex items-center justify-between mb-4 gap-4">
      <!-- Breadcrumbs -->
      <div class="flex-1 flex items-center gap-2 overflow-hidden bg-gray-50 px-3 py-1.5 rounded-lg border border-gray-100">
        <button 
          class="p-1 hover:bg-gray-200 rounded text-gray-500"
          :disabled="path === '/'"
          @click="navigateUp"
        >
          <ArrowUp :size="16" />
        </button>
        <div class="h-4 w-[1px] bg-gray-300 mx-1"></div>
        <div class="flex items-center overflow-x-auto no-scrollbar whitespace-nowrap mask-linear-fade">
          <button 
            class="px-1.5 py-0.5 rounded hover:bg-blue-50 hover:text-blue-600 text-sm font-medium transition-colors"
            @click="navigateTo('/')"
            :class="path === '/' ? 'text-gray-900' : 'text-gray-500'"
          >
            /
          </button>
          <template v-for="(part, index) in pathParts" :key="index">
            <span class="text-gray-400 mx-0.5">/</span>
            <button 
              class="px-1.5 py-0.5 rounded hover:bg-blue-50 hover:text-blue-600 text-sm font-medium transition-colors"
              @click="navigateToPart(index)"
              :class="index === pathParts.length - 1 ? 'text-gray-900' : 'text-gray-500'"
            >
              {{ part }}
            </button>
          </template>
        </div>
      </div>

      <!-- Actions -->
      <div class="flex items-center gap-2 flex-shrink-0">
        <el-button size="small" @click="refresh">
          <RefreshCw :size="14" class="mr-1.5" :class="{'animate-spin': loading}" />
          刷新
        </el-button>
        <el-button size="small" @click="showMkdirDialog = true">
          <FolderPlus :size="14" class="mr-1.5" />
          新建文件夹
        </el-button>
        <el-button size="small" type="primary" @click="triggerUpload">
          <Upload :size="14" class="mr-1.5" />
          上传文件
        </el-button>
        <input 
          type="file" 
          ref="fileInput" 
          class="hidden" 
          @change="handleUpload" 
        />
      </div>
    </div>

    <!-- File List -->
    <div class="flex-1 bg-white rounded-xl border border-gray-100 shadow-sm overflow-hidden flex flex-col min-h-0">
      <el-table 
        v-loading="loading" 
        :data="sortedFiles" 
        style="width: 100%" 
        height="100%"
        @row-dblclick="handleRowDblClick"
        :header-cell-style="{ background: '#F9FAFB', color: '#666', fontWeight: 600 }"
      >
        <el-table-column label="名称" min-width="200">
          <template #default="scope">
            <div class="flex items-center gap-3 cursor-pointer select-none">
              <div class="w-8 h-8 rounded-lg bg-gray-50 flex items-center justify-center text-gray-500 flex-shrink-0">
                <Folder v-if="scope.row.isDir" :size="16" class="text-blue-500 fill-blue-500/20" />
                <FileText v-else :size="16" />
              </div>
              <span class="font-medium text-gray-700 truncate">{{ scope.row.name }}</span>
            </div>
          </template>
        </el-table-column>
        
        <el-table-column label="大小" width="100">
          <template #default="scope">
            <span class="text-gray-500 text-sm" v-if="!scope.row.isDir">{{ formatSize(scope.row.size) }}</span>
            <span class="text-gray-400 text-sm" v-else>-</span>
          </template>
        </el-table-column>
        
        <el-table-column label="权限" width="100" prop="mode">
          <template #default="scope">
            <span class="text-gray-500 font-mono text-xs bg-gray-50 px-1.5 py-0.5 rounded">{{ scope.row.mode }}</span>
          </template>
        </el-table-column>
        
        <el-table-column label="修改时间" width="160">
          <template #default="scope">
            <span class="text-gray-500 text-sm">{{ formatTime(scope.row.modTime) }}</span>
          </template>
        </el-table-column>
        
        <el-table-column align="right" width="140">
           <template #header>操作</template>
           <template #default="scope">
             <div class="flex items-center justify-end gap-1 opacity-0 group-hover:opacity-100 transition-opacity" :class="{'opacity-100': scope.row.menuOpen}">
                <template v-if="!scope.row.isDir">
                  <el-tooltip content="重命名" :enterable="false">
                    <button class="p-1.5 hover:bg-gray-100 rounded text-gray-500 hover:text-blue-600" @click.stop="openRename(scope.row)">
                        <Edit2 :size="14" />
                    </button>
                  </el-tooltip>
                  <el-tooltip content="下载" :enterable="false">
                    <button class="p-1.5 hover:bg-gray-100 rounded text-gray-500 hover:text-green-600" @click.stop="downloadFile(scope.row)">
                        <Download :size="14" />
                    </button>
                  </el-tooltip>
                </template>
                <template v-else>
                    <el-tooltip content="重命名" :enterable="false">
                        <button class="p-1.5 hover:bg-gray-100 rounded text-gray-500 hover:text-blue-600" @click.stop="openRename(scope.row)">
                            <Edit2 :size="14" />
                        </button>
                    </el-tooltip>
                </template>
                <el-popconfirm title="确定删除吗？此操作不可恢复" @confirm="deleteItem(scope.row)">
                    <template #reference>
                        <button class="p-1.5 hover:bg-gray-100 rounded text-gray-500 hover:text-red-600">
                            <Trash2 :size="14" />
                        </button>
                    </template>
                </el-popconfirm>
             </div>
           </template>
        </el-table-column>
      </el-table>
    </div>

    <!-- Rename Modal -->
    <el-dialog v-model="showRenameDialog" title="重命名" width="400px">
        <el-input v-model="renameNewName" placeholder="新名称" @keyup.enter="handleRename" />
        <template #footer>
            <el-button @click="showRenameDialog = false">取消</el-button>
            <el-button type="primary" @click="handleRename" :loading="renaming">确定</el-button>
        </template>
    </el-dialog>

    <!-- Mkdir Modal -->
    <el-dialog v-model="showMkdirDialog" title="新建文件夹" width="400px">
        <el-input v-model="newDirName" placeholder="文件夹名称" @keyup.enter="createDir" />
        <template #footer>
            <el-button @click="showMkdirDialog = false">取消</el-button>
            <el-button type="primary" @click="createDir" :loading="creatingDir">创建</el-button>
        </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { 
  getContainerFiles, 
  getContainerFileContent, 
  uploadContainerFile,
  deleteContainerFile,
  createContainerDir,
  getDownloadContainerFileUrl,
  renameContainerFile
} from '../api/docker'
import { formatTime as fmtTime } from '../utils/format'
import { 
  Folder, FileText, ArrowUp, RefreshCw, FolderPlus, Upload, 
  Edit2, Download, Trash2, MoreHorizontal 
} from 'lucide-vue-next'
import { ElMessage } from 'element-plus'
import YamlEditor from '@/components/YamlEditor.vue'

const props = defineProps({
  containerId: {
    type: String,
    required: true
  }
})

// State
const path = ref('/')
const files = ref([])
const loading = ref(false)
const showRenameDialog = ref(false)
const renaming = ref(false)
const renamingFile = ref(null)
const renameNewName = ref('')
const showMkdirDialog = ref(false)
const newDirName = ref('')
const creatingDir = ref(false)
const fileInput = ref(null)

// Computed
const pathParts = computed(() => {
  return path.value.split('/').filter(p => p)
})

const sortedFiles = computed(() => {
  return [...files.value].sort((a, b) => {
    // Directories first
    if (a.isDir !== b.isDir) return b.isDir ? 1 : -1
    // Then alphabetical
    return a.name.localeCompare(b.name)
  })
})

// Formatting
const formatSize = (bytes) => {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

const formatTime = (ts) => fmtTime(ts)

// Navigation
const loadFiles = async () => {
  loading.value = true
  try {
    const res = await getContainerFiles(props.containerId, path.value)
    if (res.data.code === 200) {
      files.value = res.data.data || []
    } else {
      ElMessage.error(res.data.message || '加载失败')
    }
  } catch (err) {
    ElMessage.error(err.message || '加载失败')
  } finally {
    loading.value = false
  }
}

const navigateTo = (newPath) => {
  path.value = newPath
  loadFiles()
}

const navigateUp = () => {
    const parts = pathParts.value
    if (parts.length === 0) return
    parts.pop()
    path.value = '/' + parts.join('/')
    if (path.value.length > 1 && path.value.endsWith('/')) {
        path.value = path.value.slice(0, -1)
    }
    loadFiles()
}

const navigateToPart = (index) => {
    const parts = pathParts.value.slice(0, index + 1)
    path.value = '/' + parts.join('/')
    loadFiles()
}

const handleRowDblClick = (row) => {
  if (row.isDir) {
    path.value = path.value === '/' ? `/${row.name}` : `${path.value}/${row.name}`
    loadFiles()
    path.value = path.value === '/' ? `/${row.name}` : `${path.value}/${row.name}`
    loadFiles()
  }
}

const refresh = () => loadFiles()

// Actions
const openRename = (file) => {
    renamingFile.value = file
    renameNewName.value = file.name
    showRenameDialog.value = true
}

const handleRename = async () => {
    if (!renamingFile.value || !renameNewName.value) return
    if (renameNewName.value === renamingFile.value.name) {
        showRenameDialog.value = false
        return
    }

    renaming.value = true
    try {
        const oldPath = path.value === '/' ? `/${renamingFile.value.name}` : `${path.value}/${renamingFile.value.name}`
        const newPath = path.value === '/' ? `/${renameNewName.value}` : `${path.value}/${renameNewName.value}`
        
        const res = await renameContainerFile(props.containerId, oldPath, newPath)
        if (res.data.code === 200) {
            ElMessage.success('重命名成功')
            showRenameDialog.value = false
            loadFiles()
        } else {
            ElMessage.error(res.data.message)
        }
    } catch (err) {
        ElMessage.error('重命名失败')
    } finally {
        renaming.value = false
    }
}

const downloadFile = (file) => {
    const filePath = path.value === '/' ? `/${file.name}` : `${path.value}/${file.name}`
    const url = getDownloadContainerFileUrl(props.containerId, filePath)
    window.open(url, '_blank')
}

const deleteItem = async (file) => {
    try {
        const filePath = path.value === '/' ? `/${file.name}` : `${path.value}/${file.name}`
        const res = await deleteContainerFile(props.containerId, filePath)
        if (res.data.code === 200) {
            ElMessage.success('删除成功')
            loadFiles()
        } else {
            ElMessage.error(res.data.message)
        }
    } catch (err) {
        ElMessage.error('删除失败')
    }
}

const createDir = async () => {
    if (!newDirName.value) return
    creatingDir.value = true
    try {
        const newPath = path.value === '/' ? `/${newDirName.value}` : `${path.value}/${newDirName.value}`
        const res = await createContainerDir(props.containerId, newPath)
        if (res.data.code === 200) {
            ElMessage.success('创建成功')
            showMkdirDialog.value = false
            newDirName.value = ''
            loadFiles()
        } else {
            ElMessage.error(res.data.message)
        }
    } catch (err) {
        ElMessage.error('创建失败')
    } finally {
        creatingDir.value = false
    }
}

const triggerUpload = () => {
    fileInput.value.click()
}

const handleUpload = async (ev) => {
    const file = ev.target.files[0]
    if (!file) return
    
    // Clear input so same file can be selected again
    const input = ev.target
    
    loading.value = true
    
    try {
        const res = await uploadContainerFile(props.containerId, path.value, file)
        if (res.data.code === 200) {
            ElMessage.success('上传成功')
            loadFiles()
        } else {
            ElMessage.error(res.data.message)
        }
    } catch (err) {
        ElMessage.error('上传失败')
    } finally {
        loading.value = false
        input.value = ''
    }
}

onMounted(() => {
    loadFiles()
})
</script>

<style scoped>
.mask-linear-fade {
    mask-image: linear-gradient(to right, transparent, black 10px, black 90%, transparent);
}
/* Hide scrollbar for Chrome/Safari/Opera */
.no-scrollbar::-webkit-scrollbar {
  display: none;
}
/* Hide scrollbar for IE, Edge and Firefox */
.no-scrollbar {
  -ms-overflow-style: none;  /* IE and Edge */
  scrollbar-width: none;  /* Firefox */
}

/* Ensure table row hover effect works for actions */
:deep(.el-table__row:hover) .group-hover\:opacity-100 {
    opacity: 1;
}
</style>
