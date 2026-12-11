<template>
  <LogVue v-model="logModal.visible" :control="logModal" :visible="logModal.visible" />
  <Backup v-model="backupModal.visible" :control="backupModal" :visible="backupModal.visible" />
  <UsageStats v-model:visible="usageStatsModal.visible" />

  <div class="zx-home">
    <!-- 顶部品牌横幅与快捷操作组 -->
    <div class="zx-toolbar zx-home__hero">
      <div class="d-flex align-center ga-3">
        <img src="@/assets/logo.svg" alt="Zephyr" class="zx-home-logo" width="44" height="44" />
        <div>
          <div class="d-flex align-center ga-2">
            <span class="zx-home__brand zx-gold-text zx-brand-font" lang="en">ZEPHYR</span>
            <v-chip v-if="tilesData.sys?.appVersion" size="x-small" color="primary" variant="tonal" class="zx-num">
              v{{ tilesData.sys.appVersion }}
            </v-chip>
          </div>
          <div class="zx-home__sub">
            {{ tilesData.sys?.hostName || 'Zephyr Console' }}
            <span v-if="tilesData.sys?.ipv4?.length" class="ms-2 zx-num opacity-80">· {{ tilesData.sys.ipv4[0] }}</span>
          </div>
        </div>
      </div>

      <div class="d-flex flex-wrap align-center ga-2">
        <v-dialog v-model="menu" :close-on-content-click="false" transition="scale-transition" max-width="760">
          <template v-slot:activator="{ props }">
            <v-btn v-bind="props" variant="tonal" color="primary" size="small" prepend-icon="mdi-view-dashboard-edit-outline">
              {{ $t('main.tiles') }}
            </v-btn>
          </template>
          <v-card rounded="xl">
            <v-card-title class="d-flex align-center justify-space-between">
              <span>{{ $t('main.tiles') }}</span>
              <v-btn icon="mdi-close" variant="text" size="small" @click="menu = false" />
            </v-card-title>
            <v-divider></v-divider>
            <v-card-text class="pt-3">
              <div v-for="items in menuItems" :key="items.title" class="mb-3">
                <div class="text-subtitle-2 font-weight-bold text-primary mb-1">{{ items.title }}</div>
                <v-row no-gutters>
                  <v-col cols="12" sm="6" md="3" v-for="item in items.value" :key="item.value">
                    <v-switch
                      density="compact"
                      v-model="reloadItems"
                      :value="item.value"
                      color="primary"
                      :label="item.title"
                      hide-details
                    ></v-switch>
                  </v-col>
                </v-row>
              </div>
            </v-card-text>
          </v-card>
        </v-dialog>

        <v-btn variant="tonal" size="small" prepend-icon="mdi-backup-restore" @click="backupModal.visible = true">
          {{ $t('main.backup.title') }}
        </v-btn>
        <v-btn variant="tonal" size="small" prepend-icon="mdi-text-box-search-outline" @click="logModal.visible = true">
          {{ $t('basic.log.title') }}
        </v-btn>
        <v-btn variant="tonal" size="small" prepend-icon="mdi-chart-box-outline" @click="usageStatsModal.visible = true">
          {{ $t('main.stats.title') }}
        </v-btn>
      </div>
    </div>

    <!-- 4 维核心态势概览卡 -->
    <v-row class="mb-2">
      <!-- 1. Sing-Box 核心引擎 -->
      <v-col cols="12" sm="6" lg="3">
        <v-card variant="elevated" class="zx-kpi-card">
          <div class="zx-kpi__top">
            <span class="zx-kpi__label">Sing-Box</span>
            <div class="zx-kpi__icon zx-kpi__icon--emerald">
              <v-icon icon="mdi-lightning-bolt-outline" size="20" />
            </div>
          </div>
          <div class="d-flex align-center justify-space-between mt-2">
            <div class="d-flex align-center ga-2">
              <span class="zx-dot" :class="tilesData.sbd?.running ? 'zx-dot--online' : 'zx-dot--error'"></span>
              <span class="zx-kpi__value">{{ tilesData.sbd?.running ? $t('online') : $t('disable') }}</span>
            </div>
            <v-btn
              v-if="tilesData.sbd?.running"
              size="x-small"
              variant="tonal"
              color="warning"
              prepend-icon="mdi-restart"
              :loading="loading"
              @click="restartSingbox"
            >
              {{ $t('actions.restartSb') }}
            </v-btn>
          </div>
          <div class="zx-kpi__meta zx-num mt-2">
            <span>{{ $t('main.info.uptime') }}: {{ tilesData.sbd?.stats?.Uptime ? HumanReadable.formatSecond(tilesData.sbd.stats.Uptime) : '-' }}</span>
            <span v-if="tilesData.sbd?.stats?.Alloc">{{ HumanReadable.sizeFormat(tilesData.sbd.stats.Alloc) }}</span>
          </div>
        </v-card>
      </v-col>

      <!-- 2. 入站节点态势 -->
      <v-col cols="12" sm="6" lg="3">
        <v-card variant="elevated" class="zx-kpi-card zx-kpi-card--clickable" @click="router.push('/inbounds')">
          <div class="zx-kpi__top">
            <span class="zx-kpi__label">{{ $t('pages.inbounds') }}</span>
            <div class="zx-kpi__icon zx-kpi__icon--gold">
              <v-icon icon="mdi-tray-arrow-down" size="20" />
            </div>
          </div>
          <div class="d-flex align-baseline ga-2 mt-2">
            <span class="zx-kpi__value zx-num">{{ totalInbounds }}</span>
            <span class="text-caption opacity-70">/ {{ onlineInbounds }} {{ $t('online') }}</span>
          </div>
          <div class="zx-kpi__meta zx-num mt-2">
            <span v-if="invalidatedInbounds > 0" class="text-error font-weight-bold">
              <v-icon icon="mdi-alert-circle" size="13" class="me-1" />{{ invalidatedInbounds }} {{ $t('device.invalidated') }}
            </span>
            <span v-else class="text-success">
              <v-icon icon="mdi-shield-check-outline" size="14" class="me-1" />{{ $t('device.limitOptions') }}
            </span>
          </div>
        </v-card>
      </v-col>

      <!-- 3. 用户与设备态势 -->
      <v-col cols="12" sm="6" lg="3">
        <v-card variant="elevated" class="zx-kpi-card zx-kpi-card--clickable" @click="router.push('/clients')">
          <div class="zx-kpi__top">
            <span class="zx-kpi__label">{{ $t('pages.clients') }}</span>
            <div class="zx-kpi__icon zx-kpi__icon--blue">
              <v-icon icon="mdi-account-group-outline" size="20" />
            </div>
          </div>
          <div class="d-flex align-baseline ga-2 mt-2">
            <span class="zx-kpi__value zx-num">{{ totalClients }}</span>
            <v-chip size="x-small" :color="onlineClients > 0 ? 'success' : 'default'" variant="tonal" class="zx-num">
              {{ onlineClients }} {{ $t('online') }}
            </v-chip>
          </div>
          <div class="zx-kpi__meta zx-num mt-2">
            <span>{{ $t('device.count') }}: {{ totalRecordedDevices }} {{ $t('device.unit') }}</span>
          </div>
        </v-card>
      </v-col>

      <!-- 4. 全局流量汇总 -->
      <v-col cols="12" sm="6" lg="3">
        <v-card variant="elevated" class="zx-kpi-card" @click="usageStatsModal.visible = true" style="cursor: pointer;">
          <div class="zx-kpi__top">
            <span class="zx-kpi__label">{{ $t('main.stats.totalUsage') }}</span>
            <div class="zx-kpi__icon zx-kpi__icon--amber">
              <v-icon icon="mdi-swap-vertical-bold" size="20" />
            </div>
          </div>
          <div class="d-flex align-baseline ga-2 mt-2">
            <span class="zx-kpi__value zx-num">{{ (totalTraffic.up + totalTraffic.down) > 0 ? HumanReadable.sizeFormat(totalTraffic.up + totalTraffic.down) : '0 B' }}</span>
          </div>
          <div class="zx-kpi__meta zx-num mt-2">
            <span class="text-primary">↑ {{ totalTraffic.up > 0 ? HumanReadable.sizeFormat(totalTraffic.up) : '0 B' }}</span>
            <span class="text-secondary">↓ {{ totalTraffic.down > 0 ? HumanReadable.sizeFormat(totalTraffic.down) : '0 B' }}</span>
          </div>
        </v-card>
      </v-col>
    </v-row>

    <!-- 可自定义实时监控磁贴 -->
    <v-row v-if="reloadItems.length > 0">
      <v-col cols="12" sm="6" md="4" lg="3" v-for="i in reloadItems" :key="i">
        <v-card variant="outlined" class="zx-tile-card">
          <div class="zx-tile-card__head">
            <span class="zx-tile-card__title">
              {{ menuItems.flatMap(cat => cat.value).find(m => m.value == i)?.title }}
            </span>
            <div>
              <v-btn
                v-if="i == 'i-sys'"
                icon="mdi-refresh"
                variant="text"
                size="x-small"
                color="primary"
                @click="reloadSys()"
                v-tooltip:top="$t('actions.update')"
              />
              <v-chip
                v-if="i == 'h-net' && tilesData.net"
                size="x-small"
                color="primary"
                variant="tonal"
                class="zx-num"
                v-tooltip:top="'↓ ' + HumanReadable.sizeFormat(tilesData.net?.recv) + '  |  ↑ ' + HumanReadable.sizeFormat(tilesData.net?.sent)"
              >
                ↓{{ HumanReadable.sizeFormat(tilesData.net?.recv, 0) }}
              </v-chip>
            </div>
          </div>

          <v-card-text class="zx-tile-card__body">
            <Gauge :tilesData="tilesData" :type="i" v-if="i.charAt(0) == 'g'" />
            <History :tilesData="tilesData" :type="i" v-if="i.charAt(0) == 'h'" />

            <div v-if="i == 'i-sys'" class="zx-kv-list">
              <div class="zx-kv-row">
                <span class="zx-kv-key">{{ $t('main.info.host') }}</span>
                <span class="zx-kv-val text-truncate">{{ tilesData.sys?.hostName || '-' }}</span>
              </div>
              <div class="zx-kv-row">
                <span class="zx-kv-key">{{ $t('main.info.cpu') }}</span>
                <span class="zx-kv-val">
                  <v-chip density="compact" size="small" variant="tonal" class="zx-num">
                    <v-tooltip activator="parent" location="top" style="direction: ltr;">
                      {{ tilesData.sys?.cpuType }}
                    </v-tooltip>
                    {{ tilesData.sys?.cpuCount ?? 0 }} {{ $t('main.info.core') }}
                  </v-chip>
                </span>
              </div>
              <div class="zx-kv-row">
                <span class="zx-kv-key">IP</span>
                <span class="zx-kv-val d-flex ga-1 justify-end">
                  <v-chip density="compact" size="small" color="primary" variant="flat" v-if="tilesData.sys?.ipv4?.length > 0">
                    <v-tooltip activator="parent" location="top" style="direction: ltr;">
                      <span v-html="tilesData.sys?.ipv4?.join('<br />')"></span>
                    </v-tooltip>
                    IPv4
                  </v-chip>
                  <v-chip density="compact" size="small" color="secondary" variant="tonal" v-if="tilesData.sys?.ipv6?.length > 0">
                    <v-tooltip activator="parent" location="top" style="direction: ltr;">
                      <span v-html="tilesData.sys?.ipv6?.join('<br />')"></span>
                    </v-tooltip>
                    IPv6
                  </v-chip>
                </span>
              </div>
              <div class="zx-kv-row">
                <span class="zx-kv-key">Zephyr</span>
                <span class="zx-kv-val">
                  <v-chip density="compact" size="small" color="primary" variant="tonal" class="zx-num">
                    v{{ tilesData.sys?.appVersion || '-' }}
                  </v-chip>
                </span>
              </div>
              <div class="zx-kv-row">
                <span class="zx-kv-key">{{ $t('main.info.uptime') }}</span>
                <span
                  class="zx-kv-val zx-num"
                  v-tooltip:top="$t('main.info.startupTime') + ': ' + new Date((tilesData.sys?.bootTime || 0) * 1000).toLocaleString(locale)"
                >
                  {{ tilesData.sys?.bootTime ? HumanReadable.formatSecond((Date.now() / 1000) - tilesData.sys.bootTime) : '-' }}
                </span>
              </div>
            </div>

            <div v-if="i == 'i-sbd'" class="zx-kv-list">
              <div class="zx-kv-row">
                <span class="zx-kv-key">{{ $t('main.info.running') }}</span>
                <span class="zx-kv-val d-flex align-center ga-1 justify-end">
                  <v-chip density="compact" size="small" :color="tilesData.sbd?.running ? 'success' : 'error'" variant="flat">
                    {{ tilesData.sbd?.running ? $t('yes') : $t('no') }}
                  </v-chip>
                  <v-btn
                    v-if="tilesData.sbd?.running && !loading"
                    icon="mdi-restart"
                    size="x-small"
                    variant="text"
                    color="warning"
                    @click="restartSingbox()"
                    v-tooltip:top="$t('actions.restartSb')"
                  />
                </span>
              </div>
              <div class="zx-kv-row">
                <span class="zx-kv-key">{{ $t('main.info.memory') }}</span>
                <span class="zx-kv-val zx-num">
                  {{ tilesData.sbd?.stats?.Alloc ? HumanReadable.sizeFormat(tilesData.sbd.stats.Alloc) : '-' }}
                </span>
              </div>
              <div class="zx-kv-row">
                <span class="zx-kv-key">{{ $t('main.info.threads') }}</span>
                <span class="zx-kv-val zx-num">{{ tilesData.sbd?.stats?.NumGoroutine ?? '-' }}</span>
              </div>
              <div class="zx-kv-row">
                <span class="zx-kv-key">{{ $t('main.info.uptime') }}</span>
                <span class="zx-kv-val zx-num">{{ tilesData.sbd?.stats?.Uptime ? HumanReadable.formatSecond(tilesData.sbd.stats.Uptime) : '-' }}</span>
              </div>
              <div class="zx-kv-row">
                <span class="zx-kv-key">{{ $t('online') }}</span>
                <span class="zx-kv-val d-flex ga-1 justify-end" v-if="tilesData.sbd?.running">
                  <v-chip density="compact" size="x-small" color="primary" variant="flat" v-if="Data().onlines.user" class="zx-num">
                    <v-tooltip activator="parent" location="top">
                      <span v-text="$t('pages.clients')" style="font-weight: bold;"></span><br />
                      <span v-for="user in Data().onlines.user" :key="user">{{ user }}<br /></span>
                    </v-tooltip>
                    {{ Data().onlines.user?.length ?? 0 }}
                  </v-chip>
                  <v-chip density="compact" size="x-small" color="success" variant="flat" v-if="Data().onlines.inbound" class="zx-num">
                    <v-tooltip activator="parent" location="top">
                      <span v-text="$t('pages.inbounds')" style="font-weight: bold;"></span><br />
                      <span v-for="inb in Data().onlines.inbound" :key="inb">{{ inb }}<br /></span>
                    </v-tooltip>
                    {{ Data().onlines.inbound?.length ?? 0 }}
                  </v-chip>
                  <v-chip density="compact" size="x-small" color="info" variant="flat" v-if="Data().onlines.outbound" class="zx-num">
                    <v-tooltip activator="parent" location="top">
                      <span v-text="$t('pages.outbounds')" style="font-weight: bold;"></span><br />
                      <span v-for="outb in Data().onlines.outbound" :key="outb">{{ outb }}<br /></span>
                    </v-tooltip>
                    {{ Data().onlines.outbound?.length ?? 0 }}
                  </v-chip>
                </span>
              </div>
            </div>
          </v-card-text>
        </v-card>
      </v-col>
    </v-row>
  </div>
