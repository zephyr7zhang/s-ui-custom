<template>
  <div class="zx-login">
    <div class="zx-login__glow"></div>
    <div class="zx-login__grid"></div>
    <span v-for="n in 9" :key="n" class="zx-coin" :class="'zx-coin--' + n"></span>

    <v-container class="fill-height zx-login__wrap">
      <v-row justify="center" align="center">
        <v-col cols="12" sm="8" md="5" lg="4">
          <div class="zx-login__brand">
            <img src="@/assets/logo.svg" alt="Zephyr" class="zx-login__logo" />
            <div class="zx-login__name zx-gold-text" lang="en">ZEPHYR</div>
            <div class="zx-login__motto">赚够三千万我就收手</div>
          </div>
          <v-card class="zx-login__card" theme="dark">
            <v-card-title class="headline zx-login__title" v-text="$t('login.title')"></v-card-title>
            <v-card-text>
              <v-form @submit.prevent="login" ref="form">
                <v-text-field v-model="username" :label="$t('login.username')" :rules="usernameRules" prepend-inner-icon="mdi-account-outline" required></v-text-field>
                <v-text-field v-model="password" :label="$t('login.password')" :rules="passwordRules" type="password" prepend-inner-icon="mdi-lock-outline" required></v-text-field>
                <v-btn :loading="loading" type="submit" color="primary" block size="large" class="mt-2" v-text="$t('actions.submit')"></v-btn>
              </v-form>
              <v-select
                density="compact"
                class="mt-2"
                hide-details
                variant="solo"
                :items="languages"
                v-model="$i18n.locale"
                @update:modelValue="changeLocale">
                <template v-slot:append>
                  <v-menu>
                    <template v-slot:activator="{ props }">
                      <v-btn icon v-bind="props">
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
                </template>
              </v-select>
            </v-card-text>
          </v-card>
          <div class="zx-login__foot">每一个字节，都是收益</div>
        </v-col>
      </v-row>
    </v-container>
  </div>
</template>
  
<script lang="ts" setup>
import { ref } from "vue"
import { useLocale,useTheme } from 'vuetify'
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

const username = ref('')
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
  loading.value=true
  const response = await HttpUtil.post('api/login',{user: username.value, pass: password.value})
  if(response.success){
    setTimeout(() => {
      loading.value=false
      router.push('/')
    }, 500)
  } else {
    loading.value=false
  }
}
const changeLocale = (l: any) => {
  locale.current.value = l ?? 'en'
  localStorage.setItem('locale', locale.current.value)
}
const changeTheme = (th: string) => {
  theme.change(th)
  localStorage.setItem('theme', th)
}
const isActiveTheme = (th: string) => {
  const current = localStorage.getItem('theme') ?? 'system'
  return current == th
}
</script>
  


