<template>
  <PageContainer :notice="notice" title="项目管理">
    <el-alert v-if="error" :title="error" type="error" :closable="false" show-icon />
    <el-empty v-if="!loading && !memberships.length" description="你还没有租户访问权限，请联系管理员。" />
    <section v-else>
      <div class="toolbar">
        <el-button :disabled="!available || (!tenant || loading)" @click="load">刷新</el-button>
        <el-button type="primary" :disabled="!available || (!canCreate || loading)" @click="create">新建项目</el-button>
      </div>
      <el-table v-loading="loading" :data="rows" empty-text="暂无可访问的项目">
        <el-table-column prop="title" label="项目名称" min-width="200" />
        <el-table-column prop="updatedAt" label="更新时间" min-width="220" />
        <el-table-column label="完整标识" min-width="220"><template #default="{ row }"><EntityId :value="row.id" /></template></el-table-column>
        <el-table-column label="操作" width="180">
          <template #default="{ row }">
            <el-button link type="primary" :disabled="!available || (!canWrite(row) || loading)" @click="edit(row)">编辑</el-button>
            <el-button link type="danger" :disabled="!available || (!canWrite(row) || loading)" @click="remove(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
      <div class="toolbar">
        <el-button :disabled="!available || (offset === 0 || loading)" @click="page(-20)">上一页</el-button>
        <span>第 {{ offset / 20 + 1 }} 页</span>
        <el-button :disabled="!available || (rows.length < 20 || loading || offset >= 100000)" @click="page(20)">下一页</el-button>
      </div>
    </section>
    <el-dialog v-model="dialog" :title="editing ? '编辑项目' : '新建项目'" :close-on-click-modal="false">
      <el-alert v-if="error" :title="error" type="error" :closable="false" />
      <el-form :inert="!available" @submit.prevent="save"><el-form-item label="项目名称"><el-input v-model="title" aria-label="项目名称" :maxlength="200" /></el-form-item>
        <el-button @click="dialog = false">取消</el-button><el-button native-type="submit" type="primary" :disabled="!available || (loading || !title.trim())">确定</el-button>
      </el-form>
    </el-dialog>
  </PageContainer>
</template>

<script setup>
import EntityId from '@/components/starter/EntityId.vue'
import PageContainer from '@/components/starter/PageContainer.vue'
import { usePageContext, useDirty, usePageLoader, errorText } from '@/starter/page'
const { memberships, principal, tenant, available } = usePageContext()
const subject = principal

import { computed, onMounted, ref } from 'vue'
import { ElMessageBox } from 'element-plus'
import { createProject, deleteProject, listProjects, updateProject } from '@/api/starter/projects'
const notice = ref('')
const rows = ref([]), dialog = ref(false), title = ref(''), editing = ref(null)
useDirty(() => dialog.value && title.value !== (editing.value?.title || ''))
const offset = ref(0)
const loading = ref(false)
const error = ref('')
let requestId = 0
const membership = computed(() => memberships.value.find((item) => item.tenantId === tenant.value))
const canCreate = computed(() => ['own', 'tenant'].includes(membership.value?.writeScope))
const canWrite = (row) => membership.value?.writeScope === 'tenant' ||
  (membership.value?.writeScope === 'own' && row.ownerId === subject.value)

async function load() {
  const current = ++requestId
  if (!available.value || !tenant.value || !['own', 'tenant'].includes(membership.value?.readScope)) return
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
function page(delta) { offset.value += delta; return load() }
async function mutate(operation, targetTenant) {
  notice.value = ''
  loading.value = true
  error.value = ''
  try {
    const result = await operation()
    notice.value = '操作成功。' + (result?.data?.id ? ' 标识：' + result.data.id : '')
    dialog.value = false
    if (tenant.value === targetTenant) await load()
  } catch (err) { error.value = errorText(err) }
  finally { loading.value = false }
}
function create() { editing.value = null; title.value = ''; error.value = ''; dialog.value = true }
function edit(row) { editing.value = row; title.value = row.title; error.value = ''; dialog.value = true }
async function save() {
  notice.value = ''
  const target = tenant.value, row = editing.value, value = title.value.trim()
  if (!value || [...value].length > 200) return
  await mutate(() => row ? updateProject(target, row, value) : createProject(target, value), target)
}
async function remove(row) {
  const target = tenant.value
  try {
    await ElMessageBox.confirm(`确认删除项目“${row.title}”？`, '删除项目', { type: 'warning' })
    await mutate(() => deleteProject(target, row), target)
  } catch (err) { if (err !== 'cancel' && err !== 'close') error.value = errorText(err) }
}
usePageLoader(load)
onMounted(load)

</script>

<style scoped>

header { margin-bottom: 24px; }
p { margin-bottom: 12px; color: #606266; }
.toolbar { display: flex; align-items: center; gap: 12px; margin: 20px 0; }
.el-select { width: 220px; }
</style>
