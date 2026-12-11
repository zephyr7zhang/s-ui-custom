<template>
  <v-dialog transition="dialog-bottom-transition" width="440">
    <v-card class="rounded-lg" id="qrcode-modal" :loading="loading">
      <v-card-title class="d-flex align-center justify-space-between py-3 px-4">
        <div class="d-flex align-center ga-2">
          <v-icon icon="mdi-qrcode-scan" color="primary" size="20" />
          <span>QrCode</span>
          <v-chip v-if="client?.name" size="x-small" color="primary" variant="tonal">{{ client.name }}</v-chip>
        </div>
        <v-btn icon="mdi-close" variant="text" size="small" @click="$emit('close')" />
      </v-card-title>
      <v-divider></v-divider>

      <v-skeleton-loader
        class="mx-auto my-4 border"
        width="82%"
        type="text, image, divider, text, image"
        v-if="loading"
      ></v-skeleton-loader>

      <v-card-text style="max-height: 76vh; overflow-y: auto; padding: 0" :hidden="loading">
        <div class="d-flex align-center justify-space-between px-4 pt-3 pb-2">
          <v-chip size="small" color="primary" variant="tonal" dir="ltr" class="zx-mono">
            {{ $t('device.scanSlot') }}: {{ sid }}
          </v-chip>
          <v-btn
            size="small"
            color="primary"
            variant="tonal"
            prepend-icon="mdi-refresh"
            @click="refreshSid"
          >
            {{ $t('device.refreshQr') }}
          </v-btn>
        </div>

        <v-tabs
          v-model="tab"
          density="compact"
          fixed-tabs
          align-tabs="center"
        >
          <v-tab value="sub">{{ $t('setting.sub') }}</v-tab>
          <v-tab value="link">{{ $t('client.links') }}</v-tab>
        </v-tabs>

        <v-window v-model="tab" class="py-4 px-3">
          <v-window-item value="sub">
            <div class="zx-qr-stack">
              <div class="zx-qr-item">
                <v-chip size="small" color="primary" variant="tonal" class="mb-2">{{ $t('setting.sub') }}</v-chip>
                <div class="zx-qr-frame" @click="copyToClipboard(clientSub)">
                  <QrcodeVue :value="clientSub" :size="size" :margin="2" />
                </div>
                <span class="zx-qr-hint"><v-icon icon="mdi-content-copy" size="12" class="me-1" />{{ $t('copyToClipboard') }}</span>
              </div>

              <div class="zx-qr-item">
                <v-chip size="small" color="primary" variant="tonal" class="mb-2">{{ $t('setting.jsonSub') }}</v-chip>
                <div class="zx-qr-frame" @click="copyToClipboard(clientSubJson)">
                  <QrcodeVue :value="clientSubJson" :size="size" :margin="2" />
                </div>
                <span class="zx-qr-hint"><v-icon icon="mdi-content-copy" size="12" class="me-1" />{{ $t('copyToClipboard') }}</span>
              </div>

              <div class="zx-qr-item">
                <v-chip size="small" color="primary" variant="tonal" class="mb-2">{{ $t('setting.clashSub') }}</v-chip>
                <div class="zx-qr-frame" @click="copyToClipboard(clientSubClash)">
                  <QrcodeVue :value="clientSubClash" :size="size" :margin="2" />
                </div>
                <span class="zx-qr-hint"><v-icon icon="mdi-content-copy" size="12" class="me-1" />{{ $t('copyToClipboard') }}</span>
              </div>

              <div class="zx-qr-item">
                <v-chip size="small" variant="tonal" class="mb-2">SING-BOX (scan only)</v-chip>
                <div class="zx-qr-frame zx-qr-frame--readonly">
                  <QrcodeVue :value="singbox" :size="size" :margin="2" />
                </div>
              </div>
            </div>
          </v-window-item>

          <v-window-item value="link">
            <div class="px-2 pb-3">
              <v-switch
                v-model="useTrackableLink"
                color="primary"
                density="compact"
                :label="$t('device.trackableNodeQr')"
                :hint="$t('device.trackableNodeHint')"
                persistent-hint
              />
            </div>
            <div class="zx-qr-stack">
              <div v-for="(l, idx) in clientLinks" :key="idx" class="zx-qr-item">
                <v-chip size="small" color="primary" variant="tonal" class="mb-2">
                  {{ l.remark ?? $t('client.' + l.type) }}
                  <span v-if="l.type === 'local'" class="ms-1 text-caption opacity-80">
                    ({{ useTrackableLink ? $t('device.trackableMode') : $t('device.rawUriMode') }})
                  </span>
                </v-chip>
                <div class="zx-qr-frame" @click="copyToClipboard(linkValue(l))">
                  <QrcodeVue :value="linkValue(l)" :size="size" :margin="2" />
                </div>
                <span class="zx-qr-hint"><v-icon icon="mdi-content-copy" size="12" class="me-1" />{{ $t('copyToClipboard') }}</span>
              </div>
            </div>
          </v-window-item>
        </v-window>
      </v-card-text>
    </v-card>
  </v-dialog>
