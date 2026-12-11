<template>
  <ClientModal
    v-model="modal.visible"
    :visible="modal.visible"
    :id="modal.id"
    :groups="groups"
    :inboundTags="inboundTags"
    @close="closeModal"
  />
  <ClientBulk
    v-model="addBulkModal"
    :visible="addBulkModal"
    :groups="groups"
    :inboundTags="inboundTags"
    @close="closeBulk"
  />
  <QrCode
    v-model="qrcode.visible"
    :visible="qrcode.visible"
    :id="qrcode.id"
    @close="closeQrCode"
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
    mode="client"
    :clientName="deviceModal.clientName"
    :titleTag="deviceModal.clientName"
    @close="closeDeviceModal"
  />

  <!-- 直达式用户检索、筛选与操作工具栏 -->
  <div class="zx-toolbar">
    <div class="d-flex flex-wrap align-center ga-2 flex-grow-1">
      <v-text-field
        v-model="filterSettings.text"
        density="compact"
        hide-details
        clearable
        prepend-inner-icon="mdi-magnify"
        :placeholder="`${$t('client.name')} / ${$t('client.desc')}`"
        style="max-width: 240px; min-width: 180px;"
      />
      <v-select
        v-model="filterSettings.state"
        density="compact"
        hide-details
        :items="filterItems"
        :label="$t('type')"
        style="max-width: 150px; min-width: 120px;"
      />
      <v-select
        v-if="groups.length > 0"
        v-model="filterSettings.group"
        density="compact"
        hide-details
        :label="$t('client.group')"
        :items="[{ title: $t('all'), value: '-' }, ...groups.map(g => ({ title: g.length > 0 ? g : $t('none'), value: g }))]"
        style="max-width: 160px; min-width: 125px;"
      />
      <v-btn
        v-if="hasActiveFilter"
        variant="text"
        size="small"
        color="primary"
        prepend-icon="mdi-filter-off-outline"
        @click="clearFilter"
      >
        {{ $t('reset') }}
      </v-btn>
    </div>

    <div class="d-flex flex-wrap align-center ga-2">
      <v-btn variant="tonal" prepend-icon="mdi-account-multiple-plus-outline" @click="addBulk">
        {{ $t('actions.addbulk') }}
      </v-btn>
      <v-btn color="primary" prepend-icon="mdi-account-plus-outline" @click="showModal(0)">
        {{ $t('actions.add') }}
      </v-btn>
    </div>
  </div>

  <v-row>
    <v-col cols="12">
      <v-data-table
        :headers="headers"
        :items="displayedClients"
        :hide-default-footer="displayedClients.length <= 10"
        :items-per-page="itemPerPage"
        @update:items-per-page="setItemPerPage($event)"
        hide-no-data
        fixed-header
        item-value="name"
        :mobile="smAndDown"
        mobile-breakpoint="sm"
        width="100%"
        class="elevation-3"
      >
        <template v-slot:item.name="{ item }">
          <div class="d-flex align-center ga-2 py-1">
            <span class="zx-dot" :class="isOnline(item.name).value ? 'zx-dot--online' : 'zx-dot--idle'"></span>
            <span class="font-weight-bold" :class="{ 'opacity-50 text-decoration-line-through': item.enable === false }">
              {{ item.name }}
            </span>
          </div>
        </template>

        <template v-slot:item.group="{ item }">
          <v-chip v-if="item.group" size="x-small" variant="tonal" color="primary">{{ item.group }}</v-chip>
          <span v-else class="opacity-40">-</span>
        </template>

        <template v-slot:item.inbounds="{ item }">
          <v-chip size="x-small" variant="tonal" class="zx-num">
            <v-tooltip activator="parent" dir="ltr" location="top" v-if="item.inbounds && item.inbounds.length > 0">
              <span v-for="i in item.inbounds" :key="i">{{ inbounds.find(inb => inb.id == i)?.tag }}<br /></span>
            </v-tooltip>
            {{ item.inbounds?.length ?? 0 }}
          </v-chip>
        </template>

        <template v-slot:item.volume="{ item }">
          <div
            class="py-1"
            style="min-width: 155px; max-width: 210px;"
            v-tooltip:top="'↓ ' + HumanReadable.sizeFormat(item.down) + '  |  ↑ ' + HumanReadable.sizeFormat(item.up)"
          >
            <div class="d-flex align-center justify-space-between text-caption zx-num">
              <span class="font-weight-bold">{{ (item.up + item.down) > 0 ? HumanReadable.sizeFormat(item.up + item.down) : '0 B' }}</span>
              <span class="opacity-70">/ {{ item.volume == 0 ? $t('unlimited') : HumanReadable.sizeFormat(item.volume) }}</span>
            </div>
            <v-progress-linear
              :model-value="item.volume > 0 ? percent(item) : 100"
              :color="item.volume == 0 ? 'success' : percentColor(item)"
              height="5"
              rounded
              class="mt-1"
            />
          </div>
        </template>

        <template v-slot:item.device_count="{ item }">
          <v-chip
            size="small"
            :color="(item.online_device_count ?? 0) > 0 ? 'success' : (item.device_count ?? 0) > 0 ? 'primary' : 'default'"
            variant="tonal"
            prepend-icon="mdi-devices"
            class="zx-num"
            style="cursor: pointer;"
            @click="showClientDevices(item.name)"
          >
            {{ item.device_count ?? 0 }} {{ $t('device.unit') }}
          </v-chip>
        </template>

        <template v-slot:item.expiry="{ item }">
          <div class="text-start">
            <v-tooltip v-if="item.expiry > 0" activator="parent" location="top" :text="new Date(item.expiry * 1000).toLocaleString(locale)" />
            <v-chip
              size="small"
              :color="item.expiry == 0 ? 'success' : item.expiry <= Date.now() / 1000 ? 'error' : 'primary'"
              variant="tonal"
              class="zx-num"
            >
              {{ HumanReadable.remainedDays(item.expiry) }}
            </v-chip>
          </div>
        </template>

        <template v-slot:item.online="{ item }">
          <div class="text-start">
            <v-chip v-if="isOnline(item.name).value" density="comfortable" size="small" color="success" variant="flat">
              {{ $t('online') }}
            </v-chip>
            <span v-else class="opacity-40">-</span>
          </div>
        </template>

        <template v-slot:item.actions="{ item }">
          <div class="d-flex align-center ga-1">
            <v-btn
              icon="mdi-pencil-outline"
              size="x-small"
              variant="text"
              @click="showModal(item.id)"
              v-tooltip:top="$t('actions.edit')"
            />
            <v-btn
              icon="mdi-qrcode"
              size="x-small"
              variant="text"
              color="primary"
              @click="showQrCode(item.id)"
              v-tooltip:top="'QR / ' + $t('setting.sub')"
            />
            <v-btn
              v-if="Data().enableTraffic"
              icon="mdi-chart-line"
              size="x-small"
              variant="text"
              @click="showStats(item.name)"
              v-tooltip:top="$t('stats.graphTitle')"
            />
            <v-menu
              v-model="delOverlay[item.id]"
              :close-on-content-click="false"
              location="top center"
            >
              <template v-slot:activator="{ props }">
                <v-btn
                  icon="mdi-trash-can-outline"
                  size="x-small"
                  variant="text"
                  color="error"
                  v-bind="props"
                />
              </template>
              <v-card :title="$t('actions.del')" rounded="lg" min-width="210">
                <v-divider></v-divider>
                <v-card-text>{{ $t('confirm') }}</v-card-text>
                <v-card-actions>
                  <v-spacer />
                  <v-btn size="small" variant="outlined" @click="delOverlay[item.id] = false">{{ $t('no') }}</v-btn>
                  <v-btn size="small" color="error" variant="flat" @click="delClient(item.id)">{{ $t('yes') }}</v-btn>
                </v-card-actions>
              </v-card>
            </v-menu>
          </div>
        </template>
      </v-data-table>
    </v-col>
  </v-row>
