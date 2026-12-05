<template>
  <main class="starter-customers">
    <header><h1>客户管理</h1><p>客户资料按租户和数据范围授权；姓名和联系方式仅向有权限的账号展示。</p><router-link to="/starter/projects">返回项目管理</router-link></header>
    <el-alert v-if="error && !dialog" :title="error" type="error" :closable="false" />
    <el-empty v-if="!loading && !enabled" description="客户管理尚未启用。" />
    <el-empty v-else-if="!loading && !memberships.length" description="你还没有客户访问权限，请联系管理员。" />
    <section v-else>
      <div class="toolbar">
        <el-select v-model="tenant" aria-label="客户租户" :disabled="loading" @change="switchTenant"><el-option v-for="item in memberships" :key="item.tenantId" :label="item.tenantId" :value="item.tenantId" /></el-select>
        <el-button :disabled="loading" @click="refresh">刷新权限</el-button>
        <el-button type="primary" :disabled="loading || !canCreate" @click="create">新建客户</el-button>
      </div>
      <el-alert v-if="!canRead" title="当前授权不允许读取客户列表。" type="info" :closable="false" />
      <el-table v-else v-loading="loading" :data="rows" empty-text="暂无可访问的客户">
        <el-table-column prop="name" label="客户名称" min-width="220" />
        <el-table-column prop="phone" label="联系方式" min-width="200" />
        <el-table-column prop="updatedAt" label="更新时间" min-width="220" />
        <el-table-column label="操作" width="180"><template #default="{ row }">
          <el-button link :disabled="loading || !canWrite(row)" @click="edit(row)">编辑</el-button>
          <el-button link type="danger" :disabled="loading || !canWrite(row)" @click="remove(row)">删除</el-button>
        </template></el-table-column>
      </el-table>
      <div v-if="canRead" class="toolbar"><el-button :disabled="loading || offset === 0" @click="page(-20)">上一页</el-button><el-button :disabled="loading || rows.length < 20 || offset >= 100000" @click="page(20)">下一页</el-button></div>
    </section>
    <el-dialog v-model="dialog" :title="editing ? '编辑客户' : '新建客户'" :close-on-click-modal="false" :show-close="!loading">
      <el-alert v-if="error && dialog" :title="error" type="error" :closable="false" />
      <el-form @submit.prevent="save">
        <el-form-item label="客户名称"><el-input v-model="name" aria-label="客户名称" :maxlength="200" :disabled="loading" /></el-form-item>
        <el-form-item label="联系方式"><el-input v-model="phone" aria-label="联系方式" :maxlength="64" :disabled="loading" /></el-form-item>
        <el-button :disabled="loading" @click="dialog = false">取消</el-button><el-button type="primary" native-type="submit" :disabled="loading || !name.trim()">保存</el-button>
      </el-form>
    </el-dialog>
  </main>
</template>
<script setup>
import { computed, onMounted, ref } from 'vue'
import { ElMessageBox } from 'element-plus'
import { getMemberCapabilities } from '@/api/starter/members'
import { getMemberships } from '@/api/starter/projects'
import { listCustomers, createCustomer, updateCustomer, deleteCustomer } from '@/api/starter/customers'
const memberships = ref([]), subject = ref(''), tenant = ref(''), rows = ref([]), enabled = ref(false)
const loading = ref(false), error = ref(''), offset = ref(0), dialog = ref(false), name = ref(''), phone = ref(''), editing = ref(null)
let targetTenant = '', requestId = 0
const member = computed(() => memberships.value.find((m) => m.tenantId === tenant.value))
const canRead = computed(() => ['own', 'tenant'].includes(member.value?.readScope))
const canCreate = computed(() => ['own', 'tenant'].includes(member.value?.writeScope))
const canWrite = (row) => member.value?.writeScope === 'tenant' || (member.value?.writeScope === 'own' && row.ownerId === subject.value)
const errorText = (err) => err.response?.data?.msg || err.message || '请求失败，请重试'
async function load() {
  const current = ++requestId
  rows.value = []
  if (!tenant.value || !canRead.value) return
  loading.value = true; error.value = ''
  try { const response = await listCustomers(tenant.value, offset.value); if (current === requestId) rows.value = response.data || [] }
  catch (err) { if (current === requestId) error.value = errorText(err) }
  finally { if (current === requestId) loading.value = false }
}
async function refresh() {
  loading.value = true; dialog.value = false; error.value = ''; rows.value = []
  try {
    const [me, capabilities] = await Promise.all([getMemberships(), getMemberCapabilities()])
    subject.value = me.data.principal.subject
    memberships.value = me.data.memberships.filter((m) => ['own', 'tenant'].includes(m.readScope) || ['own', 'tenant'].includes(m.writeScope))
    enabled.value = capabilities.data.customers
    if (!memberships.value.some((m) => m.tenantId === tenant.value)) tenant.value = memberships.value[0]?.tenantId || ''
    offset.value = 0
    if (enabled.value) await load()
  } catch (err) { error.value = errorText(err); memberships.value = [] }
  finally { loading.value = false }
}
function switchTenant() { dialog.value = false; offset.value = 0; return load() }
function page(delta) { offset.value += delta; return load() }
function create() { editing.value = null; targetTenant = tenant.value; name.value = ''; phone.value = ''; error.value = ''; dialog.value = true }
function edit(row) { editing.value = { ...row }; targetTenant = tenant.value; name.value = row.name; phone.value = row.phone; error.value = ''; dialog.value = true }
async function mutate(run, target) {
  loading.value = true; error.value = ''
  try { await run(); dialog.value = false; if (tenant.value === target) await load() }
  catch (err) {
    if (err.response?.status === 409) { dialog.value = false; if (tenant.value === target) await load(); error.value = '客户已变化，请刷新后重新编辑。' }
    else error.value = errorText(err)
  } finally { loading.value = false }
}
async function save() {
  const target = targetTenant, row = editing.value, nextName = name.value.trim(), nextPhone = phone.value.trim()
  await mutate(() => row ? updateCustomer(target, row, nextName, nextPhone) : createCustomer(target, nextName, nextPhone), target)
}
async function remove(row) {
  const target = tenant.value
  try { await ElMessageBox.confirm(`确认删除客户“${row.name}”？`, '删除客户'); await mutate(() => deleteCustomer(target, row), target) }
  catch (err) { if (err !== 'cancel' && err !== 'close') error.value = errorText(err) }
}
onMounted(refresh)
</script>
<style scoped>
.starter-customers { max-width: 1200px; margin: 32px auto; padding: 24px; }
header { margin-bottom: 20px; }
h1 { font-size: 28px; margin-bottom: 8px; }
.toolbar { display: flex; gap: 12px; align-items: center; margin: 20px 0; }
.el-select { width: 220px; }
</style>
