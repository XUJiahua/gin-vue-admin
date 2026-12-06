<template>
  <PageContainer :notice="notice" title="客户管理">
    <el-alert v-if="error && !dialog" :title="error" type="error" :closable="false" />
    <el-empty v-if="!loading && !enabled" description="客户管理尚未启用。" />
    <el-empty v-else-if="!loading && !memberships.length" description="你还没有客户访问权限，请联系管理员。" />
    <section v-else>
      <div class="toolbar">
        <el-button :disabled="!available || (loading)" @click="refresh">刷新数据</el-button>
        <el-button type="primary" :disabled="!available || (loading || !canCreate)" @click="create">新建客户</el-button>
      </div>
      <el-alert v-if="!canRead" title="当前授权不允许读取客户列表。" type="info" :closable="false" />
      <el-table v-else v-loading="loading" :data="rows" empty-text="暂无可访问的客户">
        <el-table-column prop="name" label="客户名称" min-width="220" />
        <el-table-column prop="phone" label="联系方式" min-width="200" />
        <el-table-column prop="updatedAt" label="更新时间" min-width="220" />
        <el-table-column label="完整标识" min-width="220"><template #default="{ row }"><EntityId :value="row.id" /></template></el-table-column>
        <el-table-column label="操作" width="180"><template #default="{ row }">
          <el-button link :disabled="!available || (loading || !canWrite(row))" @click="edit(row)">编辑</el-button>
          <el-button link type="danger" :disabled="!available || (loading || !canWrite(row))" @click="remove(row)">删除</el-button>
        </template></el-table-column>
      </el-table>
      <div v-if="canRead" class="toolbar"><el-button :disabled="!available || (loading || offset === 0)" @click="page(-20)">上一页</el-button><el-button :disabled="!available || (loading || rows.length < 20 || offset >= 100000)" @click="page(20)">下一页</el-button></div>
    </section>
    <el-dialog v-model="dialog" :title="editing ? '编辑客户' : '新建客户'" :close-on-click-modal="false" :show-close="!loading">
      <el-alert v-if="error && dialog" :title="error" type="error" :closable="false" />
      <el-form :inert="!available" @submit.prevent="save">
        <el-form-item label="客户名称"><el-input v-model="name" aria-label="客户名称" :maxlength="200" :disabled="!available || (loading)" /></el-form-item>
        <el-form-item label="联系方式"><el-input v-model="phone" aria-label="联系方式" :maxlength="64" :disabled="!available || (loading)" /></el-form-item>
        <el-button :disabled="!available || (loading)" @click="dialog = false">取消</el-button><el-button type="primary" native-type="submit" :disabled="!available || (loading || !name.trim())">保存</el-button>
      </el-form>
    </el-dialog>
  </PageContainer>
</template>
<script setup>
import EntityId from '@/components/starter/EntityId.vue'
import PageContainer from '@/components/starter/PageContainer.vue'
import { usePageContext, useDirty, usePageLoader, errorText } from '@/starter/page'
const { memberships, principal, tenant, capabilities, available } = usePageContext()
const subject = principal

import { computed, onMounted, ref } from 'vue'
import { ElMessageBox } from 'element-plus'
import { listCustomers, createCustomer, updateCustomer, deleteCustomer } from '@/api/starter/customers'
const notice = ref('')
const rows = ref([]), enabled = computed(() => capabilities.value.customers)
const loading = ref(false), error = ref(''), offset = ref(0), dialog = ref(false), name = ref(''), phone = ref(''), editing = ref(null)
useDirty(() => dialog.value && (name.value !== (editing.value?.name || '') || phone.value !== (editing.value?.phone || '')))
let targetTenant = '', requestId = 0
const member = computed(() => memberships.value.find((m) => m.tenantId === tenant.value))
const canRead = computed(() => ['own', 'tenant'].includes(member.value?.readScope))
const canCreate = computed(() => ['own', 'tenant'].includes(member.value?.writeScope))
const canWrite = (row) => member.value?.writeScope === 'tenant' || (member.value?.writeScope === 'own' && row.ownerId === subject.value)
async function load() {
  const current = ++requestId
  if (!available.value || !tenant.value || !canRead.value) return
  loading.value = true; error.value = ''
  try { const response = await listCustomers(tenant.value, offset.value); if (current === requestId) rows.value = response.data || [] }
  catch (err) { if (current === requestId) error.value = errorText(err) }
  finally { if (current === requestId) loading.value = false }
}
async function refresh() { await load() }
function page(delta) { offset.value += delta; return load() }
function create() { editing.value = null; targetTenant = tenant.value; name.value = ''; phone.value = ''; error.value = ''; dialog.value = true }
function edit(row) { editing.value = { ...row }; targetTenant = tenant.value; name.value = row.name; phone.value = row.phone; error.value = ''; dialog.value = true }
async function mutate(run, target) {
  notice.value = ''
  loading.value = true; error.value = ''
  try { const result = await run(); notice.value = '操作成功。' + (result?.data?.id ? ' 标识：' + result.data.id : ''); dialog.value = false; if (tenant.value === target) await load() }
  catch (err) {
    error.value = errorText(err)
  } finally { loading.value = false }
}
async function save() {
  notice.value = ''
  const target = targetTenant, row = editing.value, nextName = name.value.trim(), nextPhone = phone.value.trim()
  await mutate(() => row ? updateCustomer(target, row, nextName, nextPhone) : createCustomer(target, nextName, nextPhone), target)
}
async function remove(row) {
  const target = tenant.value
  try { await ElMessageBox.confirm(`确认删除客户“${row.name}”？`, '删除客户'); await mutate(() => deleteCustomer(target, row), target) }
  catch (err) { if (err !== 'cancel' && err !== 'close') error.value = errorText(err) }
}
usePageLoader(load)
onMounted(refresh)
</script>
<style scoped>

header { margin-bottom: 20px; }
.toolbar { display: flex; gap: 12px; align-items: center; margin: 20px 0; }
.el-select { width: 220px; }
</style>
