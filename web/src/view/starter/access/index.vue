<template>
  <PageContainer title="角色与授权" :notice="notice">
    <p>业务角色决定允许的操作；成员范围仍是数据上限。行政角色与委派范围由离线审阅计划创建，普通业务角色在此管理。</p>
    <p>不能审批自己的新增权限。单管理员需要另一名合格管理员审批；Manager 交接需先离线授新、验证，再撤旧。</p>
    <el-alert v-if="error" :title="error" type="error" :closable="false" />
    <div class="toolbar">
      <label :for="`${prefix}-namespace`">授权作用域</label>
      <select :id="`${prefix}-namespace`" :value="namespace?.namespace.id" :disabled="busy || !available" @change="selectNamespace($event.target.value)">
        <option v-for="entry in namespaces" :key="entry.namespace.id" :value="entry.namespace.id">{{ entry.namespace.kind === 'platform' ? '平台授权' : `租户 ${entry.namespace.tenantId}` }}</option>
      </select>
      <el-button :disabled="busy || !available" @click="reload">刷新授权</el-button>
    </div>
    <template v-if="catalog && namespace">
      <div class="toolbar">
        <el-button :disabled="busy || !available || !canEdit" @click="editRole()">创建业务角色</el-button>
        <label :for="`${prefix}-mode`">管理视图</label>
        <select :id="`${prefix}-mode`" v-model="mode" :disabled="busy || !!editor || !!bindingSet"><option v-if="canReadRoles" value="roles">角色与权限矩阵</option><option v-if="canReadBindings" value="bindings">用户角色分配</option></select>
      </div>
      <template v-if="mode === 'roles'">
        <div class="table-region" role="region" aria-label="角色列表" tabindex="0">
          <table><caption>当前作用域的角色；停用不删除历史绑定。</caption><thead><tr><th scope="col">角色</th><th scope="col">类型</th><th scope="col">状态</th><th scope="col">操作</th></tr></thead>
            <tbody><tr v-for="role in catalog.roles" :key="role.id"><th scope="row">{{ role.name }}</th><td>{{ role.administrative ? '固定行政角色' : '业务角色' }}</td><td>{{ role.enabled ? '启用' : '停用' }}</td><td><el-button link :disabled="busy || !available" @click="editRole(role)">{{ role.administrative || !canEdit ? '查看矩阵' : '编辑矩阵' }}</el-button><el-button v-if="!role.administrative" link type="danger" :disabled="busy || !available || !canEdit" @click="editRole(role, true)">删除</el-button></td></tr></tbody>
          </table>
        </div>
      </template>
      <section v-else aria-label="用户角色分配">
        <form aria-label="查看账号角色绑定" class="toolbar" @submit.prevent="loadBindings">
          <label :for="`${prefix}-subject`">已有账号标识</label><input :id="`${prefix}-subject`" v-model="subject" required maxlength="40" :disabled="busy || !!bindingSet" placeholder="gva:用户UUID">
          <button type="submit" :disabled="busy || !available || !subject.trim() || !!bindingSet">查看当前绑定</button>
        </form>
        <p>可直接查看停用账号的旧绑定以撤销；新增绑定需实时有效账号与成员身份。未改动的其他委派来源绑定会原样保留。</p>
        <div v-if="!bindingSet && canBind" class="toolbar">
          <label :for="`${prefix}-candidate-role`">准备分配的角色</label><select :id="`${prefix}-candidate-role`" v-model="candidateRole" :disabled="busy || !available" @change="findCandidates(0)"><option value="">选择角色</option><option v-for="role in catalog.roles.filter((r) => r.enabled)" :key="role.id" :value="role.id">{{ role.name }}</option></select>
          <label :for="`${prefix}-candidate`">有资格的新持有人</label><select :id="`${prefix}-candidate`" v-model="subject" :disabled="busy || !available"><option value="">选择账号</option><option v-for="user in candidates" :key="user.subject" :value="user.subject">{{ user.displayName }} · {{ user.subject }}</option></select>
          <el-button :disabled="busy || !candidateRole || candidateOffset === 0" @click="findCandidates(candidateOffset - 20)">上一组账号</el-button><el-button :disabled="busy || !candidateRole || candidates.length < 20" @click="findCandidates(candidateOffset + 20)">下一组账号</el-button>
        </div>
        <form aria-label="分配用户角色" v-if="bindingSet" @submit.prevent="reviewBindings">
          <fieldset :disabled="busy || !available || !canBind"><legend>{{ bindingSet.subject }} 的角色</legend>
            <div v-for="role in bindingRoles" :key="role.id" class="binding-row"><label :for="`${prefix}-binding-${role.id}`"><input :id="`${prefix}-binding-${role.id}`" v-model="selectedRoles" type="checkbox" :value="role.id"> {{ role.name }}</label><span>{{ role.administrative ? '行政角色（需精确委派）' : '业务角色' }}{{ bindingState(role.id) }}</span><label v-if="dormant(role.id)" :for="`${prefix}-reauthorize-${role.id}`"><input :id="`${prefix}-reauthorize-${role.id}`" v-model="reauthorizeRoles" type="checkbox" :value="role.id" :disabled="!selectedRoles.includes(role.id)">重新审批 {{ role.name }}</label></div>
          </fieldset>
          <div class="toolbar"><button type="button" :disabled="busy" @click="closeBindings">结束分配</button><button type="submit" :disabled="busy || !available || !canBind">预览绑定变更</button></div>
        </form>
      </section>
      <form aria-label="编辑业务角色" v-if="editor" class="role-editor" @submit.prevent="reviewRole">
        <h2>{{ editor.deleted ? '删除角色' : editor.administrative || !canEdit ? '角色矩阵' : '编辑业务角色' }}</h2>
        <fieldset :disabled="busy || !available || readonlyRole"><legend>角色定义</legend>
          <label :for="`${prefix}-name`">角色名称</label><input :id="`${prefix}-name`" v-model="editor.name" required maxlength="100">
          <label :for="`${prefix}-description`">说明</label><textarea :id="`${prefix}-description`" v-model="editor.description" maxlength="500" />
          <label :for="`${prefix}-enabled`"><input :id="`${prefix}-enabled`" v-model="editor.enabled" type="checkbox" :disabled="editor.deleted">启用角色</label>
        </fieldset>
        <div class="table-region" role="region" aria-label="角色权限矩阵" tabindex="0"><table><caption>每个权限独立设置范围；更新与删除还必须具备读取权限，最终范围取依赖交集。</caption><thead><tr><th scope="col">业务权限</th><th scope="col">允许范围</th></tr></thead><tbody>
          <tr v-for="permission in visiblePermissions" :key="permission.key"><th scope="row"><label :for="`${prefix}-permission-${permission.key}`">{{ permission.key }}</label></th><td><select :id="`${prefix}-permission-${permission.key}`" v-model="permissionValues[permission.key]" :disabled="busy || !available || readonlyRole"><option value="none">无权</option><option v-for="range in permission.ranges" :key="range" :value="range">{{ rangeLabel(range) }}</option></select></td></tr>
        </tbody></table></div>
        <p v-if="editor.administrative">行政定义只读。委派范围：{{ editor.profile?.grants }}；可编辑角色：{{ editor.profile?.canEditRoles ? '是' : '否' }}；可分配角色：{{ editor.profile?.canBindRoles ? '是' : '否' }}。</p>
        <div class="toolbar"><button type="button" :disabled="busy" @click="editor = null; clearPreview()">关闭矩阵</button><button v-if="!readonlyRole" type="submit" :disabled="busy || !available">预览角色变更</button></div>
      </form>
      <section v-if="report" class="change-preview" aria-label="授权变更预览">
        <h2>确认授权影响</h2>
        <p>以下变更会影响现有持有人。服务端将在同一事务重新检查权限、版本、最后管理员与审计；预览不写入授权。</p>
        <p v-if="pending.kind === 'role'">角色 {{ pending.role.name }}：{{ pending.role.deleted ? '删除' : pending.role.enabled ? '启用' : '停用' }}。权限：{{ pending.role.permissions }}。</p>
        <p v-else>账号 {{ pending.bindings.subject }}：{{ bindingChanges.join('；') || '没有变更' }}。</p>
        <div v-if="report.holders?.length" class="table-region" role="region" aria-label="受影响持有人" tabindex="0"><table><caption>包括停用账号或历史 generation 的潜在持有人；编辑角色不复活旧绑定。</caption><thead><tr><th scope="col">账号</th><th scope="col">绑定状态</th><th scope="col">成员代次</th></tr></thead><tbody><tr v-for="holder in report.holders" :key="holder.id"><th scope="row">{{ holder.subject }}</th><td>{{ holder.enabled ? '启用' : '停用' }}</td><td>{{ holder.membershipGeneration }}</td></tr></tbody></table></div>
        <label :for="`${prefix}-confirm`"><input :id="`${prefix}-confirm`" v-model="ack" type="checkbox" :disabled="busy || !available">我已核对完整角色与持有人影响</label>
        <div class="toolbar"><button type="button" :disabled="busy" @click="clearPreview">取消预览</button><button type="button" :disabled="busy || !available || !ack" @click="commit">确认应用授权</button></div>
      </section>
    </template>
  </PageContainer>
