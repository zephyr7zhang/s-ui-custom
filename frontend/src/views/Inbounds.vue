<template>
  <InboundVue
    v-model="modal.visible"
    :visible="modal.visible"
    :id="modal.id"
    :inTags="inTags"
    :tlsConfigs="tlsConfigs"
    @close="closeModal"
  />
  <Stats
    v-model="stats.visible"
    :visible="stats.visible"
    :resource="stats.resource"
    :tag="stats.tag"
    @close="closeStats"
  />
  <DeviceRecords
    v-model="deviceModal.visible"
    :visible="deviceModal.visible"
    mode="inbound"
    :inboundId="deviceModal.inboundId"
    :titleTag="deviceModal.tag"
    @close="closeDeviceModal"
  />
  <DeviceLimitLogs
    v-model="logsModal"
    :visible="logsModal"
    @close="logsModal = false"
  />

  <!-- 顶部直达检索与操作工具栏 -->
  <div class="zx-toolbar">
    <div class="d-flex flex-wrap align-center ga-2 flex-grow-1">
      <v-text-field
        v-model="searchQuery"
        density="compact"
        hide-details
        clearable
        prepend-inner-icon="mdi-magnify"
        :placeholder="`${$t('objects.tag')} / ${$t('protocol')} / ${$t('in.port')}`"
        style="max-width: 280px; min-width: 200px;"
      />
      <div class="d-flex align-center ga-1">
        <v-chip
          size="small"
          :color="statusFilter === 'all' ? 'primary' : undefined"
          :variant="statusFilter === 'all' ? 'flat' : 'tonal'"
          style="cursor: pointer;"
          @click="statusFilter = 'all'"
        >
          {{ $t('all') }} ({{ inbounds.length }})
        </v-chip>
        <v-chip
          size="small"
          :color="statusFilter === 'online' ? 'success' : undefined"
          :variant="statusFilter === 'online' ? 'flat' : 'tonal'"
          style="cursor: pointer;"
          @click="statusFilter = 'online'"
        >
          {{ $t('online') }} ({{ onlineCount }})
        </v-chip>
        <v-chip
          v-if="invalidatedCount > 0 || statusFilter === 'invalidated'"
          size="small"
          :color="statusFilter === 'invalidated' ? 'error' : 'error'"
          :variant="statusFilter === 'invalidated' ? 'flat' : 'tonal'"
          style="cursor: pointer;"
          @click="statusFilter = statusFilter === 'invalidated' ? 'all' : 'invalidated'"
        >
          {{ $t('device.invalidated') }} ({{ invalidatedCount }})
        </v-chip>
      </div>
    </div>

    <div class="d-flex flex-wrap align-center ga-2">
      <v-btn color="secondary" variant="tonal" prepend-icon="mdi-shield-alert-outline" @click="logsModal = true">
        {{ $t('device.limitLogs') }}
      </v-btn>
      <v-btn color="primary" prepend-icon="mdi-plus" @click="showModal(0)">
        {{ $t('actions.add') }}
      </v-btn>
    </div>
  </div>

  <!-- 节点卡片网格 -->
  <v-row>
    <v-col cols="12" sm="6" md="4" lg="3" v-for="item in filteredInbounds" :key="item.tag">
      <v-card
        variant="elevated"
        class="zx-node-card"
        :class="{ 'zx-node-card--invalid': item.invalidated }"
      >
        <!-- 卡片头部：状态灯 + 标签 + 协议胶囊 -->
        <div class="zx-node-card__head">
          <div class="d-flex align-center ga-2 min-w-0">
            <span
              class="zx-dot"
              :class="item.invalidated ? 'zx-dot--error' : onlines.includes(item.tag) ? 'zx-dot--online' : 'zx-dot--idle'"
            ></span>
            <span class="zx-node-card__title text-truncate" :title="item.tag">{{ item.tag }}</span>
          </div>
          <div class="d-flex align-center ga-1 flex-shrink-0">
            <v-chip v-if="item.invalidated" size="x-small" color="error" variant="flat">
              {{ $t('device.invalidated') }}
            </v-chip>
            <v-chip size="x-small" color="primary" variant="tonal" class="text-uppercase font-weight-bold">
              {{ item.type }}
            </v-chip>
          </div>
        </div>

        <v-card-text class="pt-2 pb-3">
          <v-alert
            v-if="item.invalidated"
            type="error"
            variant="tonal"
            density="compact"
            class="mb-3 text-caption"
          >
            {{ $t('device.invalidatedBadge', { count: item.device_count ?? 0, max: item.max_devices ?? 0 }) }}
          </v-alert>

          <div class="zx-node-meta">
            <div class="zx-node-row">
              <span class="zx-node-key">{{ $t('objects.listen') }}</span>
              <span class="zx-node-val zx-mono" dir="ltr">
                {{ item.listen || '::' }}:<strong class="text-primary">{{ item.listen_port }}</strong>
              </span>
            </div>

            <div class="zx-node-row">
              <span class="zx-node-key">{{ $t('objects.tls') }}</span>
              <span class="zx-node-val">
                <v-chip
                  size="x-small"
                  :color="item.tls_id > 0 ? 'success' : 'default'"
                  variant="tonal"
                  :prepend-icon="item.tls_id > 0 ? 'mdi-lock-check-outline' : 'mdi-lock-open-variant-outline'"
                >
                  {{ item.tls_id > 0 ? $t('enable') : $t('disable') }}
                </v-chip>
              </span>
            </div>

            <div class="zx-node-row">
              <span class="zx-node-key">{{ $t('pages.clients') }}</span>
              <span class="zx-node-val zx-num">
                <template v-if="item.users">
                  <v-chip size="x-small" variant="tonal" class="zx-num">
                    <v-tooltip activator="parent" dir="ltr" location="top" v-if="item.users.length > 0">
                      <span v-for="u in item.users" :key="u">{{ u }}<br /></span>
                    </v-tooltip>
                    {{ item.users.length }}
                  </v-chip>
                </template>
                <template v-else>-</template>
              </span>
            </div>

            <div class="zx-node-row">
              <span class="zx-node-key">{{ $t('device.count') }}</span>
              <span class="zx-node-val">
                <v-chip
                  density="comfortable"
                  size="x-small"
                  :color="deviceChipColor(item)"
                  :variant="item.invalidated ? 'flat' : 'tonal'"
                  prepend-icon="mdi-devices"
                  class="zx-num"
                  style="cursor: pointer;"
                  @click="showDevices(item)"
                >
                  <template v-if="(item.max_devices ?? 0) > 0">
                    {{ item.device_count ?? 0 }} / {{ item.max_devices }} {{ $t('device.unit') }}
                  </template>
                  <template v-else>
                    {{ item.device_count ?? 0 }} {{ $t('device.unit') }}
                  </template>
                </v-chip>
              </span>
            </div>

            <!-- 有限额时展示设备配额进度条 -->
            <v-progress-linear
              v-if="(item.max_devices ?? 0) > 0"
              :model-value="Math.min(100, Math.round(((item.device_count ?? 0) * 100) / item.max_devices))"
              :color="deviceChipColor(item)"
              height="5"
              rounded
              class="mt-1"
            />

            <div class="zx-node-row">
              <span class="zx-node-key">{{ $t('online') }}</span>
              <span class="zx-node-val">
                <v-chip v-if="item.invalidated" size="x-small" color="error" variant="outlined">
                  {{ $t('device.invalidated') }}
                </v-chip>
                <v-chip v-else-if="onlines.includes(item.tag)" size="x-small" color="success" variant="flat">
                  {{ $t('online') }}
                </v-chip>
                <span v-else class="opacity-50">-</span>
              </span>
            </div>
          </div>
        </v-card-text>

        <v-divider></v-divider>

        <v-card-actions class="px-2 py-1 d-flex align-center">
          <v-btn icon="mdi-pencil-outline" size="small" variant="text" @click="showModal(item.id)" v-tooltip:top="$t('actions.edit')" />
          <v-btn icon="mdi-devices" size="small" variant="text" color="primary" @click="showDevices(item)" v-tooltip:top="$t('device.manage')" />
          <v-btn
            v-if="item.invalidated"
            icon="mdi-restore"
            size="small"
            variant="text"
            color="success"
            @click="restoreOverlay[item.id] = true"
            v-tooltip:top="$t('device.restoreNode')"
          />
          <v-btn
            v-if="Data().enableTraffic"
            icon="mdi-chart-line"
            size="small"
            variant="text"
            @click="showStats(item.tag)"
            v-tooltip:top="$t('stats.graphTitle')"
          />
          <v-spacer />
          <v-btn
            icon="mdi-trash-can-outline"
            size="small"
            variant="text"
            color="error"
            @click="delOverlay[item.id] = true"
            v-tooltip:top="$t('actions.del')"
          />

          <v-overlay
            v-model="restoreOverlay[item.id]"
            contained
            class="align-center justify-center"
          >
            <v-card :title="$t('device.restoreNode')" rounded="lg" max-width="260">
              <v-divider></v-divider>
              <v-card-text class="text-caption">{{ $t('device.confirmRestore') }}</v-card-text>
              <v-card-actions>
                <v-spacer />
                <v-btn size="small" variant="outlined" @click="restoreOverlay[item.id] = false">{{ $t('no') }}</v-btn>
                <v-btn size="small" color="success" variant="flat" @click="restoreInbound(item.id)">{{ $t('yes') }}</v-btn>
              </v-card-actions>
            </v-card>
          </v-overlay>

          <v-overlay
            v-model="delOverlay[item.id]"
            contained
            class="align-center justify-center"
          >
            <v-card :title="$t('actions.del')" rounded="lg" min-width="220">
              <v-divider></v-divider>
              <v-card-text>{{ $t('confirm') }}</v-card-text>
              <v-card-actions>
                <v-spacer />
                <v-btn size="small" variant="outlined" @click="delOverlay[item.id] = false">{{ $t('no') }}</v-btn>
                <v-btn size="small" color="error" variant="flat" @click="delInbound(item.id)">{{ $t('yes') }}</v-btn>
              </v-card-actions>
            </v-card>
          </v-overlay>
        </v-card-actions>
      </v-card>
    </v-col>
  </v-row>
