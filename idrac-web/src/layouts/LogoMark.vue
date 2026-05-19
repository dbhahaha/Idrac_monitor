<template>
  <!-- 应用 LOGO：机柜剪影 + LED 状态点；青→紫渐变描边。供侧栏 & 大屏共用。 -->
  <svg
    :width="size"
    :height="size"
    viewBox="0 0 48 48"
    fill="none"
    xmlns="http://www.w3.org/2000/svg"
    aria-hidden="true"
  >
    <defs>
      <linearGradient :id="gradId" x1="6" y1="4" x2="44" y2="44" gradientUnits="userSpaceOnUse">
        <stop offset="0" stop-color="#4ec0ff" />
        <stop offset="1" stop-color="#b84dff" />
      </linearGradient>
      <filter :id="glowId" x="-30%" y="-30%" width="160%" height="160%">
        <feGaussianBlur stdDeviation="1.4" result="blur" />
        <feMerge>
          <feMergeNode in="blur" />
          <feMergeNode in="SourceGraphic" />
        </feMerge>
      </filter>
    </defs>

    <!-- 机柜外框（圆角矩形），渐变描边 -->
    <rect
      x="10"
      y="6"
      width="28"
      height="36"
      rx="4"
      :stroke="`url(#${gradId})`"
      stroke-width="2.2"
      :filter="`url(#${glowId})`"
    />

    <!-- 顶部装饰横条 -->
    <line x1="14" y1="10" x2="34" y2="10" :stroke="`url(#${gradId})`" stroke-width="1" opacity="0.6" />

    <!-- 4 个 U 位横条 -->
    <line x1="14" y1="16" x2="34" y2="16" :stroke="`url(#${gradId})`" stroke-width="2" stroke-linecap="round" />
    <line x1="14" y1="22" x2="32" y2="22" :stroke="`url(#${gradId})`" stroke-width="2" stroke-linecap="round" />
    <line x1="14" y1="28" x2="34" y2="28" :stroke="`url(#${gradId})`" stroke-width="2" stroke-linecap="round" />
    <line x1="14" y1="34" x2="30" y2="34" :stroke="`url(#${gradId})`" stroke-width="2" stroke-linecap="round" />

    <!-- 健康 LED 圆点 -->
    <circle cx="33" cy="22" r="1.7" fill="#52ffb3">
      <animate attributeName="opacity" values="1;0.4;1" dur="2.4s" repeatCount="indefinite" />
    </circle>
    <circle cx="33" cy="34" r="1.7" fill="#4ec0ff">
      <animate attributeName="opacity" values="0.5;1;0.5" dur="2s" repeatCount="indefinite" />
    </circle>
  </svg>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(defineProps<{ size?: number }>(), {
  size: 32
})

// 用一次性随机 id 避免多次实例化时 svg gradient 互相覆盖
const uid = Math.random().toString(36).slice(2, 8)
const gradId = computed(() => `logo-grad-${uid}`)
const glowId = computed(() => `logo-glow-${uid}`)
void props
</script>
