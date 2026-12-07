/**
 * plugins/vuetify.ts
 *
 * Framework documentation: https://vuetifyjs.com`
 */

// Styles
import '@mdi/font/css/materialdesignicons.css'
import 'vuetify/styles/main.css'
import '@/styles/theme.css'

import { fa, en, vi, zhHans, zhHant, ru } from 'vuetify/locale'

// Composables
import { createVuetify } from 'vuetify'

// https://vuetifyjs.com/en/introduction/why-vuetify/#feature-guides
export default createVuetify({
  defaults: {
    VRow: { dense: true }, // Apply dense to v-row as default
    VTextField: {
      variant: 'solo-filled',
    },
    VSelect: {
      variant: 'solo-filled',
    },
    VCombobox: {
      variant: 'solo-filled',
    },
    VTextarea: {
      variant: 'solo-filled',
    },
  },
  theme: {
    defaultTheme: localStorage.getItem('theme') ?? 'system',
    themes: {
      // 香槟金 · 象牙白
      light: {
        dark: false,
        colors: {
          background: '#F8F4EA',
          surface: '#FFFDF8',
          'surface-variant': '#3A3122',
          'on-surface-variant': '#FFF6DC',
          primary: '#A67C1B',
          'on-primary': '#FFFFFF',
          secondary: '#0E7A5A',
          accent: '#C9A23F',
          success: '#1F9D6B',
          info: '#2F7FA6',
          warning: '#D98A0B',
          error: '#D63A4A',
        },
      },
      // 黑金 · 午夜
      dark: {
        dark: true,
        colors: {
          background: '#0B0A08',
          surface: '#15130F',
          'surface-bright': '#221E17',
          'surface-variant': '#E8D9A8',
          'on-surface-variant': '#1A1408',
          primary: '#E2B84C',
          'on-primary': '#1A1306',
          secondary: '#3DDC97',
          accent: '#F5D27A',
          success: '#34C38F',
          info: '#5BB8D4',
          warning: '#F2A93B',
          error: '#FF5C6C',
        },
      },
    },
  },
  locale: {
    locale: localStorage.getItem("locale") ?? 'en',
    fallback: 'en',
    messages: { en, fa, vi, zhHans, zhHant, ru },
  },
})