<style scoped>
.zx-login {
  position: relative;
  min-height: 100vh;
  overflow: hidden;
  background:
    radial-gradient(900px 520px at 50% 0%, rgba(226, 184, 76, 0.22), transparent 65%),
    radial-gradient(700px 400px at 100% 100%, rgba(61, 220, 151, 0.07), transparent 60%),
    linear-gradient(180deg, #110e09 0%, #070605 100%);
}
.zx-login__glow {
  position: absolute;
  inset: -20% -20% auto -20%;
  height: 70%;
  background: conic-gradient(from 200deg at 50% 0%, transparent, rgba(242, 201, 76, 0.18), transparent 40%);
  filter: blur(40px);
  animation: zx-sway 12s ease-in-out infinite alternate;
  pointer-events: none;
}
.zx-login__grid {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(rgba(226, 184, 76, 0.06) 1px, transparent 1px),
    linear-gradient(90deg, rgba(226, 184, 76, 0.06) 1px, transparent 1px);
  background-size: 48px 48px;
  mask-image: radial-gradient(ellipse at 50% 40%, #000 20%, transparent 75%);
  -webkit-mask-image: radial-gradient(ellipse at 50% 40%, #000 20%, transparent 75%);
  pointer-events: none;
}

/* 漂浮金币 */
.zx-coin {
  position: absolute;
  bottom: -60px;
  width: 28px;
  height: 28px;
  border-radius: 50%;
  background: radial-gradient(circle at 35% 30%, #fff4c2, #e9b93a 45%, #8a6206 100%);
  box-shadow: 0 0 14px rgba(242, 201, 76, 0.55), inset 0 0 0 2px rgba(255, 243, 191, 0.5);
  opacity: 0.7;
  animation: zx-rise linear infinite;
  pointer-events: none;
}
.zx-coin::after {
  content: "Ƶ";
  position: absolute;
  inset: 0;
  display: grid;
  place-items: center;
  font: 800 15px/1 Georgia, serif;
  color: rgba(80, 55, 0, 0.85);
}
.zx-coin--1 { left: 6%;  animation-duration: 14s; animation-delay: -2s; transform: scale(.8); }
.zx-coin--2 { left: 16%; animation-duration: 19s; animation-delay: -9s; }
.zx-coin--3 { left: 28%; animation-duration: 16s; animation-delay: -5s; transform: scale(.6); }
.zx-coin--4 { left: 41%; animation-duration: 22s; animation-delay: -13s; }
.zx-coin--5 { left: 57%; animation-duration: 15s; animation-delay: -7s; transform: scale(.7); }
.zx-coin--6 { left: 68%; animation-duration: 20s; animation-delay: -1s; }
.zx-coin--7 { left: 79%; animation-duration: 17s; animation-delay: -11s; transform: scale(.9); }
.zx-coin--8 { left: 88%; animation-duration: 23s; animation-delay: -4s; transform: scale(.65); }
.zx-coin--9 { left: 95%; animation-duration: 18s; animation-delay: -15s; }

@keyframes zx-rise {
  0%   { translate: 0 0;       rotate: 0deg;   opacity: 0; }
  10%  { opacity: 0.75; }
  90%  { opacity: 0.6; }
  100% { translate: 30px -115vh; rotate: 540deg; opacity: 0; }
}
@keyframes zx-sway {
  from { transform: rotate(-6deg); }
  to   { transform: rotate(6deg); }
}
@keyframes zx-float {
  0%, 100% { transform: translateY(0) rotateY(0deg); }
  50%      { transform: translateY(-8px) rotateY(180deg); }
}

.zx-login__wrap {
  position: relative;
  z-index: 1;
}
.zx-login__brand {
  text-align: center;
  margin-bottom: 22px;
}
.zx-login__logo {
  width: 96px;
  height: 96px;
  filter: drop-shadow(0 0 26px rgba(242, 201, 76, 0.55));
  animation: zx-float 6s ease-in-out infinite;
}
.zx-login__name {
  margin-top: 10px;
  font: 800 38px/1.1 "Didot", "Bodoni MT", "Playfair Display", Georgia, serif;
  letter-spacing: 0.32em;
  padding-inline-start: 0.32em;
}
.zx-login__motto {
  margin-top: 6px;
  color: rgba(242, 216, 150, 0.8);
  letter-spacing: 0.4em;
  font-size: 13px;
}

.zx-login__card {
  border-radius: 20px !important;
  padding: 8px 6px 4px;
  background: linear-gradient(160deg, rgba(40, 33, 22, 0.78), rgba(16, 14, 10, 0.82)) !important;
  border: 1px solid rgba(226, 184, 76, 0.35);
  box-shadow: 0 30px 60px -20px rgba(0, 0, 0, 0.85), 0 0 0 1px rgba(255, 228, 150, 0.04) inset !important;
  backdrop-filter: blur(16px);
  -webkit-backdrop-filter: blur(16px);
}
.zx-login__card::before {
  content: "";
  position: absolute;
  top: 0; left: 12%; right: 12%;
  height: 2px;
  background: linear-gradient(90deg, transparent, #f2c94c, transparent);
}
.zx-login__title {
  text-align: center;
  font-family: "Didot", Georgia, "Songti SC", "STSong", serif;
  font-weight: 700;
  letter-spacing: 0.12em;
  color: #f6d36b;
}
.zx-login__foot {
  margin-top: 18px;
  text-align: center;
  font-size: 12px;
  letter-spacing: 0.3em;
  color: rgba(242, 216, 150, 0.45);
}
</style>
