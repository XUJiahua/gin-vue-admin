<template>
  <main class="starter-attachments">
    <header><h1>业务附件</h1><p>文件仅在授权后下载，不提供公开链接或在线预览。单文件上限 5 MiB。</p><router-link to="/starter/projects">返回项目管理</router-link></header>
    <el-alert v-if="error && !dialog" :title="error" type="error" :closable="false" />
    <el-empty v-if="!loading && !enabled" description="业务附件尚未启用。" />
    <el-empty v-else-if="!loading && !memberships.length" description="你还没有附件访问权限，请联系管理员。" />
    <section v-else>
      <div class="toolbar">
        <el-select v-model="tenant" aria-label="附件租户" :disabled="loading" @change="switchTenant"><el-option v-for="item in memberships" :key="item.tenantId" :label="item.tenantId" :value="item.tenantId" /></el-select>
        <el-button :disabled="loading" @click="refresh">刷新权限</el-button>
      </div>
      <div class="toolbar">
        <input ref="fileInput" type="file" aria-label="选择附件" :disabled="loading || !canUpload" @change="pickFile">
        <el-button type="primary" :disabled="loading || !canUpload || !file" @click="upload">上传附件</el-button>
      </div>
      <el-alert v-if="!canRead" title="当前授权不允许读取附件列表。" type="info" :closable="false" />
      <el-table v-else v-loading="loading" :data="rows" empty-text="暂无可访问的附件">
        <el-table-column prop="name" label="文件名称" min-width="240" />
        <el-table-column label="大小" width="130"><template #default="{ row }">{{ row.sizeBytes }} bytes</template></el-table-column>
        <el-table-column prop="createdAt" label="创建时间" min-width="220" />
        <el-table-column label="操作" width="240">
          <template #default="{ row }">
            <el-button link :disabled="loading" @click="download(row)">下载</el-button>
            <el-button link :disabled="loading || !canWrite(row)" @click="edit(row)">重命名</el-button>
            <el-button link type="danger" :disabled="loading || !canWrite(row)" @click="remove(row)">撤销</el-button>
          </template>
        </el-table-column>
      </el-table>
      <div class="toolbar" v-if="canRead">
        <el-button :disabled="loading || offset === 0" @click="page(-20)">上一页</el-button>
        <el-button :disabled="loading || rows.length < 20 || offset >= 100000" @click="page(20)">下一页</el-button>
      </div>
    </section>
    <el-dialog v-model="dialog" title="重命名附件" :close-on-click-modal="false" :show-close="!loading">
      <el-alert v-if="error && dialog" :title="error" type="error" :closable="false" />
      <el-form @submit.prevent="saveName">
        <el-form-item label="文件名称"><el-input v-model="name" aria-label="文件名称" :maxlength="200" :disabled="loading" /></el-form-item>
        <el-button :disabled="loading" @click="dialog = false">取消</el-button>
        <el-button type="primary" native-type="submit" :disabled="loading || !name.trim()">保存</el-button>
      </el-form>
    </el-dialog>
  </main>
