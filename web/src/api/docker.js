import api from './index.js'

// 总览 API
export const getOverviewSummary = () => {
  return api.get('/overview/summary')
}

// 系统信息 API
export const getSystemInfo = () => {
  return api.get('/overview/system-info')
}

// 容器 API
// 容器 API
export const getContainers = (params) => {
  return api.get('/containers', { params })
}

export const getContainer = (id) => {
  return api.get(`/containers/${id}`)
}

export const createContainer = (data) => {
  return api.post('/containers', data)
}

export const updateContainer = (id, data) => {
  return api.post(`/containers/${id}`, data)
}

export const startContainer = (id) => {
  return api.post(`/containers/${id}/start`)
}

export const stopContainer = (id, timeout = 10) => {
  return api.post(`/containers/${id}/stop?timeout=${timeout}`)
}

export const restartContainer = (id, timeout = 10) => {
  return api.post(`/containers/${id}/restart?timeout=${timeout}`)
}

export const deleteContainer = (id, force = false) => {
  return api.delete(`/containers/${id}?force=${force}`)
}

// 批量容器操作
export const batchStartContainers = (containerIds) => {
  return api.post('/containers/batch/start', { containerIds })
}

export const batchStopContainers = (containerIds) => {
  return api.post('/containers/batch/stop', { containerIds })
}

export const batchRestartContainers = (containerIds) => {
  return api.post('/containers/batch/restart', { containerIds })
}

export const batchDeleteContainers = (containerIds, force = false) => {
  return api.post('/containers/batch/delete', { containerIds, force })
}

export const getContainerLogs = (id, tail = 100) => {
  return api.get(`/containers/${id}/logs?tail=${tail}`)
}

// 流式容器日志
export const streamContainerLogs = (containerId, onMessage, onError, onClose) => {
  const wsBase = `ws://${window.location.host}`
  const ws = new WebSocket(`${wsBase}/api/v1/containers/${containerId}/logs/stream`)

  ws.onmessage = (ev) => {
    try {
      const msg = JSON.parse(ev.data) // {type:"append", line:string} | {type:"end"} | {type:"error", message}
      if (onMessage) {
        onMessage(msg)
      }
    } catch (error) {
      console.error('Failed to parse WebSocket message:', error)
      if (onError) {
        onError(error)
      }
    }
  }

  ws.onerror = (error) => {
    console.error('WebSocket error:', error)
    if (onError) {
      onError(error)
    }
  }

  ws.onclose = (event) => {
    console.log('WebSocket closed:', event.code, event.reason)
    if (onClose) {
      onClose(event)
    }
  }

  return ws
}

export const streamProjectLogs = (projectName, onMessage, onError, onClose) => {
  const wsBase = `ws://${window.location.host}`
  const ws = new WebSocket(`${wsBase}/api/v1/composes/${projectName}/logs/stream`)

  ws.onmessage = (ev) => {
    try {
      const msg = JSON.parse(ev.data)
      if (onMessage) onMessage(msg)
    } catch (error) {
      if (onError) onError(error)
    }
  }

  ws.onerror = (error) => {
    if (onError) onError(error)
  }

  ws.onclose = (event) => {
    if (onClose) onClose(event)
  }

  return ws
}



export const getContainerStats = (id) => {
  return api.get(`/containers/${id}/stats`)
}

// 镜像 API
export const getImages = (params) => {
  return api.get('/images', { params })
}

export const getImageInspect = (id) => {
  return api.get(`/images/${id}/inspect`)
}

export const pullImage = (data) => {
  return api.post('/images/pull', data)
}

// 加载镜像（仅支持文件上传）
export const loadImage = (data) => {
  return api.post('/images/load', data)
}

// 保存镜像（下载文件）
export const saveImage = (imageId) => {
  return api.get(`/images/${imageId}/save`, {
    responseType: 'blob'
  })
}

export const deleteImage = (id, force = false) => {
  return api.delete(`/images/${id}?force=${force}`)
}

export const updateImage = (id, data = {}) => {
  return api.post(`/images/${id}/update`, data)
}

export const getUpdateTask = (taskId) => {
  return api.get(`/images/update-tasks/${taskId}`)
}

export const getUpdatableImagesCount = () => {
  return api.get('/images/updatable-images-count')
}

// 新增：镜像标签、历史、搜索
export const tagImage = (id, repo, tag) => {
  return api.post(`/images/${id}/tag`, { repo, tag })
}