</template>

<script lang="ts" setup>
import Data from '@/store/modules/data'
import InboundVue from '@/layouts/modals/Inbound.vue'
import Stats from '@/layouts/modals/Stats.vue'
import DeviceRecords from '@/layouts/modals/DeviceRecords.vue'
import DeviceLimitLogs from '@/layouts/modals/DeviceLimitLogs.vue'
import HttpUtils from '@/plugins/httputil'
import { i18n } from '@/locales'
import { push } from 'notivue'
import { computed, ref } from 'vue'
import { Inbound } from '@/types/inbounds'

const searchQuery = ref('')
const statusFilter = ref<'all' | 'online' | 'invalidated'>('all')

const inbounds = computed((): any[] => {
  return <Inbound[]>Data().inbounds ?? []
})

const onlines = computed(() => {
  return Data().onlines.inbound ?? []
})

const onlineCount = computed(() => inbounds.value.filter((i: any) => !i.invalidated && onlines.value.includes(i.tag)).length)
const invalidatedCount = computed(() => inbounds.value.filter((i: any) => i.invalidated).length)

const filteredInbounds = computed(() => {
  const q = (searchQuery.value || '').trim().toLowerCase()
  return inbounds.value.filter((item: any) => {
    if (statusFilter.value === 'online' && (item.invalidated || !onlines.value.includes(item.tag))) return false
    if (statusFilter.value === 'invalidated' && !item.invalidated) return false
    if (!q) return true
    return (
      String(item.tag || '').toLowerCase().includes(q) ||
      String(item.type || '').toLowerCase().includes(q) ||
      String(item.listen_port || '').includes(q)
    )
  })
})

