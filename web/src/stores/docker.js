import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { getOverviewSummary, getContainers, getImages, getProjects } from '../api/docker.js'

export const useDockerStore = defineStore('docker', () => {
  // 状态
  const summary = ref({})
  const containers = ref([])
  const images = ref([])
  const projects = ref([])
  const systemStats = ref({})
  const loading = ref(false)
  const error = ref(null)

  // 计算属性
  const runningContainers = computed(() => {
    return containers.value.filter(container => container.state === 'running')
  })

  const stoppedContainers = computed(() => {
    return containers.value.filter(container => container.state !== 'running')
  })

  const totalImageSize = computed(() => {
    return images.value.reduce((total, image) => total + image.size, 0)
  })

  const runningProjects = computed(() => {
    return projects.value.filter(project => project.status === 'running')
  })

  // 操作
  const fetchSummary = async () => {
    try {
      loading.value = true
      error.value = null
      const response = await getOverviewSummary()
      if (response.data.code === 200) {
        summary.value = response.data.data
      } else {
        throw new Error(response.data.message || '获取总览数据失败')
      }
    } catch (err) {
      error.value = err.message
      console.error('Failed to fetch summary:', err)
    } finally {
      loading.value = false
    }
  }

  const fetchContainers = async (params) => {
    try {
      loading.value = true
      error.value = null
      const response = await getContainers(params)
      if (response.data.code === 200) {
        containers.value = response.data.data
      } else {
        throw new Error(response.data.message || '获取容器数据失败')
      }
    } catch (err) {
      error.value = err.message
      console.error('Failed to fetch containers:', err)
    } finally {
      loading.value = false
    }
  }

  const fetchImages = async (params) => {
    try {
      loading.value = true
      error.value = null
      const response = await getImages(params)
      if (response.data.code === 200) {
        images.value = response.data.data
      } else {
        throw new Error(response.data.message || '获取镜像数据失败')
      }
    } catch (err) {
      error.value = err.message
      console.error('Failed to fetch images:', err)
    } finally {
      loading.value = false
    }
  }

  const fetchProjects = async () => {
    try {
      loading.value = true
      error.value = null
      const response = await getProjects()
      if (response.data.code === 200) {
        projects.value = response.data.data
      } else {
        throw new Error(response.data.message || '获取项目数据失败')
      }
    } catch (err) {
      error.value = err.message
      console.error('Failed to fetch projects:', err)
    } finally {
      loading.value = false
    }
  }

  const updateSystemStats = (stats) => {
    systemStats.value = stats
  }

  const refresh = async () => {
    await Promise.all([
      fetchSummary(),
      fetchContainers(),
      fetchImages(),
      fetchProjects()
    ])
  }

  return {
    // 状态
    summary,
    containers,
    images,
    projects,
    systemStats,
    loading,
    error,

    // 计算属性
    runningContainers,
    stoppedContainers,
    totalImageSize,
    runningProjects,

    // 操作
    fetchSummary,
    fetchContainers,
    fetchImages,
    fetchProjects,
    updateSystemStats,
    refresh
  }
})