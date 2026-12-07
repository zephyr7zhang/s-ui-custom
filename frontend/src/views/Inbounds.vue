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
  <v-row justify="center" align="center">
    <v-col cols="auto">
      <v-btn color="primary" @click="showModal(0)">{{ $t('actions.add') }}</v-btn>
    </v-col>
    <v-col cols="auto">
      <v-btn color="secondary" variant="tonal" prepend-icon="mdi-shield-alert-outline" @click="logsModal = true">
        {{ $t('device.limitLogs') }}
      </v-btn>
    </v-col>
  </v-row>
  <v-row>
    <v-col cols="12" sm="6" md="4" lg="3" v-for="(item, index) in <any[]>inbounds" :key="item.tag">
      <v-card
        rounded="xl"
        elevation="5"
        min-width="220"
        :title="item.tag"
        :style="item.invalidated ? 'border: 1px solid rgb(var(--v-theme-error));' : ''"
      >
        <v-card-subtitle style="margin-top: -20px;">
          <v-row align="center">
            <v-col cols="auto">{{ item.type }}</v-col>
            <v-spacer></v-spacer>
            <v-col cols="auto" v-if="item.invalidated">
              <v-chip size="x-small" color="error" variant="flat">
                {{ $t('device.invalidated') }}
              </v-chip>
            </v-col>
          </v-row>
        </v-card-subtitle>
        <v-card-text>
          <v-alert
            v-if="item.invalidated"
            type="error"
            variant="tonal"
            density="compact"
            class="mb-2 text-caption"
          >
            {{ $t('device.invalidatedBadge', { count: item.device_count ?? 0, max: item.max_devices ?? 0 }) }}
          </v-alert>
          <v-row>
            <v-col>{{ $t('in.addr') }}</v-col>
            <v-col>
              {{ item.listen }}
            </v-col>
          </v-row>
          <v-row>
            <v-col>{{ $t('in.port') }}</v-col>
            <v-col>
              {{ item.listen_port }}
            </v-col>
          </v-row>
          <v-row>
            <v-col>{{ $t('objects.tls') }}</v-col>
            <v-col>
              {{ item.tls_id > 0 ? $t('enable') : $t('disable') }}
            </v-col>
          </v-row>
          <v-row>
            <v-col>{{ $t('pages.clients') }}</v-col>
            <v-col>
              <template v-if="item.users">
                <v-tooltip activator="parent" dir="ltr" location="bottom" v-if="item.users.length > 0">
                  <span v-for="u in item.users">{{ u }}<br /></span>
                </v-tooltip>
                {{ item.users.length }}
              </template>
              <template v-else>-</template>
            </v-col>
          </v-row>
          <v-row>
            <v-col>{{ $t('device.count') }}</v-col>
            <v-col>
              <v-chip
                density="comfortable"
                size="small"
                :color="deviceChipColor(item)"
                :variant="item.invalidated ? 'flat' : 'tonal'"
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
            </v-col>
          </v-row>
          <v-row>
            <v-col>{{ $t('online') }}</v-col>
            <v-col>
              <template v-if="item.invalidated">
                <v-chip density="comfortable" size="small" color="error" variant="outlined">{{ $t('device.invalidated') }}</v-chip>
              </template>
              <template v-else-if="onlines.includes(item.tag)">
                <v-chip density="comfortable" size="small" color="success" variant="flat">{{ $t('online') }}</v-chip>
              </template>
              <template v-else>-</template>
            </v-col>
          </v-row>
        </v-card-text>
        <v-divider></v-divider>
        <v-card-actions style="padding: 0;">
          <v-btn icon="mdi-file-edit" @click="showModal(item.id)">
            <v-icon />
            <v-tooltip activator="parent" location="top" :text="$t('actions.edit')"></v-tooltip>
          </v-btn>
          <v-btn icon="mdi-devices" color="primary" @click="showDevices(item)">
            <v-icon />
            <v-tooltip activator="parent" location="top" :text="$t('device.manage')"></v-tooltip>
          </v-btn>
          <v-btn v-if="item.invalidated" icon="mdi-restore" color="success" @click="restoreOverlay[index] = true">
            <v-icon />
            <v-tooltip activator="parent" location="top" :text="$t('device.restoreNode')"></v-tooltip>
          </v-btn>
          <v-overlay
            v-model="restoreOverlay[index]"
            contained
            class="align-center justify-center"
          >
            <v-card :title="$t('device.restoreNode')" rounded="lg" max-width="260">
              <v-divider></v-divider>
              <v-card-text class="text-caption">{{ $t('device.confirmRestore') }}</v-card-text>
              <v-card-actions>
                <v-btn color="success" variant="outlined" @click="restoreInbound(item.id, index)">{{ $t('yes') }}</v-btn>
                <v-btn variant="outlined" @click="restoreOverlay[index] = false">{{ $t('no') }}</v-btn>
              </v-card-actions>
            </v-card>
          </v-overlay>
          <v-btn icon="mdi-file-remove" style="margin-inline-start:0;" color="warning" @click="delOverlay[index] = true">
            <v-icon />
            <v-tooltip activator="parent" location="top" :text="$t('actions.del')"></v-tooltip>
          </v-btn>
          <v-overlay
            v-model="delOverlay[index]"
            contained
            class="align-center justify-center"
          >
            <v-card :title="$t('actions.del')" rounded="lg">
              <v-divider></v-divider>
              <v-card-text>{{ $t('confirm') }}</v-card-text>
              <v-card-actions>
                <v-btn color="error" variant="outlined" @click="delInbound(item.id)">{{ $t('yes') }}</v-btn>
                <v-btn color="success" variant="outlined" @click="delOverlay[index] = false">{{ $t('no') }}</v-btn>
              </v-card-actions>
            </v-card>
          </v-overlay>
          <v-btn icon="mdi-chart-line" @click="showStats(item.tag)" v-if="Data().enableTraffic">
            <v-icon />
            <v-tooltip activator="parent" location="top" :text="$t('stats.graphTitle')"></v-tooltip>
          </v-btn>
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

const inbounds = computed((): Inbound[] => {
  return <Inbound[]> Data().inbounds
})

const tlsConfigs = computed((): any[] => {
  return <any[]> Data().tlsConfigs
})

const inTags = computed((): string[] => {
  return [...inbounds.value?.map(i => i.tag), ...Data().endpoints?.filter((e:any) => e.listen_port > 0).map((e:any) => e.tag)]
})

const onlines = computed(() => {
  return Data().onlines.inbound?? []
})

const modal = ref({
  visible: false,
  id: 0,
})

let delOverlay = ref(new Array<boolean>)
let restoreOverlay = ref(new Array<boolean>)

const showModal = (id: number) => {
  modal.value.id = id
  modal.value.visible = true
}
const closeModal = () => {
  modal.value.visible = false
}

const delInbound = async (id: number) => {
  const index = inbounds.value.findIndex(i => i.id == id)
  const tag = inbounds.value[index].tag

  const success = await Data().save("inbounds", "del", tag)
  if (success) delOverlay.value[index] = false
}

const restoreInbound = async (id: number, index: number) => {
  const msg = await HttpUtils.post('api/restoreInbound', { id })
  if (msg.success) {
    if (msg.obj) Data().setNewData(msg.obj)
    restoreOverlay.value[index] = false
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
  resource: "inbound",
  tag: "",
})

const showStats = (tag: string) => {
  stats.value.tag = tag
  stats.value.visible = true
}
const closeStats = () => {
  stats.value.visible = false
}
</script>