</template>

<script lang="ts" setup>
import HttpUtils from '@/plugins/httputil'
import { HumanReadable } from '@/plugins/utils'
import Data from '@/store/modules/data'
import Gauge from '@/components/tiles/Gauge.vue'
import History from '@/components/tiles/History.vue'
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { i18n, locale } from '@/locales'
import LogVue from '@/layouts/modals/Logs.vue'
import Backup from '@/layouts/modals/Backup.vue'
import UsageStats from '@/layouts/modals/UsageStats.vue'

const router = useRouter()
const loading = ref(false)
const menu = ref(false)

const menuItems = computed(() => [
  {
    title: i18n.global.t('main.gauges'),
    value: [
      { title: i18n.global.t('main.gauge.cpu'), value: 'g-cpu' },
      { title: i18n.global.t('main.gauge.mem'), value: 'g-mem' },
      { title: i18n.global.t('main.gauge.dsk'), value: 'g-dsk' },
      { title: i18n.global.t('main.gauge.swp'), value: 'g-swp' },
    ],
  },
  {
    title: i18n.global.t('main.charts'),
    value: [
      { title: i18n.global.t('main.chart.cpu'), value: 'h-cpu' },
      { title: i18n.global.t('main.chart.mem'), value: 'h-mem' },
      { title: i18n.global.t('main.chart.net'), value: 'h-net' },
      { title: i18n.global.t('main.chart.pnet'), value: 'hp-net' },
      { title: i18n.global.t('main.chart.dio'), value: 'h-dio' },
    ],
  },
  {
    title: i18n.global.t('main.infos'),
    value: [
      { title: i18n.global.t('main.info.sys'), value: 'i-sys' },
      { title: i18n.global.t('main.info.sbd'), value: 'i-sbd' },
    ],
  },
])

