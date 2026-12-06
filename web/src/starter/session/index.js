import { reactive } from 'vue'
import { createSessionController } from './controller'
const epochs = reactive({ sessionEpoch: 0, viewEpoch: 0, status: 'unconfirmed' })
export const session = createSessionController({
  readToken: () => localStorage.getItem('token') || '',
  writeToken: (token) => { if (token) localStorage.setItem('token', token); else localStorage.removeItem('token') },
  changed: (state) => Object.assign(epochs, state)
})
export { epochs }
