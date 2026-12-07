<template>
  <v-dialog transition="dialog-bottom-transition" width="95%" max-width="960">
    <v-card class="rounded-lg" :loading="loading">
      <v-card-title>
        <v-row align="center">
          <v-col cols="auto">
            <v-icon icon="mdi-devices" class="me-2" color="primary" />
            {{ $t('device.recordsTitle') }}
            <v-chip size="small" color="primary" variant="tonal" class="ms-2">
              {{ titleTag || clientName }}
            </v-chip>
          </v-col>
          <v-spacer></v-spacer>
          <v-col cols="auto">
            <v-btn icon="mdi-refresh" variant="text" size="small" :loading="loading" @click="loadData" v-tooltip:top="$t('actions.update')" />
            <v-btn icon="mdi-close" variant="text" size="small" @click="$emit('close')" />
          </v-col>
        </v-row>
      </v-card-title>
      <v-divider></v-divider>
      <v-card-text style="max-height: 70vh; overflow-y: auto;">
        <v-alert
          v-if="mode === 'inbound' && inboundInfo?.invalidated"
          type="error"
          variant="tonal"
          class="mb-4"
          prominent
        >
          <div class="d-flex flex-wrap align-center justify-space-between ga-2">
            <div>
              <div class="font-weight-bold">{{ $t('device.invalidatedBanner') }}</div>
              <div class="text-caption mt-1">
                {{ $t('device.reason') }}: {{ inboundInfo.invalidated_reason || '-' }}
                <span v-if="inboundInfo.invalidated_at > 0" class="ms-3">
                  {{ $t('device.time') }}: {{ formatTime(inboundInfo.invalidated_at) }}
                </span>
              </div>
            </div>
            <v-btn
              color="success"
              variant="elevated"
              prepend-icon="mdi-restore"
              :loading="actionLoading"
              @click="confirmRestore = true"
            >
              {{ $t('device.restoreNode') }}
            </v-btn>
          </div>
        </v-alert>

        <v-row class="mb-3" align="center">
          <v-col cols="auto">
            <v-chip color="primary" variant="outlined" size="small">
              {{ $t('device.count') }}:
              <strong class="ms-1">
                <template v-if="mode === 'inbound'">
                  {{ devices.length }}
                  <template v-if="(inboundInfo?.max_devices ?? 0) > 0">
                    / {{ inboundInfo?.max_devices }} {{ $t('device.unit') }}
                  </template>
                  <template v-else>
                    {{ $t('device.unit') }} ({{ $t('device.unlimited') }})
                  </template>
                </template>
                <template v-else>
                  {{ clientInfo?.device_count ?? devices.length }} {{ $t('device.unit') }}
                </template>
              </strong>
            </v-chip>
          </v-col>
          <v-col cols="auto" v-if="mode === 'inbound' && inboundInfo">
            <v-chip size="small" :color="inboundInfo.invalidated ? 'error' : 'success'" variant="tonal">
              {{ inboundInfo.invalidated ? $t('device.invalidated') : $t('enable') }}
            </v-chip>
          </v-col>
        </v-row>

        <v-alert v-if="!loading && devices.length === 0" type="info" variant="tonal" class="my-2">
          {{ $t('device.noDevices') }}
        </v-alert>

        <v-table v-else density="compact" hover>
          <thead>
            <tr>
              <th>#</th>
              <th v-if="mode === 'inbound'">{{ $t('device.user') }}</th>
              <th v-else>{{ $t('device.inboundTag') }}</th>
              <th>{{ $t('device.source') }}</th>
              <th>{{ $t('device.clientApp') }}</th>
              <th>{{ $t('device.firstSeen') }}</th>
              <th>{{ $t('device.lastActive') }}</th>
              <th>{{ $t('device.status') }}</th>
              <th class="text-end">{{ $t('actions.action') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="(dev, idx) in devices" :key="dev.id">
              <td>{{ idx + 1 }}</td>
              <td v-if="mode === 'inbound'">
                <v-chip size="x-small" variant="tonal">{{ dev.client_name || '-' }}</v-chip>
              </td>
              <td v-else>
                <v-chip size="x-small" variant="tonal" color="primary">{{ dev.inbound_tag || '-' }}</v-chip>
              </td>
              <td>
                <v-chip size="x-small" :color="sourceColor(dev.source)" variant="flat">
                  {{ sourceLabel(dev.source) }}
                </v-chip>
              </td>
              <td dir="ltr">
                <div class="d-flex flex-column py-1">
                  <span v-if="dev.ua_family" class="text-caption font-weight-medium">
                    {{ dev.ua_family }}
                    <span v-if="dev.sid" class="text-medium-emphasis">({{ dev.sid }})</span>
                  </span>
                  <span class="text-caption text-medium-emphasis">
                    {{ dev.ip || dev.raw_ip || '-' }}
                  </span>
                </div>
              </td>
              <td class="text-caption">{{ formatTime(dev.first_seen_at) }}</td>
              <td class="text-caption">{{ formatTime(dev.last_active_at) }}</td>
              <td>
                <v-chip size="x-small" :color="dev.online ? 'success' : 'default'" :variant="dev.online ? 'flat' : 'tonal'">
                  {{ dev.online ? $t('device.online') : $t('device.offline') }}
                </v-chip>
              </td>
              <td class="text-end">
                <v-btn
                  icon="mdi-delete"
                  size="x-small"
                  variant="text"
                  color="error"
                  :loading="deletingId === dev.id"
                  @click="deleteSingle(dev.id)"
                  v-tooltip:top="$t('actions.del')"
                />
              </td>
            </tr>
          </tbody>
        </v-table>
      </v-card-text>
      <v-divider></v-divider>
      <v-card-actions>
        <v-btn
          v-if="devices.length > 0"
          color="warning"
          variant="tonal"
          prepend-icon="mdi-broom"
          :loading="actionLoading"
          @click="confirmReset = true"
        >
          {{ $t('device.resetAll') }}
        </v-btn>
        <v-btn
          v-if="mode === 'inbound' && inboundInfo?.invalidated"
          color="success"
          variant="tonal"
          prepend-icon="mdi-restore"
          :loading="actionLoading"
          @click="confirmRestore = true"
        >
          {{ $t('device.restoreNode') }}
        </v-btn>
        <v-spacer></v-spacer>
        <v-btn color="primary" variant="outlined" @click="$emit('close')">
          {{ $t('actions.close') }}
        </v-btn>
      </v-card-actions>
    </v-card>

    <v-dialog v-model="confirmReset" width="380">
      <v-card class="rounded-lg" :title="$t('device.resetAll')">
        <v-card-text>{{ $t('device.confirmReset') }}</v-card-text>
        <v-card-actions>
          <v-spacer></v-spacer>
          <v-btn variant="outlined" @click="confirmReset = false">{{ $t('no') }}</v-btn>
          <v-btn color="warning" variant="tonal" :loading="actionLoading" @click="resetAll">{{ $t('yes') }}</v-btn>
        </v-card-actions>
      </v-card>
    </v-dialog>

    <v-dialog v-model="confirmRestore" width="400">
      <v-card class="rounded-lg" :title="$t('device.restoreNode')">
        <v-card-text>{{ $t('device.confirmRestore') }}</v-card-text>
        <v-card-actions>
          <v-spacer></v-spacer>
          <v-btn variant="outlined" @click="confirmRestore = false">{{ $t('no') }}</v-btn>
          <v-btn color="success" variant="tonal" :loading="actionLoading" @click="restoreNode">{{ $t('yes') }}</v-btn>
        </v-card-actions>
      </v-card>
    </v-dialog>
  </v-dialog>
</template>

<script lang="ts">
import HttpUtils from '@/plugins/httputil'
import Data from '@/store/modules/data'
import { i18n, locale } from '@/locales'
import { push } from 'notivue'

export default {
  props: {
    visible: { type: Boolean, default: false },
    mode: { type: String, default: 'inbound' },
    inboundId: { type: Number, default: 0 },
    clientName: { type: String, default: '' },
    titleTag: { type: String, default: '' },
  },
  emits: ['close', 'updated'],
  data() {
    return {
      loading: false,
      actionLoading: false,
      deletingId: 0,
      devices: <any[]>[],
      inboundInfo: <any>null,
      clientInfo: <any>null,
      confirmReset: false,
      confirmRestore: false,
    }
  },
  methods: {
    async loadData() {
      this.loading = true
      const params = this.mode === 'inbound'
        ? { inbound_id: this.inboundId }
        : { client_name: this.clientName }
      const msg = await HttpUtils.get('api/devices', params)
      if (msg.success && msg.obj) {
        this.devices = msg.obj.devices ?? []
        this.inboundInfo = msg.obj.inbound ?? null
        this.clientInfo = msg.obj.client ?? null
      }
      this.loading = false
    },
    async deleteSingle(id: number) {
      this.deletingId = id
      const msg = await HttpUtils.post('api/deleteDevice', { id })
      this.deletingId = 0
      if (msg.success) {
        if (msg.obj) Data().setNewData(msg.obj)
        push.success({
          title: i18n.global.t('success'),
          message: i18n.global.t('actions.deleteDevice'),
          duration: 3000,
        })
        await this.loadData()
        this.$emit('updated')
      }
    },
    async resetAll() {
      this.actionLoading = true
      const params = this.mode === 'inbound'
        ? { inbound_id: this.inboundId }
        : { client_name: this.clientName }
      const msg = await HttpUtils.post('api/resetDevices', params)
      this.actionLoading = false
      this.confirmReset = false
      if (msg.success) {
        if (msg.obj) Data().setNewData(msg.obj)
        push.success({
          title: i18n.global.t('success'),
          message: i18n.global.t('actions.resetDevices'),
          duration: 3000,
        })
        await this.loadData()
        this.$emit('updated')
      }
    },
    async restoreNode() {
      this.actionLoading = true
      const msg = await HttpUtils.post('api/restoreInbound', { id: this.inboundId })
      this.actionLoading = false
      this.confirmRestore = false
      if (msg.success) {
        if (msg.obj) Data().setNewData(msg.obj)
        push.success({
          title: i18n.global.t('success'),
          message: i18n.global.t('actions.restoreInbound'),
          duration: 4000,
        })
        await this.loadData()
        this.$emit('updated')
      }
    },
    sourceLabel(src: string): string {
      if (src === 'sub') return i18n.global.t('device.sourceSub')
      if (src === 'concurrent') return i18n.global.t('device.sourceConcurrent')
      return i18n.global.t('device.sourceConn')
    },
    sourceColor(src: string): string {
      if (src === 'sub') return 'primary'
      if (src === 'concurrent') return 'warning'
      return 'info'
    },
    formatTime(ts: number): string {
      if (!ts || ts <= 0) return '-'
      return new Date(ts * 1000).toLocaleString(locale)
    },
  },
  watch: {
    visible(v: boolean) {
      if (v) {
        this.loadData()
      }
    },
  },
}
</script>