const tilesData = ref(<any>{})

// KPI 聚合计算
const totalInbounds = computed(() => Data().inbounds?.length ?? 0)
const onlineInbounds = computed(() => Data().onlines?.inbound?.length ?? 0)
const invalidatedInbounds = computed(() => (Data().inbounds ?? []).filter((i: any) => i.invalidated).length)

const totalClients = computed(() => Data().clients?.length ?? 0)
const onlineClients = computed(() => Data().onlines?.user?.length ?? 0)
const totalRecordedDevices = computed(() =>
  (Data().clients ?? []).reduce((acc: number, c: any) => acc + (c.device_count ?? 0), 0)
)

const totalTraffic = computed(() => {
  const clients = Data().clients ?? []
  if (clients.length > 0) {
    return clients.reduce(
      (acc: { up: number; down: number }, c: any) => {
        acc.up += Number(c.up || 0)
        acc.down += Number(c.down || 0)
        return acc
      },
      { up: 0, down: 0 }
    )
  }
  return {
    up: Number(tilesData.value?.net?.sent || 0),
    down: Number(tilesData.value?.net?.recv || 0),
  }
})

const reloadItems = computed({
  get() {
    return Data().reloadItems.filter((x: string) => x && x.length > 0)
  },
  set(v: string[]) {
    const clean = v.filter((x: string) => x && x.length > 0)
    Data().reloadItems = clean
    localStorage.setItem('reloadItems', clean.join(','))
  },
})

