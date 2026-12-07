<template>
  <v-navigation-drawer
    v-model="showDrawer"
    class="zx-drawer"
    theme="dark"
    :temporary="isMobile"
    :expand-on-hover="!isMobile"
    :rail="!isMobile"
    :permanent="!isMobile"
    @click="isMobile ? $emit('toggleDrawer') : null"
  >
    <v-list-item
      class="drawer-brand"
      height="72"
    >
      <template #prepend>
        <img class="drawer-coin" src="@/assets/logo.svg" alt="Zephyr" />
      </template>
      <div class="drawer-name zx-gold-text" lang="en">ZEPHYR</div>
      <div class="drawer-motto">赚够三千万我就收手</div>
      <template v-slot:append v-if="isMobile">
        <v-icon icon="mdi-close" />
      </template>
    </v-list-item>

    <div class="drawer-sep"></div>

    <v-list density="compact" nav class="drawer-nav">
      <v-list-item link
        v-for="item in menu"
        :key="item.title"
        :to="item.path"
        :active="router.currentRoute.value.path == item.path">
        <template v-slot:prepend>
          <v-icon :icon="item.icon"></v-icon>
        </template>
        <v-list-item-title v-text="$t(item.title)"></v-list-item-title>
      </v-list-item>
    </v-list>
    <template v-slot:append>
      <div class="drawer-sep"></div>
      <v-list-item class="drawer-logout" prepend-icon="mdi-logout-variant" :title="$t('menu.logout')" @click="Logout"></v-list-item>
    </template>
  </v-navigation-drawer>
</template>

<script lang="ts" setup>
import { computed } from 'vue'
import router from '@/router'
import { logout } from '@/plugins/httputil'

const props = defineProps(['isMobile','displayDrawer'])

const showDrawer = computed((): boolean => {
  return props.displayDrawer
})

const menu = [
  { title: 'pages.home', icon: 'mdi-crown-outline',  path: '/' },
  { title: 'pages.inbounds', icon: 'mdi-tray-arrow-down',  path: '/inbounds' },
  { title: 'pages.clients', icon: 'mdi-account-group-outline',  path: '/clients' },
  { title: 'pages.outbounds', icon: 'mdi-tray-arrow-up',  path: '/outbounds' },
  { title: 'pages.endpoints', icon: 'mdi-hub-outline',  path: '/endpoints' },
  { title: 'pages.services', icon: 'mdi-server-network-outline',  path: '/services' },
  { title: 'pages.tls', icon: 'mdi-shield-lock-outline',  path: '/tls' },
  { title: 'pages.basics', icon: 'mdi-tune-variant',  path: '/basics' },
  { title: 'pages.rules', icon: 'mdi-sign-direction',  path: '/rules' },
  { title: 'pages.dns', icon: 'mdi-web',  path: '/dns' },
  { title: 'pages.admins', icon: 'mdi-account-tie-outline',  path: '/admins' },
  { title: 'pages.settings', icon: 'mdi-cog-outline',  path: '/settings' },
]

const Logout = async () => {
  logout()
}
</script>

<style scoped>
.zx-drawer {
  background:
    radial-gradient(420px 260px at 0% 0%, rgba(226, 184, 76, 0.16), transparent 70%),
    linear-gradient(180deg, #14110c 0%, #0a0907 100%) !important;
  border-inline-end: 1px solid rgba(226, 184, 76, 0.22) !important;
}

.drawer-brand {
  --v-list-prepend-gap: 12px;
}
.v-navigation-drawer--rail:not(.v-navigation-drawer--is-hovering) .drawer-brand {
  padding-inline-start: 8px;
}
.drawer-coin {
  width: 40px;
  height: 40px;
  filter: drop-shadow(0 0 10px rgba(242, 201, 76, 0.45));
  transition: transform 0.6s ease;
}
.drawer-brand:hover .drawer-coin {
  transform: rotateY(360deg);
}
.drawer-name {
  font: 800 19px/1.1 "Didot", "Bodoni MT", Georgia, serif;
  letter-spacing: 0.22em;
  white-space: nowrap;
}
.drawer-motto {
  margin-top: 3px;
  font-size: 11.5px;
  letter-spacing: 0.12em;
  color: rgba(242, 216, 150, 0.72);
  white-space: nowrap;
}

.drawer-sep {
  height: 1px;
  margin: 2px 12px;
  background: linear-gradient(90deg, transparent, rgba(226, 184, 76, 0.6), transparent);
}

.drawer-nav :deep(.v-list-item) {
  border-radius: 12px;
  margin-bottom: 3px;
  color: rgba(240, 228, 200, 0.82);
  transition: background 0.2s ease, color 0.2s ease;
}
.drawer-nav :deep(.v-list-item:hover) {
  color: #f6d36b;
}
.drawer-nav :deep(.v-list-item .v-icon) {
  opacity: 0.9;
}
.drawer-nav :deep(.v-list-item--active) {
  color: #1a1306 !important;
  background: linear-gradient(135deg, #f6d36b 0%, #d9a829 60%, #b8860b 100%);
  box-shadow: 0 6px 16px -6px rgba(226, 184, 76, 0.8);
}
.drawer-nav :deep(.v-list-item--active .v-list-item__overlay) {
  opacity: 0 !important;
}
.drawer-nav :deep(.v-list-item--active .v-list-item-title) {
  font-weight: 700;
}
.drawer-logout {
  color: rgba(240, 228, 200, 0.7);
}
.drawer-logout:hover {
  color: #ff8a8a;
}
</style>
