<template>
    <!-- ComposeWhale：承载（鲸形基座）+ 两层容器栈，避免与官方商标完全同形 -->
    <svg :width="size" :height="size" viewBox="0 0 24 24" fill="none" :stroke="color" :stroke-width="strokeWidth"
        stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
        <!-- 容器栈 -->
        <rect x="6" y="4.5" width="4.2" height="3.2" rx="0.6" />
        <rect x="11.8" y="4.5" width="4.2" height="3.2" rx="0.6" />
        <rect x="6" y="8.7" width="4.2" height="3.2" rx="0.6" />
        <rect x="11.8" y="8.7" width="4.2" height="3.2" rx="0.6" />

        <!-- 连接/编排“回形”线 -->
        <path d="M8.1 12a3 3 0 0 0 2.2 1h3.6a3 3 0 0 0 2.2-1" />

        <!-- “鲸形”基座（简化曲线） -->
        <path d="M3 14.8c0 2.9 2.6 4.7 6.6 4.7h4.8c3.2 0 5.7-1.6 6.6-4.1c.2-.6-.2-1.2-.8-1.2h-5.6
               c-2.9 0-4.3-.7-5.3-1.8c-.2-.2-.5-.3-.8-.3H4.6A1.6 1.6 0 0 0 3 13.7v1.1z" />
        <!-- 小尾鳍 -->
        <path d="M20.2 14.2c1.1-.1 2 .4 2.5 1.4" />
    </svg>
</template>

<script setup lang="ts">
interface Props {
    size?: number | string
    strokeWidth?: number | string
    color?: string
}
const props = withDefaults(defineProps<Props>(), {
    size: 20,
    strokeWidth: 1.6,
    color: 'currentColor'
})
</script>