const reloadData = async () => {
  const tileReqs = reloadItems.value.map((r: string) => r.split('-')[1])
  const baseReqs = tilesData.value?.sys?.appVersion ? ['sbd', 'net'] : ['sys', 'sbd', 'net']
  const request = [...new Set([...baseReqs, ...tileReqs])]
  const data = await HttpUtils.get('api/status', { r: request.join(',') })
  if (data.success) {
    tilesData.value = {
      ...tilesData.value,
      ...data.obj,
      sys: data.obj?.sys ?? tilesData.value?.sys,
    }
  }
}

const reloadSys = async () => {
  const data = await HttpUtils.get('api/status', { r: 'sys' })
  if (data.success) {
    tilesData.value.sys = data.obj.sys
  }
}

let intervalId: ReturnType<typeof setInterval> | null = null

const startTimer = () => {
  if (intervalId) return
  intervalId = setInterval(() => {
    reloadData()
  }, 2000)
}

const stopTimer = () => {
  if (intervalId) {
    clearInterval(intervalId)
    intervalId = null
  }
}

onMounted(() => {
  // 首次访问（未配置过磁贴偏好）时默认展示核心 4 磁贴，避免首页空白
  if (localStorage.getItem('reloadItems') === null) {
    const defaults = ['g-cpu', 'g-mem', 'h-net', 'i-sys']
    Data().reloadItems = defaults
    localStorage.setItem('reloadItems', defaults.join(','))
  }
  reloadData()
  startTimer()
})

