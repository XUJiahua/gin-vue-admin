<template>
  <main class="starter-projects">
    <header>
      <h1>项目管理</h1>
      <p>选择租户，管理你有权限访问的项目。</p>
      <router-link to="/">返回工作台</router-link>
      <router-link v-if="canUseCustomers" to="/starter/customers">客户管理</router-link>
      <router-link v-if="canUseAttachments" to="/starter/attachments">业务附件</router-link>
      <router-link v-if="canManageMembers" to="/starter/members">成员管理</router-link>
      <el-button link @click="signOut">退出登录</el-button>
    </header>
    <el-alert v-if="error" :title="error" type="error" :closable="false" show-icon />
    <el-empty v-if="!loading && !memberships.length" description="你还没有租户访问权限，请联系管理员。" />
    <section v-else>
      <div class="toolbar">
        <el-select v-model="tenant" aria-label="当前租户" placeholder="选择租户" @change="switchTenant">
          <el-option v-for="item in memberships" :key="item.tenantId" :label="item.tenantId" :value="item.tenantId" />
        </el-select>
        <el-button :disabled="!tenant || loading" @click="load">刷新</el-button>
        <el-button type="primary" :disabled="!canCreate || loading" @click="create">新建项目</el-button>
      </div>
      <el-table v-loading="loading" :data="rows" empty-text="暂无可访问的项目">
        <el-table-column prop="title" label="项目名称" min-width="200" />
        <el-table-column prop="updatedAt" label="更新时间" min-width="220" />
        <el-table-column label="操作" width="180">
          <template #default="{ row }">
            <el-button link type="primary" :disabled="!canWrite(row) || loading" @click="edit(row)">编辑</el-button>
            <el-button link type="danger" :disabled="!canWrite(row) || loading" @click="remove(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
      <div class="toolbar">
        <el-button :disabled="offset === 0 || loading" @click="page(-20)">上一页</el-button>
        <span>第 {{ offset / 20 + 1 }} 页</span>
        <el-button :disabled="rows.length < 20 || loading || offset >= 100000" @click="page(20)">下一页</el-button>
      </div>
    </section>
  </main>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { ElMessageBox } from 'element-plus'
import { useRouter } from 'vue-router'
import { useUserStore } from '@/pinia/modules/user'
import { getMemberCapabilities } from '@/api/starter/members'
import { endStarterSession } from '@/api/starter/auth'
import { createProject, deleteProject, getMemberships, listProjects, updateProject } from '@/api/starter/projects'

const router = useRouter()
const userStore = useUserStore()
async function signOut() {
  try {
    await endStarterSession()
    await userStore.ClearStorage()
    await router.replace({ name: 'Login' })
  } catch (err) { error.value = errorText(err) }
}
const canUseCustomers = ref(false)
const canUseAttachments = ref(false)
const canManageMembers = ref(false)
const memberships = ref([])
const subject = ref('')
const tenant = ref('')
const rows = ref([])
const offset = ref(0)
const loading = ref(false)
const error = ref('')
let requestId = 0
const membership = computed(() => memberships.value.find((item) => item.tenantId === tenant.value))
const canCreate = computed(() => ['own', 'tenant'].includes(membership.value?.writeScope))
const canWrite = (row) => membership.value?.writeScope === 'tenant' ||
  (membership.value?.writeScope === 'own' && row.ownerId === subject.value)
const errorText = (err) => err.response?.data?.msg || err.message || '请求失败，请重试'

async function load() {
  const current = ++requestId
  rows.value = []
  if (!tenant.value) return
  loading.value = true
  error.value = ''
  try {
    const result = await listProjects(tenant.value, offset.value)
    if (current === requestId) rows.value = result.data || []
  } catch (err) {
    if (current === requestId) error.value = errorText(err)
  } finally {
    if (current === requestId) loading.value = false
  }
}
function switchTenant() { offset.value = 0; return load() }
function page(delta) { offset.value += delta; return load() }
async function mutate(operation, targetTenant) {
  loading.value = true
  error.value = ''
  try {
    await operation()
    if (tenant.value === targetTenant) await load()
  } catch (err) { error.value = errorText(err) }
  finally { loading.value = false }
}
async function promptTitle(initial = '') {
  const { value } = await ElMessageBox.prompt('请输入项目名称', '项目', {
    inputValue: initial,
    inputValidator: (value) => (value?.trim().length > 0 && [...value.trim()].length <= 200) || '请输入 1–200 个字符'
  })
  return value.trim()
}
async function create() {
  const target = tenant.value
  try { const title = await promptTitle(); await mutate(() => createProject(target, title), target) }
  catch (err) { if (err !== 'cancel' && err !== 'close') error.value = errorText(err) }
}
async function edit(row) {
  const target = tenant.value
  try { const title = await promptTitle(row.title); await mutate(() => updateProject(target, row, title), target) }
  catch (err) { if (err !== 'cancel' && err !== 'close') error.value = errorText(err) }
}
async function remove(row) {
  const target = tenant.value
  try {
    await ElMessageBox.confirm(`确认删除项目“${row.title}”？`, '删除项目', { type: 'warning' })
    await mutate(() => deleteProject(target, row), target)
  } catch (err) { if (err !== 'cancel' && err !== 'close') error.value = errorText(err) }
}
onMounted(async () => {
  loading.value = true
  try {
    const result = await getMemberships()
    memberships.value = result.data.memberships
    subject.value = result.data.principal.subject
    tenant.value = memberships.value[0]?.tenantId || ''
    await load()
    try {
      const capabilities = await getMemberCapabilities()
      canManageMembers.value = capabilities.data.memberManagement && capabilities.data.managedTenants.length > 0
      canUseCustomers.value = capabilities.data.customers && result.data.memberships.some((m) => ['own', 'tenant'].includes(m.readScope) || ['own', 'tenant'].includes(m.writeScope))
      canUseAttachments.value = capabilities.data.attachments && memberships.value.some((m) => [m.readScope, m.writeScope].some((scope) => ['own', 'tenant'].includes(scope)))
    } catch { canManageMembers.value = false }
  } catch (err) { error.value = errorText(err) }
  finally { loading.value = false }
})
</script>

<style scoped>
.starter-projects { max-width: 1100px; margin: 32px auto; padding: 24px; }
header { margin-bottom: 24px; }
h1 { font-size: 28px; margin-bottom: 8px; }
p { margin-bottom: 12px; color: #606266; }
.toolbar { display: flex; align-items: center; gap: 12px; margin: 20px 0; }
.el-select { width: 220px; }
</style>
