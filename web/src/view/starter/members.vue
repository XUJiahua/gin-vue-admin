<template>
  <PageContainer :notice="notice" title="成员管理">
    <el-alert v-if="error && !dialog" :title="error" type="error" :closable="false" show-icon />
    <el-alert title="成员身份限定租户与数据范围上限；业务操作还需分配角色。Manager 委派单独由离线计划管理。" type="warning" :closable="false" />
    <el-empty v-if="!loading && !enabled" description="成员管理尚未启用。" />
    <el-empty v-else-if="!loading && !tenants.length" description="你没有成员管理权限，请联系管理员。" />
    <section v-else>
      <div class="toolbar">
        <el-button :disabled="!available || (loading)" @click="refresh">重新检查权限</el-button>
        <el-button type="primary" :disabled="!available || (loading || !tenant || !canManage)" @click="open()">添加成员</el-button>
      </div>
      <el-table v-loading="loading" :data="rows" empty-text="该租户还没有成员">
        <el-table-column prop="subject" label="账号标识" min-width="330" />
        <el-table-column label="读取范围" min-width="120"><template #default="{ row }">{{ scopeLabels[row.readScope] }}</template></el-table-column>
        <el-table-column label="写入范围" min-width="120"><template #default="{ row }">{{ scopeLabels[row.writeScope] }}</template></el-table-column>
        <el-table-column label="状态" min-width="100"><template #default="{ row }">{{ revoked(row) ? '已撤销' : '有效' }}</template></el-table-column>
        <el-table-column label="操作" width="160">
          <template #default="{ row }">
            <el-button link :disabled="!available || (loading || !canManage)" @click="open(row)">编辑</el-button>
            <el-button link type="danger" :disabled="!available || (loading || revoked(row) || !canManage)" @click="open(row, true)">撤销</el-button>
          </template>
        </el-table-column>
      </el-table>
      <div class="toolbar">
        <el-button :disabled="!available || (loading || offset === 0)" @click="page(-20)">上一页</el-button>
        <el-button :disabled="!available || (loading || rows.length < 20 || offset >= 100000)" @click="page(20)">下一页</el-button>
      </div>
    </section>
    <el-dialog v-model="dialog" :title="revoking ? '撤销成员权限' : editing ? '编辑成员' : '添加成员'" :close-on-click-modal="false" :show-close="!loading">
      <el-alert v-if="error && dialog" :title="error" type="error" :closable="false" />
      <el-form :inert="!available" label-width="100px" @submit.prevent="save">
        <el-form-item label="账号标识">
          <el-input v-model="subject" aria-label="账号标识" placeholder="gva:用户UUID" :maxlength="40" :disabled="!available || (loading || !!editing)" />
        </el-form-item>
        <p v-if="!editing" class="hint">请输入已有账号的标识；可由本人或可信管理员提供。此处不会创建账号。</p>
        <template v-if="!revoking">
          <el-form-item label="启用成员" :for="`${formPrefix}-enabled`"><input :id="`${formPrefix}-enabled`" v-model="memberEnabled" type="checkbox" role="switch" aria-label="启用成员" :disabled="!available || loading"></el-form-item>
          <el-form-item label="读取范围">
            <el-select v-model="readScope" aria-label="读取范围" :disabled="!available || (loading)"><el-option v-for="(label, value) in scopeLabels" :key="value" :value="value" :label="label" /></el-select>
          </el-form-item>
          <el-form-item label="写入范围">
            <el-select v-model="writeScope" aria-label="写入范围" :disabled="!available || (loading)"><el-option v-for="(label, value) in scopeLabels" :key="value" :value="value" :label="label" /></el-select>
          </el-form-item>
        </template>
        <p v-else>停用后该账号无法访问此租户；重新启用不会复活旧角色绑定，需重新审批分配。</p>
        <label :for="`${formPrefix}-ack`"><input :id="`${formPrefix}-ack`" v-model="ack" type="checkbox" :disabled="!available || loading">我确认本次变更影响该租户所有业务模块</label>
        <div class="toolbar">
          <el-button :disabled="!available || (loading)" @click="dialog = false">取消</el-button>
          <el-button :type="revoking ? 'danger' : 'primary'" native-type="submit" :disabled="!available || (loading || !ack || !subject.trim())">{{ revoking ? '确认撤销' : '保存' }}</el-button>
        </div>
      </el-form>
    </el-dialog>
  </PageContainer>
</template>

<script setup>
import { actionScope } from '@/starter/permissions'
import PageContainer from '@/components/starter/PageContainer.vue'
import { usePageContext, useDirty, usePageLoader, errorText } from '@/starter/page'
const { tenant, capabilities, available } = usePageContext()
const tenants = computed(() => capabilities.value.managedTenants || [])

import { computed, onMounted, ref, useId } from 'vue'
const formPrefix = useId()
import { listMembers, createMember, updateMember, revokeMember } from '@/api/starter/members'

const scopeLabels = { none: '无权', own: '本人数据', tenant: '本租户数据' }
const notice = ref('')
const rows = ref([]), offset = ref(0)
const enabled = computed(() => capabilities.value.memberManagement), loading = ref(false), error = ref(''), dialog = ref(false)
const memberEnabled = ref(true)
const canManage = computed(() => actionScope('members', 'manage') !== 'none')
const subject = ref(''), readScope = ref('own'), writeScope = ref('none'), ack = ref(false)
const editing = ref(null), revoking = ref(false)
useDirty(() => dialog.value && (subject.value !== (editing.value?.subject || '') || readScope.value !== (editing.value?.readScope || 'own') || writeScope.value !== (editing.value?.writeScope || 'none') || memberEnabled.value !== (editing.value?.enabled ?? true) || ack.value))
let targetTenant = '', requestId = 0
const revoked = (row) => !row.enabled
function handleError(err) {
  error.value = errorText(err)
}
async function load() {
  const current = ++requestId
  if (!available.value || !tenant.value) return
  loading.value = true
  error.value = ''
  try {
    const result = await listMembers(tenant.value, offset.value)
    if (current === requestId) rows.value = result.data || []
  } catch (err) { if (current === requestId) handleError(err) }
  finally { if (current === requestId) loading.value = false }
}
async function refresh() { await load() }
function page(delta) { offset.value += delta; return load() }
function open(row = null, revoke = false) {
  editing.value = row ? { ...row } : null
  revoking.value = revoke
  targetTenant = tenant.value
  subject.value = row?.subject || ''
  readScope.value = row?.readScope || 'own'
  writeScope.value = row?.writeScope || 'none'
  memberEnabled.value = row?.enabled ?? true
  ack.value = false
  error.value = ''
  dialog.value = true
}
async function save() {
  notice.value = ''
  if (!ack.value || loading.value) return
  const target = targetTenant, row = editing.value
  const values = { enabled: memberEnabled.value, readScope: readScope.value, writeScope: writeScope.value, ackSharedPolicy: ack.value }
  loading.value = true
  error.value = ''
  try {
    if (revoking.value) await revokeMember(target, row, ack.value)
    else if (row) await updateMember(target, row, values)
    else await createMember(target, subject.value.trim(), values)
    notice.value = '成员授权已保存。'
    dialog.value = false
    if (tenant.value === target) await load()
  } catch (err) {
    handleError(err)
  } finally { loading.value = false }
}
usePageLoader(load)
onMounted(refresh)
</script>

<style scoped>

header { margin-bottom: 20px; }
.toolbar { display: flex; gap: 12px; align-items: center; margin: 20px 0; }
.el-select { width: 220px; }
.hint { margin-bottom: 16px; color: #606266; }
</style>