onBeforeUnmount(() => {
  stopTimer()
})

const logModal = ref({ visible: false })
const backupModal = ref({ visible: false })
const usageStatsModal = ref({ visible: false })

const restartSingbox = async () => {
  loading.value = true
  await HttpUtils.post('api/restartSb', {})
  await reloadData()
  loading.value = false
}
</script>

<style scoped>
.zx-home__hero {
  padding: 14px 18px;
}
.zx-home__brand {
  font-size: 20px;
  font-weight: 800;
  letter-spacing: 0.2em;
}
.zx-home__sub {
  font-size: 12px;
  opacity: 0.68;
  margin-top: 1px;
}

.zx-kpi-card {
  padding: 16px 18px;
  height: 100%;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
}
.zx-kpi-card--clickable {
  cursor: pointer;
}
.zx-kpi-card--clickable:hover {
  transform: translateY(-2px);
}
.zx-kpi__top {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.zx-kpi__label {
  font-size: 12.5px;
  font-weight: 600;
  opacity: 0.72;
  letter-spacing: 0.02em;
}
.zx-kpi__icon {
  width: 36px;
  height: 36px;
  border-radius: 10px;
  display: grid;
  place-items: center;
}
.zx-kpi__icon--gold {
  background: rgba(229, 184, 75, 0.14);
  color: rgb(var(--v-theme-primary));
}
.zx-kpi__icon--emerald {
  background: rgba(34, 197, 94, 0.14);
  color: rgb(var(--v-theme-success));
}
.zx-kpi__icon--blue {
  background: rgba(56, 189, 248, 0.14);
  color: rgb(var(--v-theme-info));
}
.zx-kpi__icon--amber {
  background: rgba(245, 158, 11, 0.14);
  color: rgb(var(--v-theme-warning));
}
.zx-kpi__value {
  font-size: 24px;
  font-weight: 800;
  line-height: 1.2;
}
.zx-kpi__meta {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 12px;
  opacity: 0.78;
  padding-top: 8px;
  border-top: 1px dashed rgba(212, 165, 49, 0.16);
}

.zx-tile-card {
  height: 236px;
  display: flex;
  flex-direction: column;
}
.zx-tile-card__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 16px 6px;
}
.zx-tile-card__title {
  font-size: 14px;
  font-weight: 700;
  letter-spacing: 0.02em;
}
.zx-tile-card__body {
  flex: 1;
  display: flex;
  flex-direction: column;
  justify-content: center;
  padding: 4px 16px 14px !important;
  overflow: hidden;
}

.zx-kv-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
  width: 100%;
}
.zx-kv-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  font-size: 13px;
}
.zx-kv-key {
  opacity: 0.68;
  flex-shrink: 0;
}
.zx-kv-val {
  font-weight: 600;
  text-align: right;
  min-width: 0;
}
</style>