const tlsConfigs = computed((): any[] => {
  return <any[]>Data().tlsConfigs
})

const inTags = computed((): string[] => {
  return [
    ...(inbounds.value?.map((i: any) => i.tag) ?? []),
    ...(Data().endpoints?.filter((e: any) => e.listen_port > 0).map((e: any) => e.tag) ?? []),
  ]
})

const modal = ref({
  visible: false,
  id: 0,
})

const delOverlay = ref<Record<number, boolean>>({})
const restoreOverlay = ref<Record<number, boolean>>({})

const showModal = (id: number) => {
  modal.value.id = id
  modal.value.visible = true
}
const closeModal = () => {
  modal.value.visible = false
}

const delInbound = async (id: number) => {
  const target = inbounds.value.find((i: any) => i.id == id)
  if (!target) return
  const success = await Data().save('inbounds', 'del', target.tag)
  if (success) delOverlay.value[id] = false
}

const restoreInbound = async (id: number) => {
  const msg = await HttpUtils.post('api/restoreInbound', { id })
  if (msg.success) {
    if (msg.obj) Data().setNewData(msg.obj)
    restoreOverlay.value[id] = false
    push.success({
      title: i18n.global.t('success'),
      message: i18n.global.t('actions.restoreInbound'),
      duration: 4000,
    })
  }
}

const deviceChipColor = (item: any) => {
  if (item.invalidated) return 'error'
  const max = item.max_devices ?? 0
  const cnt = item.device_count ?? 0
  if (max > 0 && cnt >= max) return 'warning'
  return cnt > 0 ? 'primary' : 'default'
}

const deviceModal = ref({
  visible: false,
  inboundId: 0,
  tag: '',
})
const showDevices = (item: any) => {
  deviceModal.value.inboundId = item.id
  deviceModal.value.tag = item.tag
  deviceModal.value.visible = true
}
const closeDeviceModal = () => {
  deviceModal.value.visible = false
}

const logsModal = ref(false)

const stats = ref({
  visible: false,
  resource: 'inbound',
  tag: '',
})

const showStats = (tag: string) => {
  stats.value.tag = tag
  stats.value.visible = true
}
const closeStats = () => {
  stats.value.visible = false
}
</script>

<style scoped>
.zx-node-card {
  height: 100%;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
}
.zx-node-card--invalid {
  border-color: rgba(244, 63, 94, 0.55) !important;
}
.zx-node-card__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 14px 16px 10px;
  border-bottom: 1px dashed rgba(212, 165, 49, 0.16);
}
.zx-node-card__title {
  font-size: 15.5px;
  font-weight: 700;
  letter-spacing: 0.01em;
}
.min-w-0 {
  min-width: 0;
}

.zx-node-meta {
  display: flex;
  flex-direction: column;
  gap: 9px;
}
.zx-node-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  font-size: 13px;
}
.zx-node-key {
  opacity: 0.66;
}
.zx-node-val {
  font-weight: 600;
  text-align: right;
}
</style>
