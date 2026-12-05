// Runs the actual page's script with API/ref seams; no dependency sources read.
import { readFileSync } from 'node:fs'
import { test } from 'node:test'
import assert from 'node:assert/strict'

const page = readFileSync(new URL('../../../../web/src/view/starter/StockReservations.vue', import.meta.url), 'utf8')
const script = page.match(/<script setup>([\s\S]*?)<\/script>/)[1].replace(/^import .*$/gm, '')
function setup() {
  const calls = []
  const inventory = Array.from({ length: 21 }, (_, i) => ({ id: `lot${i + 1}`, ownerId: 'alice' }))
  inventory.push({ id: 'foreign', ownerId: 'bob' })
  const held = [
    { id: 'own', ownerId: 'alice', lotId: 'lot21', status: 'held', version: 1 },
    { id: 'other-lot', ownerId: 'alice', lotId: 'foreign', status: 'held', version: 1 }
  ]
  const api = {
    ref: (value) => ({ value }), computed: (get) => ({ get value() { return get() } }),
    onMounted() {}, defineOptions() {},
    getMemberships: async () => ({ data: { principal: { subject: 'alice' }, memberships: [
      { tenantId: 'alpha', readScope: 'tenant', writeScope: 'own' },
      { tenantId: 'beta', readScope: 'tenant', writeScope: 'own' }
    ] } }),
    listStockLots: async (tenant, offset = 0, limit = 20) => {
      calls.push([tenant, offset, limit])
      return { data: tenant === 'alpha' ? inventory.slice(offset, offset + limit) : [] }
    },
    listReservations: async (tenant) => ({ data: tenant === 'alpha' ? held : [] }),
    reserveStock() {}, transitionReservation: async () => { throw { response: { status: 409 } } }
  }
  const make = new Function(...Object.keys(api), `${script};return { tenant, lots, reservations, error, loading, refresh, switchTenant, transition, canWriteReservation };`)
  const ui = make(...Object.values(api))
  ui.tenant.value = 'alpha'
  return { ui, calls, inventory }
}

test('own commands resolve both owners independently of inventory display page', async () => {
  const { ui } = setup()
  await ui.refresh()
  assert.equal(ui.lots.value.length, 20)
  assert.equal(ui.lots.value.some((lot) => lot.id === 'lot21'), false)
  assert.equal(ui.canWriteReservation(ui.reservations.value[0]), true)
  assert.equal(ui.canWriteReservation(ui.reservations.value[1]), false)
  assert.equal(ui.loading.value, false)
})

test('tenant switch drops prior rows and command ownership', async () => {
  const { ui } = setup()
  await ui.refresh()
  const old = ui.reservations.value[0]
  ui.tenant.value = 'beta'
  await ui.switchTenant()
  assert.deepEqual(ui.lots.value, [])
  assert.deepEqual(ui.reservations.value, [])
  assert.equal(ui.canWriteReservation(old), false)
})

test('409 keeps rows and ownership without automatically loading any lot page', async () => {
  const { ui, calls } = setup()
  await ui.refresh()
  const old = ui.reservations.value[0]
  const before = calls.length
  await ui.transition(old, 'release')
  assert.equal(ui.error.value, '数据已变化，请刷新后重试')
  assert.equal(ui.reservations.value[0], old)
  assert.equal(calls.length, before)
  assert.equal(ui.canWriteReservation(old), true)
})


test('explicit refresh invalidates previously resolved owner hints', async () => {
  const { ui, inventory } = setup()
  await ui.refresh()
  const row = ui.reservations.value[0]
  assert.equal(ui.canWriteReservation(row), true)
  inventory[20].ownerId = 'bob'
  await ui.refresh()
  assert.equal(ui.canWriteReservation(row), false)
})
