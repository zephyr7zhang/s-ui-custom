<template>
  <v-dialog transition="dialog-bottom-transition" width="420">
    <v-card class="rounded-lg" id="qrcode-modal" :loading="loading">
      <v-card-title>
        <v-row align="center">
          <v-col>QrCode</v-col>
          <v-spacer></v-spacer>
          <v-col cols="auto"><v-icon icon="mdi-close-box" @click="$emit('close')" /></v-col>
        </v-row>
      </v-card-title>
      <v-divider></v-divider>
      <v-skeleton-loader
          class="mx-auto border"
          width="80%"
          type="text, image, divider, text, image"
          v-if="loading"
        ></v-skeleton-loader>
      <v-card-text style="overflow-y: auto; padding: 0" :hidden="loading">
        <div class="d-flex align-center justify-space-between px-4 pt-3 pb-1">
          <v-chip size="x-small" color="primary" variant="tonal" dir="ltr">
            {{ $t('device.scanSlot') }}: {{ sid }}
          </v-chip>
          <v-btn
            size="x-small"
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
        <v-window v-model="tab" style="margin-top: 10px;">
          <v-window-item value="sub">
            <v-row>
              <v-col style="text-align: center;">
                <v-chip>{{ $t('setting.sub') }}</v-chip><br />
                <QrcodeVue :value="clientSub" :size="size" @click="copyToClipboard(clientSub)" :margin="1" style="border-radius: 1rem; cursor: copy;" />
              </v-col>
            </v-row>
            <v-row>
              <v-col style="text-align: center;">
                <v-chip>{{ $t('setting.jsonSub') }}</v-chip><br />
                <QrcodeVue :value="clientSubJson" :size="size" @click="copyToClipboard(clientSubJson)" :margin="1" style="border-radius: 1rem; cursor: copy;" />
              </v-col>
            </v-row>
            <v-row>
              <v-col style="text-align: center;">
                <v-chip>{{ $t('setting.clashSub') }}</v-chip><br />
                <QrcodeVue :value="clientSubClash" :size="size" @click="copyToClipboard(clientSubClash)" :margin="1" style="border-radius: 1rem; cursor: copy;" />
              </v-col>
            </v-row>
            <v-row>
              <v-col style="text-align: center;">
                <v-chip>SING-BOX (scan only)</v-chip><br />
                <QrcodeVue :value="singbox" :size="size" :margin="1" style="border-radius: .8rem; cursor: not-allowed;" />
              </v-col>
            </v-row>
          </v-window-item>
          <v-window-item value="link">
            <div class="px-4 pb-2">
              <v-switch
                v-model="useTrackableLink"
                color="primary"
                density="compact"
                :label="$t('device.trackableNodeQr')"
                :hint="$t('device.trackableNodeHint')"
                persistent-hint
              />
            </div>
            <v-row v-for="(l, idx) in clientLinks" :key="idx">
              <v-col style="text-align: center;">
                <v-chip class="mb-1">
                  {{ l.remark?? $t('client.' + l.type) }}
                  <span v-if="l.type === 'local'" class="ms-1 text-caption opacity-80">
                    ({{ useTrackableLink ? $t('device.trackableMode') : $t('device.rawUriMode') }})
                  </span>
                </v-chip><br />
                <QrcodeVue :value="linkValue(l)" :size="size" @click="copyToClipboard(linkValue(l))" :margin="1" style="border-radius: .5rem; cursor: copy;" />
              </v-col>
            </v-row>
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
  data() {
    return {
      tab: "sub",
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
    copyToClipboard(txt:string) {
      const hiddenButton = document.createElement('button')
      hiddenButton.className = 'clipboard-btn'
      document.body.appendChild(hiddenButton)

      const clipboard = new Clipboard('.clipboard-btn', {
        text: () => txt,
        container: document.getElementById('qrcode-modal')?? undefined
      });

      clipboard.on('success', () => {
        clipboard.destroy()
        push.success({
          message: i18n.global.t('success') + ": " + i18n.global.t('copyToClipboard'),
          duration: 5000,
        })
      })

      clipboard.on('error', () => {
        clipboard.destroy()
        push.error({
          message: i18n.global.t('failed') + ": " + i18n.global.t('copyToClipboard'),
          duration: 5000,
        })
      })

      // Perform click on hidden button to trigger copy
      hiddenButton.click()
      document.body.removeChild(hiddenButton)
    }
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
      return "sing-box://import-remote-profile?url=" + encodeURIComponent(url) + "#" + (this.client.name ?? '')
    },
    clientLinks() {
      return this.client.links?? []
    },
    size() {
      if (window.innerWidth > 380) return 300
      if (window.innerWidth > 330) return 280
      return 250
    }
  },
  watch: {
    visible(v) {
      if (v) {
        this.tab = "sub"
        this.refreshSid()
        this.load()
      }
    },
  },
  components: { QrcodeVue }
}
</script>