</template>

<script setup>
import { computed, onMounted, ref, useId, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import PageContainer from '@/components/starter/PageContainer.vue'
import { useDirty, usePageContext, usePageLoader, errorText } from '@/starter/page'
import { application, refreshContext } from '@/starter/context'
import { requestNavigation } from '@/starter/navigation'
import * as api from '@/api/starter/access'
const route = useRoute(), router = useRouter(), prefix = useId()
const { available, capabilities } = usePageContext()
const namespaces = computed(() => (capabilities.value.namespaces || []).filter((n) => Object.keys(n.actions[`access${n.namespace.kind}`] || {}).length))
const namespace = computed(() => namespaces.value.find((n) => n.namespace.id === route.query.authorization) || namespaces.value.find((n) => n.namespace.tenantId === application.tenant) || namespaces.value[0])
const target = computed(() => namespace.value?.namespace.tenantId || '')
const management = computed(() => namespace.value?.actions[`access${namespace.value.namespace.kind}`] || {})
const canReadRoles = computed(() => !!management.value['roles.read'])
const canEdit = computed(() => !!management.value['roles.write']), canBind = computed(() => !!management.value['bindings.write']), canReadBindings = computed(() => !!management.value['bindings.read'])
const catalog = ref(null), mode = ref(canReadRoles.value ? 'roles' : 'bindings'), busy = ref(false), error = ref(''), notice = ref('')
const editor = ref(null), permissionValues = ref({}), report = ref(null), pending = ref(null), ack = ref(false)
const reauthorizeRoles = ref([])
const subject = ref(''), bindingSet = ref(null), selectedRoles = ref([]), candidates = ref([]), candidateRole = ref(''), candidateOffset = ref(0)
const visiblePermissions = computed(() => (catalog.value?.permissions || []).filter((p) => editor.value?.administrative || !p.key.startsWith('access.')))
const readonlyRole = computed(() => editor.value?.administrative || !canEdit.value)
const bindingRoles = computed(() => {
  const roles = [...(catalog.value?.roles || [])]
  for (const binding of bindingSet.value?.bindings || []) if (!roles.some((r) => r.id === binding.roleId)) roles.push({ id: binding.roleId, name: `角色 ${binding.roleId}` })
  return roles
})
useDirty(() => !!editor.value || !!bindingSet.value || !!report.value)
function clearPreview() { report.value = null; pending.value = null; ack.value = false }
watch([editor, permissionValues, selectedRoles, reauthorizeRoles], clearPreview, { deep: true })
function rangeLabel(scope) { return { own: '本人数据', tenant: '本租户', platform: '平台' }[scope] || '无权' }
function selectNamespace(id) { requestNavigation(router, { path: route.path, query: { ...route.query, authorization: id } }) }
async function run(work, clearNotice = true) {
  if (busy.value || !available.value) return
  busy.value = true; if (clearNotice) { error.value = ''; notice.value = '' }
  try { await work() } catch (err) { error.value = errorText(err) } finally { busy.value = false }
}
async function load() {
  if (!namespace.value) return
  await run(async () => { catalog.value = canReadRoles.value ? (await api.listRoles(target.value)).data : { namespace: namespace.value.namespace, roles: [], permissions: [] } }, false)
}
async function reload() { error.value = ''; await refreshContext(); await load() }
function editRole(role, remove = false) {
  editor.value = role ? { ...role, permissions: { ...role.permissions }, deleted: remove, enabled: remove ? false : role.enabled } : { name: '', description: '', enabled: true, deleted: false, administrative: false, version: 0 }
  permissionValues.value = Object.fromEntries(catalog.value.permissions.map((p) => [p.key, role?.permissions[p.key] || 'none']))
  clearPreview()
}
async function reviewRole() {
  const role = { ...editor.value, permissions: Object.fromEntries(Object.entries(permissionValues.value).filter(([, range]) => range !== 'none')) }
  delete role.profile; delete role.namespace
  await review({ kind: 'role', expectedRevision: catalog.value.namespace.revision, role })
}
async function review(input) {
  clearPreview()
  await run(async () => { const result = await api.preview(target.value, input); report.value = result.data; pending.value = input })
}
async function findCandidates(offset) {
  candidates.value = []; candidateOffset.value = offset
  if (candidateRole.value) await run(async () => { candidates.value = (await api.assignableSubjects(target.value, candidateRole.value, offset)).data })
}
async function loadBindings() {
  await run(async () => {
    bindingSet.value = (await api.listBindings(target.value, subject.value.trim())).data
    reauthorizeRoles.value = []
    selectedRoles.value = bindingSet.value.bindings.filter((b) => b.enabled).map((b) => b.roleId)
    clearPreview()
  })
}
function dormant(id) {
  const binding = bindingSet.value?.bindings.find((b) => b.roleId === id)
  return binding?.enabled && bindingSet.value.membership && binding.membershipGeneration !== bindingSet.value.membership.generation
}
function bindingState(id) {
  const b = bindingSet.value?.bindings.find((row) => row.roleId === id)
  return b ? ` · ${b.enabled ? '启用' : '停用'} · 成员代次 ${b.membershipGeneration}` : ''
}
const bindingChanges = computed(() => bindingRoles.value.flatMap((role) => {
  const before = !!bindingSet.value?.bindings.find((b) => b.roleId === role.id)?.enabled, after = selectedRoles.value.includes(role.id)
  return before === after ? after && reauthorizeRoles.value.includes(role.id) ? [`重新审批 ${role.name}`] : [] : [`${after ? '分配' : '撤销'} ${role.name}`]
}))
async function reviewBindings() {
  const previous = bindingSet.value
  const roleIDs = new Set([...previous.bindings.map((b) => b.roleId), ...selectedRoles.value])
  await review({ kind: 'bindings', expectedRevision: previous.namespace.revision, bindings: { subject: previous.subject, setHash: previous.setHash, items: [...roleIDs].map((roleId) => ({ roleId, enabled: selectedRoles.value.includes(roleId), reauthorize: selectedRoles.value.includes(roleId) && reauthorizeRoles.value.includes(roleId) })) } })
}
function closeBindings() { bindingSet.value = null; selectedRoles.value = []; clearPreview() }
async function commit() {
  if (!ack.value || !report.value) return
  const input = { ...pending.value, previewHash: report.value.previewHash }
  let applied = false
  await run(async () => {
    await api.apply(target.value, input)
    applied = true
    editor.value = null; bindingSet.value = null; clearPreview()
    catalog.value = (await api.listRoles(target.value)).data
    notice.value = '授权已保存。'
  })
  if (applied) await refreshContext().catch(() => {})
}
usePageLoader(load)
onMounted(load)
</script>

<style scoped>
p { margin-block: .75rem; overflow-wrap: anywhere; }
.toolbar, .binding-row { display: flex; flex-wrap: wrap; align-items: center; gap: .75rem; margin-block: 1rem; }
input:not([type=checkbox]), select, textarea, button { border: 1px solid var(--el-border-color); border-radius: .25rem; padding: .5rem; background: var(--el-bg-color); color: var(--el-text-color-primary); max-inline-size: 100%; }
button { cursor: pointer; } button:disabled { cursor: default; opacity: .6; }
input[type=checkbox] { margin-inline-end: .5rem; }
fieldset { display: grid; gap: .75rem; margin-block: 1rem; padding: 1rem; border: 1px solid var(--el-border-color); }
.table-region { overflow: auto; max-block-size: 32rem; margin-block: 1rem; }
table { border-collapse: collapse; inline-size: 100%; }
caption { text-align: start; padding: .75rem; }
th, td { text-align: start; padding: .65rem; border-block-end: 1px solid var(--el-border-color); overflow-wrap: anywhere; }
thead th { position: sticky; inset-block-start: 0; background: var(--el-bg-color); }
th[scope=row] { min-inline-size: 12rem; }
.role-editor, .change-preview { margin-block: 1.5rem; padding: 1rem; border: 1px solid var(--el-border-color); border-radius: .5rem; }
h2 { font-size: 1.2rem; font-weight: 600; }
:focus-visible { outline: 2px solid var(--el-color-primary); outline-offset: 2px; }
</style>
