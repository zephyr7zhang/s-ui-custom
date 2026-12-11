<template>
  <div class="zx-login">
    <div class="zx-login__aurora"></div>
    <div class="zx-login__grid"></div>
    <div class="zx-login__halo"></div>

    <!-- 右上角轻量语言与主题胶囊栏 -->
    <div class="zx-login__topbar">
      <v-menu location="bottom end">
        <template v-slot:activator="{ props }">
          <v-btn v-bind="props" variant="text" size="small" class="zx-top-pill">
            <v-icon icon="mdi-translate" size="16" class="me-1" />
            <span>{{ currentLangLabel }}</span>
            <v-icon icon="mdi-chevron-down" size="15" class="ms-1 opacity-70" />
          </v-btn>
        </template>
        <v-list density="compact" theme="dark" class="zx-menu-list">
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

      <v-menu location="bottom end">
        <template v-slot:activator="{ props }">
          <v-btn v-bind="props" variant="text" size="small" icon class="zx-top-pill zx-top-pill--icon">
            <v-icon size="18">mdi-theme-light-dark</v-icon>
          </v-btn>
        </template>
        <v-list density="compact" theme="dark" class="zx-menu-list">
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
    </div>

    <v-container class="fill-height zx-login__wrap">
      <v-row justify="center" align="center">
        <v-col cols="12" sm="8" md="5" lg="4" style="max-width: 430px;">
          <div class="zx-login__brand">
            <div class="zx-login__logo-ring">
              <img src="@/assets/logo.svg" alt="Zephyr" class="zx-login__logo" />
            </div>
            <div class="zx-login__name zx-gold-text zx-brand-font" lang="en">ZEPHYR</div>
            <div class="zx-login__motto">赚够三千万我就收手</div>
          </div>

          <v-card class="zx-login__card" theme="dark">
            <div class="zx-login__header">
              <span class="zx-login__title">{{ $t('login.title') }}</span>
            </div>
            <v-card-text class="px-6 pb-6 pt-2">
              <v-form @submit.prevent="login" ref="form">
                <v-text-field
                  v-model="username"
                  :label="$t('login.username')"
                  :rules="usernameRules"
                  prepend-inner-icon="mdi-account-outline"
                  autocomplete="username"
                  class="mb-2"
                  required
                ></v-text-field>
                <v-text-field
                  v-model="password"
                  :label="$t('login.password')"
                  :rules="passwordRules"
                  :type="showPassword ? 'text' : 'password'"
                  prepend-inner-icon="mdi-lock-outline"
                  :append-inner-icon="showPassword ? 'mdi-eye-off-outline' : 'mdi-eye-outline'"
                  @click:append-inner="showPassword = !showPassword"
                  autocomplete="current-password"
                  class="mb-3"
                  required
                ></v-text-field>
                <v-btn
                  :loading="loading"
                  type="submit"
                  color="primary"
                  block
                  size="large"
                  class="zx-login__submit"
                >
                  <span>{{ $t('actions.submit') }}</span>
                  <v-icon icon="mdi-arrow-right" size="18" class="ms-2" />
                </v-btn>
              </v-form>
            </v-card-text>
          </v-card>

          <div class="zx-login__foot">
            <span class="zx-login__foot-line"></span>
            <span>每一个字节，都是收益</span>
            <span class="zx-login__foot-line"></span>
          </div>
        </v-col>
      </v-row>
    </v-container>
  </div>
</template>

<script lang="ts" setup>
import { computed, ref } from 'vue'
import { useLocale, useTheme } from 'vuetify'
import { i18n, languages } from '@/locales'
import { useRouter } from 'vue-router'
import HttpUtil from '@/plugins/httputil'

const theme = useTheme()
const locale = useLocale()

const themes = [
  { value: 'light', icon: 'mdi-white-balance-sunny' },
  { value: 'dark', icon: 'mdi-moon-waning-crescent' },
  { value: 'system', icon: 'mdi-laptop' },
]

const currentLangLabel = computed(() => {
  const cur = languages.find((l: any) => l.value === i18n.global.locale.value)
  return cur?.title ?? 'Language'
})

const username = ref('')
const showPassword = ref(false)
const usernameRules = [
  (value: string) => {
    if (value?.length > 0) return true
    return i18n.global.t('login.unRules')
  },
]

const password = ref('')
const passwordRules = [
  (value: string) => {
    if (value?.length > 0) return true
    return i18n.global.t('login.pwRules')
  },
]

const loading = ref(false)
const router = useRouter()

