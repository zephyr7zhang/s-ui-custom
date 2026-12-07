<template>
  <v-dialog transition="dialog-bottom-transition" width="95%" max-width="960">
    <v-card class="rounded-lg" :loading="loading">
      <v-card-title>
        <v-row align="center">
          <v-col cols="auto">
            <v-icon icon="mdi-shield-alert-outline" class="me-2" color="error" />
            {{ $t('device.limitLogs') }}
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
        <v-alert v-if="!loading && logs.length === 0" type="info" variant="tonal" class="my-2">
          {{ $t('device.noLogs') }}
        </v-alert>

        <v-data-table
          v-else
          :headers="headers"
          :items="logs"
          item-value="id"
          density="compact"
          show-expand
          :items-per-page="10"
        >
          <template v-slot:item.created_at="{ value }">
            <span class="text-caption" dir="ltr">{{ formatTime(value) }}</span>
          </template>
          <template v-slot:item.inbound_tag="{ item }">
            <v-chip size="small" variant="tonal" color="primary">{{ item.inbound_tag }}</v-chip>
            <span class="text-caption text-medium-emphasis ms-1">{{ item.inbound_type }}</span>
          </template>
          <template v-slot:item.action="{ value }">
            <v-chip size="small" :color="actionColor(value)" variant="flat">
              {{ actionLabel(value) }}
            </v-chip>
          </template>
          <template v-slot:item.quota="{ item }">
            <v-chip size="small" variant="outlined" :color="item.action === 'restore' ? 'success' : 'error'">
              {{ item.device_count }} / {{ item.max_devices }} {{ $t('device.unit') }}
            </v-chip>
          </template>
          <template v-slot:expanded-row="{ columns, item }">
            <tr>
              <td :colspan="columns.length" class="pa-3">
                <div class="text-caption font-weight-bold mb-2">
                  {{ $t('device.violationEvidence') }} ({{ item.reason }})
                </div>
                <v-table v-if="parseDetails(item.details).length > 0" density="compact">
                  <thead>
                    <tr>
                      <th>#</th>
                      <th>{{ $t('device.user') }}</th>
                      <th>{{ $t('device.source') }}</th>
                      <th>{{ $t('device.clientApp') }}</th>
                      <th>{{ $t('device.lastActive') }}</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="(d, idx) in parseDetails(item.details)" :key="idx">
                      <td>{{ idx + 1 }}</td>
                      <td>{{ d.client_name || '-' }}</td>
                      <td>{{ d.source }}</td>
                      <td dir="ltr">{{ d.ua_family ? `${d.ua_family} / ` : '' }}{{ d.ip || d.raw_ip || '-' }}</td>
                      <td class="text-caption">{{ formatTime(d.last_active_at) }}</td>
                    </tr>
                  </tbody>
                </v-table>
                <div v-else class="text-caption text-medium-emphasis">-</div>
              </td>
            </tr>
          </template>
        </v-data-table>
      </v-card-text>
      <v-divider></v-divider>
      <v-card-actions>
        <v-btn
          v-if="logs.length > 0"
          color="error"
          variant="tonal"
          prepend-icon="mdi-delete-sweep"
          :loading="clearing"
          @click="confirmClear = true"
        >
          {{ $t('device.clearLogs') }}
        </v-btn>
        <v-spacer></v-spacer>
        <v-btn color="primary" variant="outlined" @click="$emit('close')">
          {{ $t('actions.close') }}
        </v-btn>
      </v-card-actions>
    </v-card>

    <v-dialog v-model="confirmClear" width="380">
      <v-card class="rounded-lg" :title="$t('device.clearLogs')">
        <v-card-text>{{ $t('device.confirmClearLogs') }}</v-card-text>
        <v-card-actions>
          <v-spacer></v-spacer>
          <v-btn variant="outlined" @click="confirmClear = false">{{ $t('no') }}</v-btn>
          <v-btn color="error" variant="tonal" :loading="clearing" @click="clearLogs">{{ $t('yes') }}</v-btn>
        </v-card-actions>
      </v-card>
    </v-dialog>
  </v-dialog>
</template>

<script lang="ts">
import HttpUtils from '@/plugins/httputil'
import { i18n, locale } from '@/locales'
import { push } from 'notivue'

export default {
  props: {
    visible: { type: Boolean, default: false },
  },
  emits: ['close'],
  data() {
    return {
      loading: false,
      clearing: false,
      confirmClear: false,
      logs: <any[]>[],
      headers: [
        { title: i18n.global.t('device.time'), key: 'created_at' },
        { title: i18n.global.t('device.inboundTag'), key: 'inbound_tag' },
        { title: i18n.global.t('actions.action'), key: 'action' },
        { title: i18n.global.t('device.limitQuota'), key: 'quota', sortable: false },
      ],
    }
  },
  methods: {
    async loadData() {
      this.loading = true
      const msg = await HttpUtils.get('api/deviceLimitLogs', { limit: 100 })
      if (msg.success) {
        this.logs = msg.obj ?? []
      }
      this.loading = false
    },
    async clearLogs() {
      this.clearing = true
      const msg = await HttpUtils.post('api/clearDeviceLimitLogs', {})
      this.clearing = false
      this.confirmClear = false
      if (msg.success) {
        this.logs = []
        push.success({
          title: i18n.global.t('success'),
          message: i18n.global.t('device.clearLogs'),
          duration: 3000,
        })
      }
    },
    parseDetails(raw: string): any[] {
      if (!raw) return []
      try {
        const parsed = JSON.parse(raw)
        return Array.isArray(parsed) ? parsed : []
      } catch {
        return []
      }
    },
    actionLabel(act: string): string {
      if (act === 'delete') return i18n.global.t('device.actionDeleted')
      if (act === 'restore') return i18n.global.t('device.actionRestored')
      return i18n.global.t('device.actionInvalidated')
    },
    actionColor(act: string): string {
      if (act === 'restore') return 'success'
      return 'error'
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
