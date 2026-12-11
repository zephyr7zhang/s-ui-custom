<template>
  <v-navigation-drawer
    v-model="showDrawer"
    class="zx-drawer"
    theme="dark"
    width="268"
    :temporary="isMobile"
    :expand-on-hover="!isMobile"
    :rail="!isMobile"
    :permanent="!isMobile"
    @click="isMobile ? $emit('toggleDrawer') : null"
  >
    <div class="drawer-brand">
      <img class="drawer-coin" src="@/assets/logo.svg" alt="Zephyr" />
      <div class="drawer-brand-text">
        <div class="drawer-name zx-gold-text zx-brand-font" lang="en">ZEPHYR</div>
        <div class="drawer-motto">赚够三千万我就收手</div>
      </div>
      <v-btn
        v-if="isMobile"
        icon="mdi-close"
        variant="text"
        size="x-small"
        class="ms-auto"
      />
    </div>

    <div class="drawer-sep"></div>

    <v-list density="compact" nav class="drawer-nav">
      <template v-for="item in menu" :key="item.title">
        <div v-if="item.dividerBefore" class="drawer-group-sep"></div>
        <v-list-item
          link
          :to="item.path"
          :active="router.currentRoute.value.path == item.path"
        >
          <template v-slot:prepend>
            <v-icon :icon="item.icon" size="20"></v-icon>
          </template>
          <v-list-item-title v-text="$t(item.title)"></v-list-item-title>
        </v-list-item>
      </template>
    </v-list>

    <template v-slot:append>
      <div class="drawer-sep"></div>
      <div class="pa-2">
        <v-list-item
          class="drawer-logout"
          prepend-icon="mdi-logout-variant"
          :title="$t('menu.logout')"
          rounded="lg"
          @click="Logout"
        ></v-list-item>
      </div>
    </template>
  </v-navigation-drawer>
</template>

<script lang="ts" setup>
import { computed } from 'vue'
import router from '@/router'
import { logout } from '@/plugins/httputil'

const props = defineProps(['isMobile', 'displayDrawer'])

const showDrawer = computed((): boolean => {
  return props.displayDrawer
})

const menu = [
  { title: 'pages.home', icon: 'mdi-crown-outline', path: '/' },
  { title: 'pages.inbounds', icon: 'mdi-tray-arrow-down', path: '/inbounds' },
  { title: 'pages.clients', icon: 'mdi-account-group-outline', path: '/clients' },
  { title: 'pages.outbounds', icon: 'mdi-tray-arrow-up', path: '/outbounds', dividerBefore: true },
  { title: 'pages.endpoints', icon: 'mdi-hub-outline', path: '/endpoints' },
  { title: 'pages.services', icon: 'mdi-server-network-outline', path: '/services' },
  { title: 'pages.tls', icon: 'mdi-shield-lock-outline', path: '/tls' },
  { title: 'pages.basics', icon: 'mdi-tune-variant', path: '/basics' },
  { title: 'pages.rules', icon: 'mdi-sign-direction', path: '/rules' },
  { title: 'pages.dns', icon: 'mdi-web', path: '/dns' },
  { title: 'pages.admins', icon: 'mdi-account-tie-outline', path: '/admins', dividerBefore: true },
  { title: 'pages.settings', icon: 'mdi-cog-outline', path: '/settings' },
]

const Logout = async () => {
  logout()
}
</script>

<style scoped>
.zx-drawer {
  background:
    radial-gradient(360px 240px at 0% 0%, rgba(229, 184, 75, 0.13), transparent 70%),
    linear-gradient(180deg, #13110d 0%, #09090b 100%) !important;
  border-inline-end: 1px solid rgba(229, 184, 75, 0.18) !important;
}

.drawer-brand {
  display: flex;
  align-items: center;
  gap: 12px;
  height: 64px;
  padding: 0 12px;
  overflow: hidden;
}
.drawer-coin {
  width: 32px;
  min-width: 32px;
  height: 32px;
  aspect-ratio: 1 / 1;
  flex-shrink: 0;
  filter: drop-shadow(0 0 8px rgba(242, 201, 76, 0.4));
  transition: transform 0.6s cubic-bezier(0.22, 1, 0.36, 1);
}
.drawer-brand:hover .drawer-coin {
  transform: rotateY(360deg);
}
.drawer-brand-text {
  min-width: 0;
  opacity: 1;
  transition: opacity 0.18s ease;
}
.v-navigation-drawer--rail:not(.v-navigation-drawer--is-hovering) .drawer-brand-text {
  opacity: 0;
  pointer-events: none;
}
.drawer-name {
  font-size: 17px;
  font-weight: 800;
  line-height: 1.15;
  letter-spacing: 0.22em;
  white-space: nowrap;
}
.drawer-motto {
  margin-top: 2px;
  font-size: 11px;
  letter-spacing: 0.08em;
  color: rgba(235, 214, 165, 0.65);
  white-space: nowrap;
}

.drawer-sep {
  height: 1px;
  margin: 0 12px;
  background: linear-gradient(90deg, transparent, rgba(229, 184, 75, 0.45), transparent);
}
.drawer-group-sep {
  height: 1px;
  margin: 6px 10px;
  background: rgba(229, 184, 75, 0.12);
}

.drawer-nav {
  padding: 8px !important;
}
.drawer-nav :deep(.v-list-item) {
  position: relative;
  border-radius: 10px;
  margin-bottom: 3px;
  min-height: 40px;
  color: rgba(236, 226, 204, 0.78);
  transition: background 0.18s ease, color 0.18s ease;
}
.drawer-nav :deep(.v-list-item:hover) {
  color: #f5d47b;
  background: rgba(229, 184, 75, 0.07);
}
.drawer-nav :deep(.v-list-item .v-icon) {
  opacity: 0.9;
}
.drawer-nav :deep(.v-list-item--active) {
  color: #f7d983 !important;
  background: linear-gradient(90deg, rgba(229, 184, 75, 0.22) 0%, rgba(229, 184, 75, 0.05) 100%) !important;
  box-shadow: inset 3px 0 0 #e5b84b;
}
.drawer-nav :deep(.v-list-item--active .v-list-item__overlay) {
  opacity: 0 !important;
}
.drawer-nav :deep(.v-list-item--active .v-list-item-title) {
  font-weight: 700;
}

.drawer-logout {
  color: rgba(236, 226, 204, 0.72);
  min-height: 40px;
}
.drawer-logout:hover {
  color: #fb7185;
  background: rgba(244, 63, 94, 0.1);
}
</style>