</template>
<script setup>
import { computed, onMounted, ref } from 'vue'
import { ElMessageBox, ElMessage } from 'element-plus'
import { getMemberCapabilities } from '@/api/starter/members'
import { getMemberships } from '@/api/starter/projects'
import { listAttachments, uploadAttachment, downloadAttachment, renameAttachment, deleteAttachment } from '@/api/starter/attachments'
const memberships = ref([]), subject = ref(''), tenant = ref(''), rows = ref([]), enabled = ref(false)
const loading = ref(false), error = ref(''), offset = ref(0), dialog = ref(false), name = ref(''), file = ref(null), fileInput = ref(null)
let editing = null, targetTenant = '', requestId = 0
const member = computed(() => memberships.value.find((m) => m.tenantId === tenant.value))
const canRead = computed(() => ['own', 'tenant'].includes(member.value?.readScope))
const canUpload = computed(() => ['own', 'tenant'].includes(member.value?.writeScope))
const canWrite = (row) => member.value?.writeScope === 'tenant' || (member.value?.writeScope === 'own' && row.ownerId === subject.value)
const errorText = (err) => err.response?.data?.msg || err.message || '请求失败，请重试'
function clearFile() { file.value = null; if (fileInput.value) fileInput.value.value = '' }
function pickFile(event) {
  error.value = ''
  const selected = event.target.files?.[0]
  if (!selected || selected.size === 0 || selected.size > 5 * 1024 * 1024) { clearFile(); error.value = '请选择 1 byte–5 MiB 的文件。'; return }
  file.value = selected
}
async function load() {
  const current = ++requestId
  rows.value = []
  if (!tenant.value || !canRead.value) return
  loading.value = true
  error.value = ''
  try { const response = await listAttachments(tenant.value, offset.value); if (current === requestId) rows.value = response.data || [] }
  catch (err) { if (current === requestId) error.value = errorText(err) }
  finally { if (current === requestId) loading.value = false }
}
async function refresh() {
  loading.value = true; dialog.value = false; error.value = ''; rows.value = []; clearFile()
  try {
    const [me, capabilities] = await Promise.all([getMemberships(), getMemberCapabilities()])
    subject.value = me.data.principal.subject
    memberships.value = me.data.memberships.filter((m) => ['own', 'tenant'].includes(m.readScope) || ['own', 'tenant'].includes(m.writeScope))
    enabled.value = capabilities.data.attachments
    if (!memberships.value.some((m) => m.tenantId === tenant.value)) tenant.value = memberships.value[0]?.tenantId || ''
    offset.value = 0
    if (enabled.value) await load()
  } catch (err) { error.value = errorText(err); memberships.value = [] }
  finally { loading.value = false }
}
function switchTenant() { dialog.value = false; clearFile(); offset.value = 0; return load() }
function page(delta) { offset.value += delta; return load() }
async function mutate(run, target) {
  loading.value = true; error.value = ''
  try { await run(); dialog.value = false; clearFile(); if (tenant.value === target) await load() }
  catch (err) {
    if (err.response?.status === 409) { dialog.value = false; if (tenant.value === target) await load(); error.value = '附件已变化，请刷新后重新操作。' }
    else error.value = errorText(err)
  } finally { loading.value = false }
}
async function upload() {
  const target = tenant.value, selected = file.value
  if (!selected) return
  await mutate(() => uploadAttachment(target, selected), target)
  if (!error.value) ElMessage.success('附件已上传')
}
function edit(row) { editing = { ...row }; targetTenant = tenant.value; name.value = row.name; error.value = ''; dialog.value = true }
async function saveName() { const row = editing, target = targetTenant, value = name.value.trim(); await mutate(() => renameAttachment(target, row, value), target) }
async function remove(row) {
  const target = tenant.value
  try { await ElMessageBox.confirm(`确认撤销附件“${row.name}”？内容将被删除。`, '撤销附件'); await mutate(() => deleteAttachment(target, row), target) }
  catch (err) { if (err !== 'cancel' && err !== 'close') error.value = errorText(err) }
}
async function download(row) {
  const target = tenant.value
  loading.value = true; error.value = ''
  try {
    const response = await downloadAttachment(target, row)
    const url = URL.createObjectURL(response.data)
    const link = document.createElement('a'); link.href = url; link.download = row.name; link.click()
    setTimeout(() => URL.revokeObjectURL(url), 1000)
  } catch (err) {
    if (err.response?.data instanceof Blob) {
      try { error.value = JSON.parse(await err.response.data.text()).msg || '下载失败' }
      catch { error.value = '下载失败，请刷新权限后重试。' }
    } else error.value = errorText(err)
  } finally { loading.value = false }
}
onMounted(refresh)
</script>
<style scoped>
.starter-attachments { max-width: 1200px; margin: 32px auto; padding: 24px; }
header { margin-bottom: 20px; }
h1 { font-size: 28px; margin-bottom: 8px; }
.toolbar { display: flex; gap: 12px; align-items: center; margin: 20px 0; }
.el-select { width: 220px; }
</style>
