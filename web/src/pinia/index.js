import { createPinia } from 'pinia'
import { useAppStore } from '@/pinia/modules/app'

const store = createPinia()

export { store, useAppStore }