</template>

<script lang="ts">
import QrcodeVue from 'qrcode.vue'
import Data from '@/store/modules/data'
import RandomUtil from '@/plugins/randomUtil'
import Clipboard from 'clipboard'
import { i18n } from '@/locales'
import { push } from 'notivue'

export default {
  props: ['id', 'visible'],
  emits: ['close'],
  data() {
    return {
      tab: 'sub',
      client: <any>{},
      loading: false,
      sid: RandomUtil.randomLowerAndNum(8),
      useTrackableLink: true,
    }
  },
  methods: {
    async load() {
      this.loading = true
      const newData = await Data().loadClients(this.$props.id)
      this.client = newData
      this.loading = false
    },
    refreshSid() {
      this.sid = RandomUtil.randomLowerAndNum(8)
    },
    linkValue(l: any): string {
      if (this.useTrackableLink && l?.type === 'local' && l?.remark) {
        return this.clientSubBase + '?inbound=' + encodeURIComponent(l.remark) + '&sid=' + encodeURIComponent(this.sid)
      }
      return l?.uri ?? ''
    },
    copyToClipboard(txt: string) {
      const hiddenButton = document.createElement('button')
      hiddenButton.className = 'clipboard-btn'
      document.body.appendChild(hiddenButton)

      const clipboard = new Clipboard('.clipboard-btn', {
        text: () => txt,
        container: document.getElementById('qrcode-modal') ?? undefined,
      })

      clipboard.on('success', () => {
        clipboard.destroy()
        push.success({
          message: i18n.global.t('success') + ': ' + i18n.global.t('copyToClipboard'),
          duration: 4000,
        })
      })

      clipboard.on('error', () => {
        clipboard.destroy()
        push.error({
          message: i18n.global.t('failed') + ': ' + i18n.global.t('copyToClipboard'),
          duration: 4000,
        })
      })

      hiddenButton.click()
      document.body.removeChild(hiddenButton)
    },
  },
  computed: {
    clientSubBase() {
      return Data().subURI + (this.client.name ?? '')
    },
    clientSub() {
      return this.clientSubBase + '?sid=' + encodeURIComponent(this.sid)
    },
    clientSubJson() {
      return this.clientSubBase + '?format=json&sid=' + encodeURIComponent(this.sid)
    },
    clientSubClash() {
      return this.clientSubBase + '?format=clash&sid=' + encodeURIComponent(this.sid)
    },
    singbox() {
      const url = this.clientSubJson
      return 'sing-box://import-remote-profile?url=' + encodeURIComponent(url) + '#' + (this.client.name ?? '')
    },
    clientLinks() {
      return this.client.links ?? []
    },
    size() {
      if (window.innerWidth > 380) return 256
      if (window.innerWidth > 330) return 236
      return 210
    },
  },
  watch: {
    visible(v) {
      if (v) {
        this.tab = 'sub'
        this.refreshSid()
        this.load()
      }
    },
  },
  components: { QrcodeVue },
}
</script>

<style scoped>
.zx-qr-stack {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 22px;
}
.zx-qr-item {
  display: flex;
  flex-direction: column;
  align-items: center;
}
.zx-qr-frame {
  display: inline-flex;
  padding: 12px;
  background: #ffffff;
  border-radius: 16px;
  border: 2px solid rgba(229, 184, 75, 0.45);
  box-shadow: 0 12px 28px -10px rgba(0, 0, 0, 0.45);
  cursor: copy;
  transition: transform 0.18s ease, border-color 0.18s ease;
}
.zx-qr-frame:hover {
  transform: translateY(-2px);
  border-color: #e5b84b;
}
.zx-qr-frame--readonly {
  cursor: default;
}
.zx-qr-hint {
  margin-top: 6px;
  font-size: 11.5px;
  opacity: 0.62;
}
</style>
