<template>
  <v-app-bar :elevation="0" height="58" class="zx-appbar px-2">
    <v-btn
      v-if="isMobile"
      icon="mdi-menu"
      variant="text"
      color="primary"
      @click="$emit('toggleDrawer')"
    />

    <div class="zx-appbar__title-wrap ms-2">
      <span class="zx-appbar__title zx-gold-text">{{ $t(<string>route.name) }}</span>
    </div>

    <v-spacer />

    <!-- 实时在线状态胶囊 -->
    <div class="zx-status-pill me-2 d-none d-sm-inline-flex" @click="router.push('/clients')">
      <span class="zx-dot" :class="onlineUsersCount > 0 ? 'zx-dot--online' : 'zx-dot--idle'"></span>
      <span class="zx-status-pill__label">{{ $t('online') }}</span>
      <strong class="zx-status-pill__val zx-num">{{ onlineUsersCount }}</strong>
    </div>

    <!-- 快捷语言切换 -->
    <v-menu location="bottom end">
      <template v-slot:activator="{ props }">
        <v-btn icon variant="text" size="small" v-bind="props" color="primary" class="me-1">
          <v-icon size="20">mdi-translate</v-icon>
        </v-btn>
      </template>
      <v-list density="compact">
        <v-list-item
          v-for="lang in languages"
          :key="lang.value"
          :active="$i18n.locale === lang.value"
          @click="changeLocale(lang.value)"
        >
          <v-list-item-title>{{ lang.title }}</v-list-item-title>
        </v-list-item>
      </v-list>
    </v-menu>

    <!-- 深浅主题切换 -->
    <v-menu location="bottom end">
      <template v-slot:activator="{ props }">
        <v-btn icon variant="text" size="small" v-bind="props" color="primary">
          <v-icon size="20">mdi-theme-light-dark</v-icon>
        </v-btn>
      </template>
      <v-list density="compact">
        <v-list-item
          v-for="th in themes"
          :key="th.value"
          @click="changeTheme(th.value)"
          :prepend-icon="th.icon"
          :active="isActiveTheme(th.value)"
        >
          <v-list-item-title>{{ $t(`theme.${th.value}`) }}</v-list-item-title>
        </v-list-item>
      </v-list>
    </v-menu>
  </v-app-bar>
</template>

<script lang="ts" setup>
import { computed } from 'vue'
import { useLocale, useTheme } from 'vuetify'
import { useRoute, useRouter } from 'vue-router'
import Data from '@/store/modules/data'
import { i18n, languages } from '@/locales'

defineProps(['isMobile'])

const route = useRoute()
const router = useRouter()
const theme = useTheme()
const locale = useLocale()

const onlineUsersCount = computed(() => Data().onlines?.user?.length ?? 0)

const themes = [
  { value: 'light', icon: 'mdi-white-balance-sunny' },
  { value: 'dark', icon: 'mdi-moon-waning-crescent' },
  { value: 'system', icon: 'mdi-laptop' },
]

const changeLocale = (l: any) => {
  const target = l ?? 'en'
  i18n.global.locale.value = target
  locale.current.value = target
  localStorage.setItem('locale', target)
}

const changeTheme = (th: string) => {
  theme.change(th)
  localStorage.setItem('theme', th)
}

const isActiveTheme = (th: string) => {
  const current = localStorage.getItem('theme') ?? 'dark'
  return current == th
}
</script>

<style scoped>
.zx-appbar__title-wrap {
  display: flex;
  align-items: center;
}
.zx-appbar__title {
  font-size: 18px;
  font-weight: 800;
  letter-spacing: 0.04em;
}

.zx-status-pill {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  padding: 5px 12px;
  border-radius: 999px;
  font-size: 12.5px;
  cursor: pointer;
  border: 1px solid rgba(212, 165, 49, 0.24);
  background: rgba(212, 165, 49, 0.08);
  transition: border-color 0.18s ease, background 0.18s ease;
}
.zx-status-pill:hover {
  border-color: rgba(229, 184, 75, 0.5);
  background: rgba(212, 165, 49, 0.14);
}
.zx-status-pill__label {
  opacity: 0.78;
}
.zx-status-pill__val {
  color: rgb(var(--v-theme-primary));
  font-weight: 700;
}
</style>
