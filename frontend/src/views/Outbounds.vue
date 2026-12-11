<template>
  <OutboundVue
    v-model="modal.visible"
    :visible="modal.visible"
    :id="modal.id"
    :data="modal.data"
    :tags="outboundTags"
    @close="closeModal"
  />
  <OutboundBulk
    v-model="bulkModal.visible"
    :visible="bulkModal.visible"
    :outboundTags="outboundTags"
    @close="closeBulkModal"
  />
  <Stats
    v-model="stats.visible"
    :visible="stats.visible"
    :resource="stats.resource"
    :tag="stats.tag"
    @close="closeStats"
  />

  <div class="zx-toolbar">
    <div class="d-flex flex-wrap align-center ga-2 flex-grow-1">
      <v-text-field
        v-model="searchQuery"
        density="compact"
        hide-details
        clearable
        prepend-inner-icon="mdi-magnify"
        :placeholder="`${$t('objects.tag')} / ${$t('protocol')} / ${$t('in.addr')}`"
        style="max-width: 280px; min-width: 200px;"
      />
    </div>

    <div class="d-flex flex-wrap align-center ga-2">
      <v-btn
        color="secondary"
        variant="tonal"
        :loading="testingAll"
        prepend-icon="mdi-speedometer"
        :disabled="testingAll || outbounds.length === 0"
        @click="checkAllOutbounds"
      >
        {{ $t('actions.testAll') || 'Test all' }}
      </v-btn>
      <v-btn variant="tonal" prepend-icon="mdi-playlist-plus" @click="showBulkModal">
        {{ $t('actions.addbulk') }}
      </v-btn>
      <v-btn color="primary" prepend-icon="mdi-plus" @click="showModal(0)">
        {{ $t('actions.add') }}
      </v-btn>
    </div>
  </div>

  <v-row>
    <v-col cols="12" sm="6" md="4" lg="3" v-for="item in filteredOutbounds" :key="item.tag">
      <v-card variant="elevated" class="zx-node-card">
        <div class="zx-node-card__head">
          <div class="d-flex align-center ga-2 min-w-0">
            <span class="zx-dot" :class="onlines.includes(item.tag) ? 'zx-dot--online' : 'zx-dot--idle'"></span>
            <span class="zx-node-card__title text-truncate" :title="item.tag">{{ item.tag }}</span>
          </div>
          <v-chip size="x-small" color="primary" variant="tonal" class="text-uppercase font-weight-bold">
            {{ item.type }}
          </v-chip>
        </div>

        <v-card-text class="pt-2 pb-3">
          <div class="zx-node-meta">
            <div class="zx-node-row">
              <span class="zx-node-key">{{ $t('in.addr') }}</span>
              <span class="zx-node-val zx-mono text-truncate" style="max-width: 160px;" :title="item.server">
                {{ item.server ?? '-' }}
              </span>
            </div>
            <div class="zx-node-row">
              <span class="zx-node-key">{{ $t('in.port') }}</span>
              <span class="zx-node-val zx-mono">{{ item.server_port ?? '-' }}</span>
            </div>
            <div class="zx-node-row">
              <span class="zx-node-key">{{ $t('objects.tls') }}</span>
              <span class="zx-node-val">
                {{ Object.hasOwn(item, 'tls') ? $t(item.tls?.enabled ? 'enable' : 'disable') : '-' }}
              </span>
            </div>
            <div class="zx-node-row">
              <span class="zx-node-key">{{ $t('online') }}</span>
              <span class="zx-node-val d-flex align-center ga-1 justify-end">
                <v-chip v-if="onlines.includes(item.tag)" size="x-small" color="success" variant="flat">
                  {{ $t('online') }}
                </v-chip>
                <span v-else-if="!checkResults[item.tag]" class="opacity-50">-</span>

                <template v-if="checkResults[item.tag]?.loading == false && checkResults[item.tag]">
                  <v-chip
                    v-if="checkResults[item.tag].success"
                    size="x-small"
                    color="secondary"
                    variant="tonal"
                    class="zx-num"
                  >
                    {{ checkResults[item.tag].data?.Delay + $t('date.ms') }}
                  </v-chip>
                  <v-tooltip v-else location="top" :text="checkResults[item.tag].errorMessage || $t('failed')">
                    <template v-slot:activator="{ props }">
                      <v-icon v-bind="props" size="small" color="error" icon="mdi-close-circle" />
                    </template>
                  </v-tooltip>
                </template>
              </span>
            </div>
          </div>
        </v-card-text>

        <v-divider></v-divider>

        <v-card-actions class="px-2 py-1 d-flex align-center">
          <v-btn icon="mdi-pencil-outline" size="small" variant="text" @click="showModal(item.id)" v-tooltip:top="$t('actions.edit')" />
          <v-btn
            icon="mdi-speedometer"
            size="small"
            variant="text"
            color="secondary"
            :loading="checkResults[item.tag]?.loading"
            @click="checkOutbound(item.tag)"
            v-tooltip:top="$t('actions.test')"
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
                <v-btn size="small" color="error" variant="flat" @click="delOutbound(item.tag, item.id)">{{ $t('yes') }}</v-btn>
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
import HttpUtils from '@/plugins/httputil'
import OutboundVue from '@/layouts/modals/Outbound.vue'
import OutboundBulk from '@/layouts/modals/OutboundBulk.vue'
import Stats from '@/layouts/modals/Stats.vue'
import { Outbound } from '@/types/outbounds'
import { computed, ref } from 'vue'