export const getImageHistory = (id) => {
  return api.get(`/images/${id}/history`)
}

export const searchImages = (term, limit = 25) => {
  return api.get(`/images/search?term=${encodeURIComponent(term)}&limit=${limit}`)
}

// composes API
export const getProjects = () => {
  return api.get('/composes')
}

export const getProject = (name) => {
  return api.get(`/composes/${name}`)
}

export const getProjectCompose = (name) => {
  return api.get(`/composes/${name}/compose`)
}

export const createProject = (data) => {
  return api.post('/composes', data)
}

export const startProject = (name) => {
  return api.post(`/composes/${name}/up`)
}

export const stopProject = (name) => {
  return api.post(`/composes/${name}/down`)
}

export const deleteProject = (name) => {
  return api.delete(`/composes/${name}`)
}

// 新增：Compose 编辑、扩展、日志
export const updateProject = (name, composeFile, envContent = '', recreate = false) => {
  return api.put(`/composes/${name}`, { composeFile, envContent, recreate })
}

export const scaleProject = (name, service, replicas) => {
  return api.post(`/composes/${name}/scale`, { service, replicas })
}

export const getProjectLogs = (name, tail = 100) => {
  return api.get(`/composes/${name}/logs?tail=${tail}`)
}

// 网络 API
export const getNetworks = (params) => {
  return api.get('/networks', { params })
}

export const getNetwork = (id) => {
  return api.get(`/networks/${id}`)
}

export const createNetwork = (data) => {
  return api.post('/networks', data)
}

export const deleteNetwork = (id) => {
  return api.delete(`/networks/${id}`)
}

// 新增：网络容器连接/断开
export const connectContainerToNetwork = (networkId, containerId, options = {}) => {
  return api.post(`/networks/${networkId}/connect`, {
    containerId,
    ...options
  })
}

export const disconnectContainerFromNetwork = (networkId, containerId, force = false) => {
  return api.post(`/networks/${networkId}/disconnect`, { containerId, force })
}

// 数据卷 API
export const getVolumes = (params) => {
  return api.get('/volumes', { params })
}

export const getVolume = (name) => {
  return api.get(`/volumes/${name}`)
}

export const createVolume = (data) => {
  return api.post('/volumes', data)
}

export const deleteVolume = (name, force = false) => {
  return api.delete(`/volumes/${name}?force=${force}`)
}

// 新增：清理未使用卷
export const pruneVolumes = () => {
  return api.post('/volumes/prune')
}

// 镜像源 API
export const getRegistries = () => {
  return api.get('/registries')
}

export const createRegistry = (data) => {
  return api.post('/registries', data)
}

export const updateRegistry = (id, data) => {
  return api.put(`/registries/${id}`, data)
}

export const deleteRegistry = (id) => {
  return api.delete(`/registries/${id}`)
}

// 系统清理 API (docker system prune)
export const getDiskUsage = () => {
  return api.get('/system/disk-usage')
}

export const pruneAll = (volumes = false) => {
  return api.post(`/system/prune?volumes=${volumes}`)
}

export const pruneImages = () => {
  return api.post('/system/prune/images')
}

export const pruneContainers = () => {
  return api.post('/system/prune/containers')
}

export const pruneNetworks = () => {
  return api.post('/system/prune/networks')
}

// 容器文件管理 API
export const getContainerFiles = (id, path = '/') => {
  return api.get(`/containers/${id}/files`, { params: { path } })
}

export const getContainerFileContent = (id, path) => {
  return api.get(`/containers/${id}/files/content`, { params: { path } })
}

export const saveContainerFileContent = (id, path, content) => {
  return api.put(`/containers/${id}/files/content`, { path, content })
}

export const uploadContainerFile = (id, path, file) => {
  const formData = new FormData()
  formData.append('file', file)
  return api.post(`/containers/${id}/files/upload`, formData, {
    params: { path },
    headers: {
      'Content-Type': 'multipart/form-data'
    }
  })
}

export const createContainerDir = (id, path) => {
  return api.post(`/containers/${id}/files/mkdir`, { path })
}

export const renameContainerFile = (id, oldPath, newPath) => {
  return api.post(`/containers/${id}/files/rename`, { oldPath, newPath })
}

export const deleteContainerFile = (id, path) => {
  return api.delete(`/containers/${id}/files`, { params: { path } })
}

export const getDownloadContainerFileUrl = (id, path) => {
  return `/api/v1/containers/${id}/files/download?path=${encodeURIComponent(path)}`
}