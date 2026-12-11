/**
 * plugins/vuetify.ts
 *
 * Framework documentation: https://vuetifyjs.com
 */

// Styles
import '@mdi/font/css/materialdesignicons.css'
import 'vuetify/styles/main.css'
import '@/styles/theme.css'

import { fa, en, vi, zhHans, zhHant, ru } from 'vuetify/locale'

// Composables
import { createVuetify } from 'vuetify'

export default createVuetify({
  defaults: {
    VRow: { dense: true },
    VTextField: {
      variant: 'solo-filled',
      flat: true,
    },
    VSelect: {
      variant: 'solo-filled',
      flat: true,
    },
    VCombobox: {
      variant: 'solo-filled',
      flat: true,
    },
    VTextarea: {
      variant: 'solo-filled',
      flat: true,
    },
  },
  theme: {
    defaultTheme: localStorage.getItem('theme') ?? 'dark',
    themes: {
      // 暖白 · 香槟古铜金（高对比日光版）
      light: {
        dark: false,
        colors: {
          background: '#F6F3EB',
          surface: '#FFFFFF',
          'surface-bright': '#FFFDF9',
          'surface-light': '#F1ECE0',
          'surface-variant': '#EAE2D0',
          'on-surface-variant': '#574B35',
          primary: '#9A6E0F',
          'on-primary': '#FFFFFF',
          secondary: '#0D8A63',
          accent: '#C49222',
          success: '#168A4A',
          info: '#0284C7',
          warning: '#D97706',
          error: '#DC2626',
        },
      },
      // 黑曜 · 鎏金奢华版
      dark: {
        dark: true,
        colors: {
          background: '#09090B',
          surface: '#12110E',
          'surface-bright': '#1E1B15',
          'surface-light': '#181611',
          'surface-variant': '#231F17',
          'on-surface-variant': '#CFC4AE',
          primary: '#E5B84B',
          'on-primary': '#171104',
          secondary: '#34D399',
          accent: '#F5D47B',
          success: '#22C55E',
          info: '#38BDF8',
          warning: '#F59E0B',
          error: '#F43F5E',
        },
      },
    },
  },
  locale: {
    locale: localStorage.getItem('locale') ?? 'zhHans',
    fallback: 'en',
    messages: { en, fa, vi, zhHans, zhHant, ru },
  },
})
