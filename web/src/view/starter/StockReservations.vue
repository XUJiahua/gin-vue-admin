<template>
  <main class="stock-reservations">
    <h1>库存预留</h1>
    <router-link to="/starter/projects">项目管理</router-link>
    <p v-if="error" role="alert">{{ error }}</p>
    <div class="toolbar">
      <label>租户
        <select v-model="tenant" aria-label="租户" @change="switchTenant">
          <option v-for="item in memberships" :key="item.tenantId" :value="item.tenantId">{{ item.tenantId }}</option>
        </select>
      </label>
      <el-button :disabled="!tenant || loading" @click="refresh">刷新</el-button>
    </div>
    <h2>库存列表</h2>
    <div class="table-scroll">
      <table>
        <caption>库存列表</caption>
        <thead><tr><th scope="col">ID</th><th scope="col">SKU</th><th scope="col">可用数量</th><th scope="col">版本</th><th scope="col">操作</th></tr></thead>
        <tbody>
          <tr v-for="lot in lots" :key="lot.id">
            <td>{{ lot.id }}</td><td>{{ lot.sku }}</td><td>{{ lot.available }}</td><td>{{ lot.version }}</td>
            <td>
              <input v-model.number="quantities[lot.id]" type="number" min="1" max="1000" step="1" :aria-label="`预留数量 ${lot.id}`" :disabled="!canWriteLot(lot) || loading">
              <el-button :aria-label="`预留 ${lot.id}`" :disabled="!canWriteLot(lot) || loading" @click="reserve(lot)">预留</el-button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <div class="toolbar">
      <el-button :disabled="loading || lotOffset === 0" @click="page('lot', -20)">库存上一页</el-button>
      <el-button :disabled="loading || lots.length < 20 || lotOffset >= 100000" @click="page('lot', 20)">库存下一页</el-button>
    </div>
    <h2>预留列表</h2>
    <div class="table-scroll">
      <table>
        <caption>预留列表</caption>
        <thead><tr><th scope="col">ID</th><th scope="col">库存ID</th><th scope="col">数量</th><th scope="col">状态</th><th scope="col">版本</th><th scope="col">操作</th></tr></thead>
        <tbody>
          <tr v-for="row in reservations" :key="row.id">
            <td>{{ row.id }}</td><td>{{ row.lotId }}</td><td>{{ row.quantity }}</td><td>{{ row.status }}</td><td>{{ row.version }}</td>
            <td>
              <el-button :aria-label="`释放 ${row.id}`" :disabled="!canWriteReservation(row) || row.status !== 'held' || loading" @click="transition(row, 'release')">释放</el-button>
              <el-button :aria-label="`出库 ${row.id}`" :disabled="!canWriteReservation(row) || row.status !== 'held' || loading" @click="transition(row, 'fulfill')">出库</el-button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <div class="toolbar">
      <el-button :disabled="loading || reservationOffset === 0" @click="page('reservation', -20)">预留上一页</el-button>
      <el-button :disabled="loading || reservations.length < 20 || reservationOffset >= 100000" @click="page('reservation', 20)">预留下一页</el-button>
    </div>
  </main>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { getMemberships } from '@/api/starter/projects'
import { listStockLots, listReservations, reserveStock, transitionReservation } from '@/api/starter/stockReservations'

defineOptions({ name: 'StockReservations' })
const memberships = ref([])
const subject = ref('')
const tenant = ref('')
const lots = ref([])
const reservations = ref([])
const quantities = ref({})
const lotOwners = ref({})
const lotOffset = ref(0)
const reservationOffset = ref(0)
const loading = ref(false)
const error = ref('')
let generation = 0
const membership = computed(() => memberships.value.find((m) => m.tenantId === tenant.value))
const canWriteLot = (lot) => membership.value?.writeScope === 'tenant' ||
  (membership.value?.writeScope === 'own' && lot.ownerId === subject.value)
const canWriteReservation = (row) => membership.value?.writeScope === 'tenant' ||
  (membership.value?.writeScope === 'own' && row.ownerId === subject.value &&
    lotOwners.value[row.lotId] === subject.value)