</template>

<style>
.v-data-table__tr--mobile td {
  height: fit-content;
  min-height: 38px !important;
}
.v-data-table__tr--mobile td div {
  width: max-content;
}
</style>

<script lang="ts" setup>
import Data from '@/store/modules/data'
import ClientModal from '@/layouts/modals/Client.vue'
import ClientBulk from '@/layouts/modals/ClientBulk.vue'
import QrCode from '@/layouts/modals/QrCode.vue'
import Stats from '@/layouts/modals/Stats.vue'
import DeviceRecords from '@/layouts/modals/DeviceRecords.vue'
import { Client } from '@/types/clients'
import { computed, ref } from 'vue'
import { HumanReadable } from '@/plugins/utils'
import { i18n, locale } from '@/locales'
import { useDisplay } from 'vuetify'

const { smAndDown } = useDisplay()

const clients = computed((): any[] => {
  return Data().clients ?? []
})

const isOnline = (cname: string) =>
  computed(() => {
    return Data().onlines?.user ? Data().onlines.user.includes(cname) : false
  })

const inbounds = computed((): any[] => {
  return Data().inbounds ?? []
})

const inboundTags = computed((): any[] => {
  if (!inbounds.value) return []
  return inbounds.value
    ?.filter(i => i.tag != '' && i.users)
    .map(i => {
      return { title: i.tag, value: i.id }
    })
})

