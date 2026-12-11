<script lang="ts" setup>
import { HumanReadable } from '@/plugins/utils'
import { computed } from 'vue'

const props = defineProps({
  tilesData: <any>{},
  type: String,
})

const data = computed(() => {
  const d = props.tilesData
  if (!d?.mem && d?.cpu === undefined) return { percent: 0, main: '0%', sub: '-' }
  switch (props.type) {
    case 'g-cpu': {
      const p = Math.min(100, Math.max(0, Math.ceil(d.cpu || 0)))
      return { percent: p, main: `${p}%`, sub: 'CPU Load' }
    }
    case 'g-mem':
      return formatStorageGauge(d.mem)
    case 'g-dsk':
      return formatStorageGauge(d.dsk)
    case 'g-swp':
      return formatStorageGauge(d.swp)
  }
  return { percent: 0, main: '0%', sub: '-' }
})

const formatStorageGauge = (d: any) => {
  if (!d || !d.total) return { percent: 0, main: '0%', sub: '0 B / 0 B' }
  const p = Math.min(100, Math.max(0, Math.ceil((d.current * 100) / d.total)))
  return {
    percent: p,
    main: `${p}%`,
    sub: `${HumanReadable.sizeFormat(d.current, 1)} / ${HumanReadable.sizeFormat(d.total, 1)}`,
  }
}

// 半圆弧长：半径 76，圆心 (100, 98)，从 (24,98) 到 (176,98)，弧长 = π * 76 ≈ 238.76
const ARC_LEN = Math.PI * 76
const dashOffset = computed(() => {
  const ratio = Math.min(100, Math.max(0, data.value.percent)) / 100
  return ARC_LEN * (1 - ratio)
})

const gradId = computed(() => `zx-gauge-grad-${props.type || 'def'}`)

const stops = computed(() => {
  if (data.value.percent > 90) {
    return { start: '#F59E0B', end: '#F43F5E' }
  }
  if (data.value.percent > 70) {
    return { start: '#F0C451', end: '#F59E0B' }
  }
  return { start: '#F5D47B', end: '#34D399' }
})
</script>

<template>
  <div class="zx-gauge">
    <svg viewBox="0 0 200 120" class="zx-gauge__svg" aria-hidden="true">
      <defs>
        <linearGradient :id="gradId" x1="0%" y1="0%" x2="100%" y2="0%">
          <stop offset="0%" :stop-color="stops.start" />
          <stop offset="100%" :stop-color="stops.end" />
        </linearGradient>
      </defs>

      <!-- 背景轨道圆弧 -->
      <path
        d="M 24 98 A 76 76 0 0 1 176 98"
        fill="none"
        class="zx-gauge__track"
        stroke-width="13"
        stroke-linecap="round"
      />

      <!-- 动态渐变进度圆弧 -->
      <path
        d="M 24 98 A 76 76 0 0 1 176 98"
        fill="none"
        :stroke="`url(#${gradId})`"
        stroke-width="13"
        stroke-linecap="round"
        :stroke-dasharray="ARC_LEN"
        :stroke-dashoffset="dashOffset"
        class="zx-gauge__arc"
      />
    </svg>

    <div class="zx-gauge__center">
      <div class="zx-gauge__percent zx-num">{{ data.main }}</div>
      <div class="zx-gauge__sub zx-num" dir="ltr">{{ data.sub }}</div>
    </div>
  </div>
</template>

<style scoped>
.zx-gauge {
  position: relative;
  width: 100%;
  max-width: 220px;
  margin: 0 auto;
  display: flex;
  flex-direction: column;
  align-items: center;
}
.zx-gauge__svg {
  width: 100%;
  height: auto;
  overflow: visible;
}
.zx-gauge__track {
  stroke: rgba(212, 165, 49, 0.16);
}
.zx-gauge__arc {
  transition: stroke-dashoffset 0.45s cubic-bezier(0.22, 1, 0.36, 1);
  filter: drop-shadow(0 0 6px rgba(229, 184, 75, 0.32));
}
.zx-gauge__center {
  position: absolute;
  bottom: 8px;
  left: 0;
  right: 0;
  text-align: center;
  pointer-events: none;
}
.zx-gauge__percent {
  font-size: 28px;
  font-weight: 800;
  line-height: 1.05;
  letter-spacing: -0.02em;
}
.zx-gauge__sub {
  margin-top: 4px;
  font-size: 11.5px;
  opacity: 0.68;
  white-space: nowrap;
}
</style>
