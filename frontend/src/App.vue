<template>
  <v-overlay
    :model-value="loading"
    persistent
    content-class="text-center"
    class="align-center justify-center"
  >
    <div class="zx-loader">
      <img src="@/assets/logo.svg" alt="" />
      <span>{{ $t('loading') }}</span>
    </div>
  </v-overlay>
  <Message />
  <router-view />
</template>

<script lang="ts" setup>
import Message from '@/components/message.vue'
import { inject, ref, Ref } from 'vue'

const loading:Ref = inject('loading')?? ref(false)

// Change page title
document.title = "Zephyr · " + document.location.hostname
</script>

<style>
.v-overlay .v-list-item,
.v-field__input {
  direction: ltr;
}
</style>