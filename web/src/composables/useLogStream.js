import { ref, onUnmounted } from 'vue'

export function useLogStream(options = {}) {
    const {
        fetchFn, // Function to fetch logs via HTTP (polling fallback)
        streamFn, // Function to connect via WebSocket
        isCompose = false
    } = options

    const logs = ref([])
    const loading = ref(false)
    const following = ref(false)
    const tail = ref('100')

    let pollInterval = null
    let wsClient = null

    const fetchLogs = async () => {
        if (!fetchFn) return
        loading.value = true
        try {
            const res = await fetchFn(tail.value)
            if (res.data.code === 200) {
                // Handle different data structures
                const data = res.data.data
                if (isCompose) {
                    logs.value = data.logs || data || []
                } else {
                    // Container logs: { logs: [string, string] }
                    logs.value = data.logs || []
                }
            }
        } catch (err) {
            console.error('Failed to fetch logs:', err)
        } finally {
            loading.value = false
        }
    }

    const clearLogs = () => {
        logs.value = []
    }

    const startFollowing = async () => {
        following.value = true

        // First fetch historical logs (like docker logs -f shows history first)
        if (fetchFn) {
            await fetchLogs()
        }

        // Then start real-time streaming
        if (streamFn) {
            wsClient = streamFn(
                // onMessage
                (msg) => {
                    if (msg.type === 'append') {
                        if (isCompose) {
                            // Compose stream sends service info
                            logs.value.push(msg.data || msg.line)
                        } else {
                            logs.value.push(msg.line)
                        }
                    } else if (msg.type === 'end') {
                        stopFollowing()
                    } else if (msg.type === 'error') {
                        console.error('Stream error:', msg.message)
                    }
                },
                // onError
                (err) => {
                    console.error('Stream connection error', err)
                    stopFollowing()
                },
                // onClose
                () => {
                    following.value = false
                }
            )
        } else if (fetchFn) {
            // Fallback to polling if no WebSocket
            pollInterval = setInterval(fetchLogs, 2000)
        }
    }

    const stopFollowing = () => {
        following.value = false

        // Clear polling
        if (pollInterval) {
            clearInterval(pollInterval)
            pollInterval = null
        }

        // Close WebSocket
        if (wsClient && wsClient.close) {
            wsClient.close()
            wsClient = null
        }
    }

    const toggleFollow = () => {
        if (following.value) {
            stopFollowing()
        } else {
            startFollowing()
        }
    }

    const updateTail = (newTail) => {
        tail.value = newTail
    }

    onUnmounted(() => {
        stopFollowing()
    })

    return {
        logs,
        loading,
        following,
        tail,
        fetchLogs,
        clearLogs,
        toggleFollow,
        updateTail,
        startFollowing,
        stopFollowing
    }
}
