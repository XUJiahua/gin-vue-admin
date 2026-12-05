<template>
  <main class="starter-members">
    <header>
      <h1>成员管理</h1>
      <p>管理被委派租户的业务成员权限。</p>
      <router-link to="/starter/projects">返回项目管理</router-link>
    </header>
    <el-alert v-if="error && !dialog" :title="error" type="error" :closable="false" show-icon />
    <el-alert title="成员授权适用于该租户所有 Starter 业务模块；不授予成员管理或平台管理权限。" type="warning" :closable="false" />
    <el-empty v-if="!loading && !enabled" description="成员管理尚未启用。" />
    <el-empty v-else-if="!loading && !tenants.length" description="你没有成员管理权限，请联系管理员。" />
    <section v-else>
      <div class="toolbar">
        <el-select v-model="tenant" aria-label="管理租户" :disabled="loading" @change="switchTenant">
          <el-option v-for="item in tenants" :key="item" :label="item" :value="item" />
        </el-select>
        <el-button :disabled="loading" @click="refresh">重新检查权限</el-button>
        <el-button type="primary" :disabled="loading || !tenant" @click="open()">添加成员</el-button>
      </div>
      <el-table v-loading="loading" :data="rows" empty-text="该租户还没有成员">
        <el-table-column prop="subject" label="账号标识" min-width="330" />
        <el-table-column label="读取范围" min-width="120"><template #default="{ row }">{{ scopeLabels[row.readScope] }}</template></el-table-column>
        <el-table-column label="写入范围" min-width="120"><template #default="{ row }">{{ scopeLabels[row.writeScope] }}</template></el-table-column>
        <el-table-column label="状态" min-width="100"><template #default="{ row }">{{ revoked(row) ? '已撤销' : '有效' }}</template></el-table-column>
        <el-table-column label="操作" width="160">
          <template #default="{ row }">
            <el-button link :disabled="loading" @click="open(row)">编辑</el-button>
            <el-button link type="danger" :disabled="loading || revoked(row)" @click="open(row, true)">撤销</el-button>
          </template>
        </el-table-column>
      </el-table>
      <div class="toolbar">
        <el-button :disabled="loading || offset === 0" @click="page(-20)">上一页</el-button>
        <el-button :disabled="loading || rows.length < 20 || offset >= 100000" @click="page(20)">下一页</el-button>
      </div>
    </section>
    <el-dialog v-model="dialog" :title="revoking ? '撤销成员权限' : editing ? '编辑成员' : '添加成员'" :close-on-click-modal="false" :show-close="!loading">
      <el-alert v-if="error && dialog" :title="error" type="error" :closable="false" />
      <el-form label-width="100px" @submit.prevent="save">
        <el-form-item label="账号标识">
          <el-input v-model="subject" aria-label="账号标识" placeholder="gva:用户UUID" :maxlength="40" :disabled="loading || !!editing" />
        </el-form-item>
        <p v-if="!editing" class="hint">请输入已有账号的标识；可由本人或可信管理员提供。此处不会创建账号。</p>
        <template v-if="!revoking">
          <el-form-item label="读取范围">
            <el-select v-model="readScope" aria-label="读取范围" :disabled="loading"><el-option v-for="(label, value) in scopeLabels" :key="value" :value="value" :label="label" /></el-select>
          </el-form-item>
          <el-form-item label="写入范围">
            <el-select v-model="writeScope" aria-label="写入范围" :disabled="loading"><el-option v-for="(label, value) in scopeLabels" :key="value" :value="value" :label="label" /></el-select>
          </el-form-item>
        </template>
        <p v-else>撤销后该账号无法访问此租户的业务数据。记录会保留，可通过编辑重新授权。</p>
        <el-checkbox v-model="ack" :disabled="loading" @keydown.enter.prevent>我确认本次变更影响该租户所有业务模块</el-checkbox>
        <div class="toolbar">
          <el-button :disabled="loading" @click="dialog = false">取消</el-button>
          <el-button :type="revoking ? 'danger' : 'primary'" native-type="submit" :disabled="loading || !ack || !subject.trim()">{{ revoking ? '确认撤销' : '保存' }}</el-button>
        </div>
      </el-form>
    </el-dialog>
  </main>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { getMemberCapabilities, listMembers, createMember, updateMember, revokeMember } from '@/api/starter/members'

const scopeLabels = { none: '无权', own: '本人数据', tenant: '本租户数据' }
const tenants = ref([]), tenant = ref(''), rows = ref([]), offset = ref(0)
const enabled = ref(false), loading = ref(false), error = ref(''), dialog = ref(false)
const subject = ref(''), readScope = ref('own'), writeScope = ref('none'), ack = ref(false)
const editing = ref(null), revoking = ref(false)
let targetTenant = '', requestId = 0
const revoked = (row) => row.readScope === 'none' && row.writeScope === 'none'
const errorText = (err) => err.response?.data?.msg || err.message || '请求失败，请重试'
function handleError(err) {
  error.value = errorText(err)
  if (err.response?.status === 403) { rows.value = []; tenants.value = []; dialog.value = false }
}
async function load() {
  const current = ++requestId
  rows.value = []
  if (!tenant.value) return
  loading.value = true
  error.value = ''
  try {
    const result = await listMembers(tenant.value, offset.value)
    if (current === requestId) rows.value = result.data || []
  } catch (err) { if (current === requestId) handleError(err) }
  finally { if (current === requestId) loading.value = false }
}
async function refresh() {
  loading.value = true
  dialog.value = false
  rows.value = []
  error.value = ''
  try {
    const result = await getMemberCapabilities()
    enabled.value = result.data.memberManagement
    tenants.value = result.data.managedTenants || []
    if (!tenants.value.includes(tenant.value)) tenant.value = tenants.value[0] || ''
    offset.value = 0
    if (tenant.value) await load()
  } catch (err) { handleError(err); tenants.value = [] }
  finally { loading.value = false }
}
function switchTenant() { dialog.value = false; offset.value = 0; return load() }
function page(delta) { offset.value += delta; return load() }
function open(row = null, revoke = false) {
  editing.value = row ? { ...row } : null
  revoking.value = revoke
  targetTenant = tenant.value
  subject.value = row?.subject || ''
  readScope.value = row?.readScope || 'own'
  writeScope.value = row?.writeScope || 'none'
  ack.value = false
  error.value = ''
  dialog.value = true
}
async function save() {
  if (!ack.value || loading.value) return
  const target = targetTenant, row = editing.value
  const values = { readScope: readScope.value, writeScope: writeScope.value, ackSharedPolicy: ack.value }
  loading.value = true
  error.value = ''
  try {
    if (revoking.value) await revokeMember(target, row, ack.value)
    else if (row) await updateMember(target, row, values)
    else await createMember(target, subject.value.trim(), values)
    dialog.value = false
    if (tenant.value === target) await load()
  } catch (err) {
    if (err.response?.status === 409) {
      dialog.value = false
      if (tenant.value === target) await load()
      error.value = '成员已存在或权限已变化，请刷新后重新编辑。'
    } else handleError(err)
  } finally { loading.value = false }
}
onMounted(refresh)
</script>

<style scoped>
.starter-members { max-width: 1200px; margin: 32px auto; padding: 24px; }
header { margin-bottom: 20px; }
h1 { font-size: 28px; margin-bottom: 8px; }
.toolbar { display: flex; gap: 12px; align-items: center; margin: 20px 0; }
.el-select { width: 220px; }
.hint { margin-bottom: 16px; color: #606266; }
</style>