const login = async () => {
  if (username.value == '' || password.value == '') return
  loading.value = true
  const response = await HttpUtil.post('api/login', { user: username.value, pass: password.value })
  if (response.success) {
    setTimeout(() => {
      loading.value = false
      router.push('/')
    }, 350)
  } else {
    loading.value = false
  }
}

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
.zx-login {
  position: relative;
  min-height: 100vh;
  overflow: hidden;
  background:
    radial-gradient(880px 460px at 50% -6%, rgba(229, 184, 75, 0.2), transparent 66%),
    radial-gradient(640px 380px at 92% 96%, rgba(52, 211, 153, 0.06), transparent 62%),
    linear-gradient(180deg, #0d0c0a 0%, #060608 100%);
}
.zx-login__aurora {
  position: absolute;
  inset: -25% -15% auto -15%;
  height: 68%;
  background: conic-gradient(from 195deg at 50% 0%, transparent, rgba(240, 196, 81, 0.15), transparent 38%);
  filter: blur(48px);
  animation: zx-sway 14s ease-in-out infinite alternate;
  pointer-events: none;
}
.zx-login__grid {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(rgba(229, 184, 75, 0.055) 1px, transparent 1px),
    linear-gradient(90deg, rgba(229, 184, 75, 0.055) 1px, transparent 1px);
  background-size: 52px 52px;
  mask-image: radial-gradient(ellipse at 50% 42%, #000 18%, transparent 72%);
  -webkit-mask-image: radial-gradient(ellipse at 50% 42%, #000 18%, transparent 72%);
  pointer-events: none;
}
.zx-login__halo {
  position: absolute;
  top: 50%;
  left: 50%;
  width: 560px;
  height: 560px;
  transform: translate(-50%, -52%);
  border-radius: 50%;
  border: 1px solid rgba(229, 184, 75, 0.08);
  box-shadow: 0 0 120px rgba(229, 184, 75, 0.06) inset;
  pointer-events: none;
}

.zx-login__topbar {
  position: absolute;
  top: 18px;
  right: 22px;
  z-index: 5;
  display: flex;
  align-items: center;
  gap: 8px;
}
.zx-top-pill {
  color: rgba(245, 233, 203, 0.86) !important;
  background: rgba(24, 21, 16, 0.72) !important;
  border: 1px solid rgba(229, 184, 75, 0.22);
  border-radius: 999px !important;
  backdrop-filter: blur(10px);
  padding-inline: 12px;
}
.zx-top-pill--icon {
  width: 34px;
  height: 34px;
  padding: 0;
}
.zx-top-pill:hover {
  border-color: rgba(229, 184, 75, 0.5);
  color: #f6d36b !important;
}
.zx-menu-list {
  background: rgba(20, 18, 14, 0.96) !important;
  border: 1px solid rgba(229, 184, 75, 0.25);
  border-radius: 12px !important;
}

@keyframes zx-sway {
  from { transform: rotate(-5deg); }
  to   { transform: rotate(5deg); }
}
@keyframes zx-float {
  0%, 100% { transform: translateY(0); }
  50%      { transform: translateY(-5px); }
}

.zx-login__wrap {
  position: relative;
  z-index: 2;
}
.zx-login__brand {
  text-align: center;
  margin-bottom: 24px;
}
.zx-login__logo-ring {
  display: inline-flex;
  padding: 10px;
  border-radius: 50%;
  background: radial-gradient(circle, rgba(229, 184, 75, 0.16) 0%, transparent 72%);
  animation: zx-float 5s ease-in-out infinite;
}
.zx-login__logo {
  width: 82px;
  height: 82px;
  filter: drop-shadow(0 6px 22px rgba(242, 201, 76, 0.45));
}
.zx-login__name {
  margin-top: 8px;
  font-size: 34px;
  font-weight: 800;
  line-height: 1.1;
  letter-spacing: 0.34em;
  padding-inline-start: 0.34em;
}
.zx-login__motto {
  margin-top: 7px;
  color: rgba(235, 214, 165, 0.72);
  letter-spacing: 0.32em;
  padding-inline-start: 0.32em;
  font-size: 12.5px;
}

.zx-login__card {
  position: relative;
  border-radius: 22px !important;
  background: linear-gradient(165deg, rgba(28, 25, 19, 0.84) 0%, rgba(14, 13, 10, 0.9) 100%) !important;
  border: 1px solid rgba(229, 184, 75, 0.28) !important;
  box-shadow:
    0 32px 64px -20px rgba(0, 0, 0, 0.9),
    0 0 0 1px rgba(255, 236, 179, 0.05) inset !important;
  backdrop-filter: blur(20px);
  -webkit-backdrop-filter: blur(20px);
}
.zx-login__card::before {
  content: "";
  position: absolute;
  top: 0; left: 15%; right: 15%;
  height: 2px;
  background: linear-gradient(90deg, transparent, #f2c94c, transparent);
}
.zx-login__header {
  text-align: center;
  padding: 22px 24px 10px;
}
.zx-login__title {
  font-size: 18px;
  font-weight: 700;
  letter-spacing: 0.14em;
  color: #f3cf72;
}
.zx-login__submit {
  height: 46px !important;
  border-radius: 12px !important;
  font-size: 15px;
  letter-spacing: 0.08em;
}

.zx-login__foot {
  margin-top: 22px;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 12px;
  font-size: 11.5px;
  letter-spacing: 0.24em;
  color: rgba(235, 214, 165, 0.45);
}
.zx-login__foot-line {
  width: 28px;
  height: 1px;
  background: linear-gradient(90deg, transparent, rgba(229, 184, 75, 0.35), transparent);
}
</style>