const errorText = (err) => err.response?.status === 409
  ? '数据已变化，请刷新后重试' : err.response?.data?.msg || err.message || '请求失败'

// Resolve only the current reservation page's needed owners, independently of
// the inventory display offset. These rows are hints for UI controls; every
// command still rechecks both resources and live membership on the server.
async function resolveLotOwners(selected, inventory, held, me, current) {
  const owners = Object.fromEntries(inventory.map((lot) => [lot.id, lot.ownerId]))
  const scope = me.memberships.find((m) => m.tenantId === selected)?.writeScope
  if (scope !== 'own') return owners
  const needed = new Set(held.filter((row) => row.status === 'held' &&
    row.ownerId === me.principal.subject && !Object.hasOwn(owners, row.lotId)).map((row) => row.lotId))
  for (let offset = 0; needed.size && offset <= 100000; offset += 100) {
    const result = await listStockLots(selected, offset, 100)
    if (current !== generation) return {}
    for (const lot of result.data) {
      owners[lot.id] = lot.ownerId
      needed.delete(lot.id)
    }
    if (result.data.length < 100) break
  }
  return owners
}

async function refresh() {
  const current = ++generation
  if (!tenant.value) return
  const selected = tenant.value
  loading.value = true
  error.value = ''
  lotOwners.value = {}
  try {
    // Membership discovery is live too; do not infer write scope from visible rows.
    const [inventory, held, me] = await Promise.all([
      listStockLots(selected, lotOffset.value), listReservations(selected, reservationOffset.value), getMemberships()
    ])
    if (current !== generation) return
    const owners = await resolveLotOwners(selected, inventory.data, held.data, me.data, current)
    if (current !== generation) return
    lotOwners.value = owners
    lots.value = inventory.data
    reservations.value = held.data
    memberships.value = me.data.memberships
    subject.value = me.data.principal.subject
    for (const lot of lots.value) quantities.value[lot.id] ??= 1
  } catch (err) { if (current === generation) error.value = errorText(err) }
  finally { if (current === generation) loading.value = false }
}
function switchTenant() {
  ++generation
  lots.value = []
  reservations.value = []
  quantities.value = {}
  lotOwners.value = {}
  error.value = ''
  lotOffset.value = 0
  reservationOffset.value = 0
  return refresh()
}
function page(kind, delta) {
  if (kind === 'lot') lotOffset.value += delta
  else reservationOffset.value += delta
  return refresh()
}
async function mutate(operation) {
  const current = generation
  const selected = tenant.value
  loading.value = true
  error.value = ''
  try {
    await operation(selected)
    if (current === generation) await refresh()
  } catch (err) {
    // Keep stale rows on conflict. Only explicit refresh issues subsequent GETs.
    if (current === generation) error.value = errorText(err)
  } finally { if (current === generation || tenant.value === selected) loading.value = false }
}
function reserve(lot) {
  const quantity = quantities.value[lot.id]
  if (!Number.isInteger(quantity) || quantity < 1 || quantity > 1000) {
    error.value = '预留数量必须是1至1000的整数'
    return
  }
  return mutate((selected) => reserveStock(selected, lot.id, quantity))
}
function transition(row, action) { return mutate((selected) => transitionReservation(selected, row, action)) }
onMounted(async () => {
  try {
    const me = await getMemberships()
    memberships.value = me.data.memberships
    subject.value = me.data.principal.subject
    tenant.value = [...memberships.value].sort((a, b) => a.tenantId.localeCompare(b.tenantId))[0]?.tenantId || ''
    await refresh()
  } catch (err) { error.value = errorText(err) }
})
</script>

<style scoped>
.stock-reservations { max-width: 1400px; margin: 24px auto; padding: 24px; }
.toolbar { display: flex; gap: 12px; align-items: center; margin: 16px 0; }
.table-scroll { overflow-x: auto; }
table { width: 100%; border-collapse: collapse; }
th, td { text-align: left; padding: 10px; border-bottom: 1px solid #b8bdc5; }
caption { text-align: left; padding: 8px; }
input { width: 72px; padding: 6px; }
select { padding: 6px; }
[role="alert"] { color: #b42318; }
</style>