const filterSettings = ref({
  state: '',
  group: '-',
  text: '',
})

const hasActiveFilter = computed(() => {
  return (
    filterSettings.value.state !== '' ||
    filterSettings.value.group !== '-' ||
    Boolean(filterSettings.value.text && filterSettings.value.text.trim().length > 0)
  )
})

const displayedClients = computed(() => {
  let list = clients.value.slice()
  if (filterSettings.value.group !== '-') {
    list = list.filter(c => c.group == filterSettings.value.group)
  }
  const txt = (filterSettings.value.text || '').trim().toLowerCase()
  if (txt.length > 0) {
    list = list.filter(
      c =>
        String(c.name || '').toLowerCase().includes(txt) ||
        String(c.desc || '').toLowerCase().includes(txt)
    )
  }
  switch (filterSettings.value.state) {
    case 'disable':
      list = list.filter(c => c.enable == false)
      break
    case 'expired':
      list = list.filter(c => c.expiry > 0 && c.expiry < Date.now() / 1000)
      break
    case 'online':
      list = list.filter(c => Data().onlines?.user?.includes(c.name))
      break
  }
  return list
})

const groups = computed((): string[] => {
  if (!clients.value) return []
  return Array.from(new Set(clients.value?.map(c => c.group).filter((g: any) => g !== undefined)))
})

const filterItems = computed(() => [
  { title: i18n.global.t('all'), value: '' },
  { title: i18n.global.t('online'), value: 'online' },
  { title: i18n.global.t('disable'), value: 'disable' },
  { title: i18n.global.t('date.expired'), value: 'expired' },
])

const headers = computed(() => [
  { title: i18n.global.t('client.name'), key: 'name' },
  { title: i18n.global.t('client.desc'), key: 'desc' },
  { title: i18n.global.t('client.group'), key: 'group' },
  { title: i18n.global.t('pages.inbounds'), key: 'inbounds', width: 90 },
  { title: i18n.global.t('stats.volume'), key: 'volume' },
  { title: i18n.global.t('device.count'), key: 'device_count', width: 120 },
  { title: i18n.global.t('date.expiry'), key: 'expiry' },
  { title: i18n.global.t('online'), key: 'online' },
  { title: i18n.global.t('actions.action'), key: 'actions', sortable: false },
])

const itemPerPage = ref(localStorage.getItem('items-per-page') || '10')

const setItemPerPage = (items: number) => {
  itemPerPage.value = items.toString()
  localStorage.setItem('items-per-page', items.toString())
}

const modal = ref({
  visible: false,
  id: 0,
})

const delOverlay = ref<Record<number, boolean>>({})

const showModal = async (id: number) => {
  modal.value.id = id
  modal.value.visible = true
}
const closeModal = () => {
  modal.value.visible = false
}

const delClient = async (id: number) => {
  const success = await Data().save('clients', 'del', id)
  if (success) delOverlay.value[id] = false
}

const qrcode = ref({
  visible: false,
  id: 0,
})

const showQrCode = (id: number) => {
  qrcode.value.id = id
  qrcode.value.visible = true
}
const closeQrCode = () => {
  qrcode.value.visible = false
}

const stats = ref({
  visible: false,
  resource: 'user',
  tag: '',
})

const showStats = (tag: string) => {
  stats.value.tag = tag
  stats.value.visible = true
}
const closeStats = () => {
  stats.value.visible = false
}

const deviceModal = ref({
  visible: false,
  clientName: '',
})
const showClientDevices = (name: string) => {
  deviceModal.value.clientName = name
  deviceModal.value.visible = true
}
const closeDeviceModal = () => {
  deviceModal.value.visible = false
}

const clearFilter = () => {
  filterSettings.value = {
    state: '',
    group: '-',
    text: '',
  }
}

const addBulkModal = ref(false)

const addBulk = () => {
  addBulkModal.value = true
}

const closeBulk = () => {
  addBulkModal.value = false
}

const percent = (c: Client) => {
  return c.volume > 0 ? Math.min(100, Math.round(((c.up + c.down) * 100) / c.volume)) : 0
}
const percentColor = (c: Client) => {
  return c.up + c.down >= c.volume ? 'error' : percent(c) > 90 ? 'warning' : 'primary'
}
</script>
