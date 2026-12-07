<template>
  <v-app-bar :elevation="0" class="zx-appbar">
    <v-icon v-if="isMobile" icon="mdi-menu" color="primary" @click="$emit('toggleDrawer')" />
    <span v-else style="width: 24px"></span>
    <v-app-bar-title class="align-center text-center">
      <span class="zx-gold-text">{{ $t(<string>route.name) }}</span>
    </v-app-bar-title>
    <v-menu>
      <template v-slot:activator="{ props }">
        <v-btn icon v-bind="props" color="primary">
          <v-icon>mdi-theme-light-dark</v-icon>
        </v-btn>
      </template>
      <v-list>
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
import { useTheme } from 'vuetify'
import { useRoute } from 'vue-router'

defineProps(['isMobile'])

const route = useRoute()
const theme = useTheme()
const themes = [
  { value: 'light', icon: 'mdi-white-balance-sunny' },
  { value: 'dark', icon: 'mdi-moon-waning-crescent' },
  { value: 'system', icon: 'mdi-laptop' },
]

const changeTheme = (th: string) => {
  theme.change(th)
  localStorage.setItem('theme', th)
}
const isActiveTheme = (th: string) => {
  const current = localStorage.getItem('theme') ?? 'system'
  return current == th
}
</script>