interface CheckResult {
  loading?: boolean
  success: boolean
  data?: { OK?: boolean; Delay?: number; Error?: string } | null
  errorMessage?: string
}

const searchQuery = ref('')
const checkResults = ref<Record<string, CheckResult>>({})

const checkOutbound = async (tag: string) => {
  checkResults.value = { ...checkResults.value, [tag]: { loading: true, success: false } }
  const msg = await HttpUtils.get('api/checkOutbound', { tag })
  const success = msg.success && msg.obj?.OK
  const errorMessage = success ? undefined : (msg.obj?.Error ?? msg.msg ?? '')
  checkResults.value = {
    ...checkResults.value,
    [tag]: { loading: false, success, data: msg.obj ?? null, errorMessage },
  }
}

const testingAll = ref(false)

const checkAllOutbounds = async () => {
  const list = outbounds.value
  if (list.length === 0) return
  testingAll.value = true
  try {
    await Promise.all(list.map(o => checkOutbound(o.tag)))
  } finally {
    testingAll.value = false
  }
}

const outbounds = computed((): any[] => {
  return <Outbound[]>Data().outbounds ?? []
})

const filteredOutbounds = computed(() => {
  const q = (searchQuery.value || '').trim().toLowerCase()
  if (!q) return outbounds.value
  return outbounds.value.filter(
    (item: any) =>
      String(item.tag || '').toLowerCase().includes(q) ||
      String(item.type || '').toLowerCase().includes(q) ||
      String(item.server || '').toLowerCase().includes(q)
  )
})

const outboundTags = computed((): string[] => {
  return [
    ...(Data().outbounds?.map((o: Outbound) => o.tag) ?? []),
    ...(Data().endpoints?.map((e: any) => e.tag) ?? []),
  ]
})

const onlines = computed(() => {
  return Data().onlines.outbound ?? []
})

const modal = ref({
  visible: false,
  id: 0,
  data: '',
})

const delOverlay = ref<Record<number, boolean>>({})

const showModal = (id: number) => {
  modal.value.id = id
  modal.value.data = id == 0 ? '' : JSON.stringify(outbounds.value.findLast((o: any) => o.id == id))
  modal.value.visible = true
}

const closeModal = () => {
  modal.value.visible = false
}

const bulkModal = ref({ visible: false })

const showBulkModal = () => {
  bulkModal.value.visible = true
}

const closeBulkModal = () => {
  bulkModal.value.visible = false
}

const stats = ref({
  visible: false,
  resource: 'outbound',
  tag: '',
})

const delOutbound = async (tag: string, id: number) => {
  const success = await Data().save('outbounds', 'del', tag)
  if (success) delOverlay.value[id] = false
}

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
