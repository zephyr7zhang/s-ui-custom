<template>
  <v-main>
    <div class="zx-view-inner">
      <router-view />
    </div>
  </v-main>
</template>

<script lang="ts" setup>
</script>

<style>
.zx-view-inner {
  padding: 16px 18px 28px;
  max-width: 1720px;
  margin: 0 auto;
}
@media (max-width: 600px) {
  .zx-view-inner {
    padding: 12px 10px 24px;
  }
}
</style>
