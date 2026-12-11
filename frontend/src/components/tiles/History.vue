<template>
  <div class="zx-chart-wrap">
    <div v-if="isDual" class="zx-chart-legend zx-num">
      <span class="zx-legend-item">
        <i class="zx-legend-dot zx-legend-dot--up"></i>
        {{ dualLabels[0] }}
      </span>
      <span class="zx-legend-item">
        <i class="zx-legend-dot zx-legend-dot--down"></i>
        {{ dualLabels[1] }}
      </span>
    </div>
    <div class="zx-chart-canvas">
      <Line v-if="loaded" :data="data" :options="<any>options" />
    </div>
  </div>
</template>

<script lang="ts">
import { ref } from 'vue'
import { Line } from 'vue-chartjs'
import {
  Chart as ChartJS,
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  Title,
  Tooltip,
  Filler,
} from 'chart.js'
import { HumanReadable } from '@/plugins/utils'

ChartJS.register(
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  Title,
  Tooltip,
  Filler
)

export default {
  components: {
    Line,
  },
  props: ['tilesData', 'type'],
  data() {
    return {
      loaded: false,
      labels: new Array(20).fill(''),
      oldValues: <any>{ net: {}, dio: {} },
      data: ref(<any>{}),
    }
  },
  computed: {
    isDual(): boolean {
      return ['h-net', 'hp-net', 'h-dio'].includes(this.$props.type)
    },
    dualLabels(): [string, string] {
      if (this.$props.type === 'h-dio') return ['Write', 'Read']
      return ['↑ Up', '↓ Down']
    },
    options() {
      const type = this.$props.type
      const isPercent = type === 'h-cpu' || type === 'h-mem'
      const formatVal = (val: number) => {
        if (isPercent) return `${Math.round(val)}%`
        if (type === 'hp-net') return val === 0 ? '0' : `${HumanReadable.packetFormat(val, 0)}/s`
        return val === 0 ? '0' : `${HumanReadable.sizeFormat(val, 0)}/s`
      }

      return {
        animation: false,
        responsive: true,
        maintainAspectRatio: false,
        interaction: {
          intersect: false,
          mode: 'index',
        },
        plugins: {
          legend: {
            display: false,
          },
          tooltip: {
            enabled: true,
            backgroundColor: 'rgba(16, 15, 12, 0.94)',
            titleColor: '#F5D47B',
            bodyColor: '#F5EBD4',
            borderColor: 'rgba(229, 184, 75, 0.35)',
            borderWidth: 1,
            padding: 8,
            displayColors: true,
            callbacks: {
              title: () => '',
              label: (ctx: any) => {
                const prefix = ctx.dataset.label ? `${ctx.dataset.label}: ` : ''
                return `${prefix}${formatVal(Number(ctx.parsed.y || 0))}`
              },
            },
          },
        },
        scales: {
          x: {
            display: false,
          },
          y: {
            min: 0,
            ...(isPercent ? { max: 100 } : {}),
            beginAtZero: true,
            border: {
              display: false,
            },
            grid: {
              color: 'rgba(212, 165, 49, 0.13)',
            },
            ticks: {
              color: 'rgba(165, 154, 132, 0.85)',
              font: {
                size: 10,
              },
              maxTicksLimit: 5,
              callback: (label: any) => {
                const n = Number(label || 0)
                if (isPercent) return `${n}%`
                if (type === 'hp-net') return n === 0 ? '0' : HumanReadable.packetFormat(n, 0)
                return n === 0 ? '0' : HumanReadable.sizeFormat(n, 0)
              },
            },
          },
        },
      }
    },
  },
  methods: {
    updateData1(value1: number) {
      const newData = <number[]>[]
      if (this.data.datasets) {
        newData.push(...this.data.datasets[0].data, Math.max(0, value1 || 0))
      } else {
        newData.push(Math.max(0, value1 || 0))
      }
      if (newData.length > 20) newData.shift()
      this.data = {
        labels: this.labels.slice(0, newData.length),
        datasets: [
          {
            label: this.$props.type === 'h-cpu' ? 'CPU' : 'RAM',
            backgroundColor: 'rgba(229, 184, 75, 0.18)',
            borderColor: '#E5B84B',
            borderWidth: 2,
            tension: 0.36,
            pointRadius: 0,
            pointHoverRadius: 4,
            fill: true,
            data: newData,
          },
        ],
      }
      this.loaded = true
    },
    updateData2(value1: number, value2: number) {
      const newData1 = <number[]>[]
      const newData2 = <number[]>[]
      const v1 = Math.max(0, value1 || 0)
      const v2 = Math.max(0, value2 || 0)
      if (this.data.datasets) {
        newData1.push(...this.data.datasets[0].data, v1)
        newData2.push(...this.data.datasets[1].data, v2)
      } else {
        newData1.push(v1)
        newData2.push(v2)
      }
      if (newData1.length > 20) newData1.shift()
      if (newData2.length > 20) newData2.shift()
      const [lbl1, lbl2] = this.dualLabels
      this.data = {
        labels: this.labels.slice(0, newData1.length),
        datasets: [
          {
            label: lbl1,
            backgroundColor: 'rgba(229, 184, 75, 0.16)',
            borderColor: '#E5B84B',
            borderWidth: 2,
            tension: 0.36,
            pointRadius: 0,
            pointHoverRadius: 4,
            fill: true,
            data: newData1,
          },
          {
            label: lbl2,
            backgroundColor: 'rgba(52, 211, 153, 0.12)',
            borderColor: '#34D399',
            borderWidth: 2,
            tension: 0.36,
            pointRadius: 0,
            pointHoverRadius: 4,
            fill: true,
            data: newData2,
          },
        ],
      }
      this.loaded = true
    },
  },
  watch: {
    tilesData(v: any) {
      if (!v) return
      switch (this.$props.type) {
        case 'h-cpu':
          if (v.cpu !== undefined) this.updateData1(v.cpu)
          break
        case 'h-mem':
          if (v.mem?.total) this.updateData1((v.mem.current * 100) / v.mem.total)
          break
        case 'h-net':
          if (v.net) {
            if (this.oldValues.net.sent !== undefined) {
              const downSpeed = (v.net.recv - this.oldValues.net.recv) / 2
              const upSpeed = (v.net.sent - this.oldValues.net.sent) / 2
              this.updateData2(upSpeed, downSpeed)
            } else {
              this.updateData2(0, 0)
            }
            this.oldValues.net = v.net
          }
          break
        case 'hp-net':
          if (v.net) {
            if (this.oldValues.net.psent !== undefined) {
              const downSpeed = (v.net.precv - this.oldValues.net.precv) / 2
              const upSpeed = (v.net.psent - this.oldValues.net.psent) / 2
              this.updateData2(upSpeed, downSpeed)
            } else {
              this.updateData2(0, 0)
            }
            this.oldValues.net = v.net
          }
          break
        case 'h-dio':
          if (v.dio) {
            if (this.oldValues.dio.read !== undefined) {
              const downSpeed = (v.dio.read - this.oldValues.dio.read) / 2
              const upSpeed = (v.dio.write - this.oldValues.dio.write) / 2
              this.updateData2(upSpeed, downSpeed)
            } else {
              this.updateData2(0, 0)
            }
            this.oldValues.dio = v.dio
          }
          break
      }
    },
  },
}
</script>

<style scoped>
.zx-chart-wrap {
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
}
.zx-chart-legend {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 12px;
  font-size: 11px;
  opacity: 0.78;
  margin-bottom: 4px;
}
.zx-legend-item {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}
.zx-legend-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  display: inline-block;
}
.zx-legend-dot--up {
  background: #e5b84b;
}
.zx-legend-dot--down {
  background: #34d399;
}
.zx-chart-canvas {
  flex: 1;
  min-height: 138px;
  position: relative;
}
</style>
