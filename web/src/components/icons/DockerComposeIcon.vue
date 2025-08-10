<template>
    <!-- ComposeStack：容器栈 + 连接节点，表达“多服务编排” -->
    <svg
      :width="size"
      :height="size"
      viewBox="0 0 24 24"
      fill="none"
      :stroke="color"
      :stroke-width="strokeWidth"
      stroke-linecap="round"
      stroke-linejoin="round"
      aria-hidden="true"
    >
      <!-- 三个“容器盒子” -->
      <rect x="3"  y="5"  width="6" height="4" rx="1.2"/>
      <rect x="15" y="5"  width="6" height="4" rx="1.2"/>
      <rect x="9"  y="11" width="6" height="4" rx="1.2"/>
  
      <!-- 连接线（编排/依赖） -->
      <path d="M6,9 v2 a2 2 0 0 0 2 2 h1"/>
      <path d="M18,9 v2 a2 2 0 0 1-2 2 h-1"/>
      <path d="M12,15 v2"/>
  
      <!-- 底部“平台/基座”（表示 compose 项目） -->
      <path d="M4 20h16a2 2 0 0 0 0-4H4a2 2 0 0 0 0 4z"/>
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
  