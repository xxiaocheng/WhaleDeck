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
export const getContainers = () => {
  return api.get('/containers')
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



export const getContainerStats = (id) => {
  return api.get(`/containers/${id}/stats`)
}

// 镜像 API
export const getImages = () => {
  return api.get('/images')
}

export const pullImage = (data) => {
  return api.post('/images/pull', data)
}

// 单次查询镜像拉取任务进度
export const getImagePull = (pullId) => {
  return api.get(`/images/pull/${pullId}/progress`)
}

// 通过 WebSocket 订阅镜像拉取进度
export const streamImagePull = (pullId, onMessage, onError, onClose) => {
  const protocol = window.location.protocol === 'https:' ? 'wss' : 'ws'
  const wsBase = `${protocol}://${window.location.host}`
  const ws = new WebSocket(`${wsBase}/api/v1/images/pull/${pullId}/progress-stream`)

  ws.onmessage = (ev) => {
    try {
      const msg = JSON.parse(ev.data)
      if (onMessage) onMessage(msg)
    } catch (e) {
      if (onError) onError(e)
    }
  }
  ws.onerror = (err) => {
    if (onError) onError(err)
  }
  ws.onclose = (ev) => {
    if (onClose) onClose(ev)
  }
  return ws
}

export const importImage = (data) => {
  return api.post('/images/import', data)
}

export const exportImage = (data) => {
  return api.post('/images/export', data)
}

export const deleteImage = (id, force = false) => {
  return api.delete(`/images/${id}?force=${force}`)
}

export const updateImage = (id) => {
  return api.post(`/images/${id}/update`)
}

export const getUpdatableImagesCount = () => {
  return api.get('/images/updatable-images-count')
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

// 网络 API
export const getNetworks = () => {
  return api.get('/networks')
}

export const createNetwork = (data) => {
  return api.post('/networks', data)
}

export const deleteNetwork = (id) => {
  return api.delete(`/networks/${id}`)
}

// 数据卷 API
export const getVolumes = () => {
  return api.get('/volumes')
}

export const createVolume = (data) => {
  return api.post('/volumes', data)
}

export const deleteVolume = (name, force = false) => {
  return api.delete(`/volumes/${name}?force=${force}`)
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