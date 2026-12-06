<template>
  <LayoutFrame class="application-frame">
    <template #header>
    <a href="#starter-main" :inert="drawer" class="skip-navigation" @click.prevent="focusMain">跳过导航</a>
    <HeaderFrame :inert="drawer" class="application-header">
      <el-button id="application-navigation-trigger" ref="menuButton" aria-controls="application-drawer" class="mobile-menu" aria-label="打开业务导航" :aria-expanded="drawer" @click="drawer = true">导航</el-button>
      <router-link to="/starter" class="application-brand"><Logo /><span>{{ $GIN_VUE_ADMIN.appName }}</span></router-link>
      <el-breadcrumb class="application-breadcrumb"><el-breadcrumb-item :to="{ path: '/starter' }">工作台</el-breadcrumb-item><el-breadcrumb-item v-if="route.name !== 'StarterHome'">{{ route.meta.title }}</el-breadcrumb-item></el-breadcrumb>
      <span v-if="application.context" class="application-user">当前账号：{{ application.context.user?.displayName || application.context.principal.subject }}</span>
      <label class="tenant-label">当前租户<el-select :model-value="application.tenant" aria-label="当前租户" @change="selectTenant"><el-option v-for="tenant in tenantRange()" :key="tenant" :label="tenant" :value="tenant" /></el-select></label>
      <el-button @click="refresh">刷新权限</el-button>
      <el-button aria-label="切换主题" @click="appStore.toggleTheme(!appStore.isDark)">主题</el-button>
      <el-button :disabled="authBusy" @click="logout">退出登录</el-button>
    </HeaderFrame>
    </template>
    <template #aside>
    <aside :inert="drawer" :class="{ collapsed }" class="application-sidebar bg-white dark:bg-slate-900 shadow dark:shadow-gray-700"><ApplicationNav :pages="visiblePages" :tenant="application.tenant" :collapsed="collapsed" /><el-button class="collapse-navigation" :aria-expanded="!collapsed" aria-label="折叠或展开导航" @click="collapsed = !collapsed">{{ collapsed ? '展开' : '折叠' }}</el-button></aside>
    </template>
    <template #tabs><ApplicationTabs :inert="drawer" :items="application.tabs" @close="(tab) => closeApplicationTab(router, tab)" /></template>
    <el-drawer id="application-drawer" v-model="drawer" title="业务导航" direction="ltr" size="85%" class="application-drawer" @closed="restoreNavigationFocus"><ApplicationNav :pages="visiblePages" :tenant="application.tenant" @navigate="drawer = false" /></el-drawer>
    <main :inert="drawer" id="starter-main" ref="main" tabindex="-1" class="application-main">
      <el-alert v-if="application.error || error" :title="error || application.error" type="error" :closable="false" />
      <template v-if="!application.context">
        <h1>工作台</h1><p>{{ application.status === 'loading' ? '正在确认身份与权限…' : '应用暂不可用，请重试或登录。' }}</p>
        <el-button @click="refresh">重试</el-button><router-link to="/login">登录</router-link>
      </template>
      <template v-else-if="blocked"><h1>{{ route.meta.title }}</h1><el-result :title="blocked"><template #extra><router-link to="/starter">返回工作台</router-link></template></el-result></template>
      <div v-else :inert="application.status !== 'ready' || epochs.status !== 'ready' || authBusy"><router-view v-slot="{ Component }"><component :is="Component" :key="epochs.viewEpoch" /></router-view></div>
      <BottomInfo />
    </main>
  </LayoutFrame>
</template>
<script setup>
import { useAppStore } from '@/pinia'
import { computed, onMounted, onUnmounted, nextTick, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import LayoutFrame from './frame.vue'
import HeaderFrame from './header/frame.vue'
import Logo from '@/components/logo/index.vue'
import BottomInfo from '@/components/bottomInfo/bottomInfo.vue'
import ApplicationTabs from './tabs/applicationTabs.vue'
import ApplicationNav from './aside/applicationNav.vue'
import { application, clearContext, refreshContext, tenantRange } from '@/starter/context'
import { pageStatus, requestNavigation, closeApplicationTab, cancelNavigationConfirmation } from '@/starter/navigation'
import { navigationPages } from '@/starter/modules/registry'
import { pages } from '@/starter/modules'
import { epochs, session } from '@/starter/session'
import { endStarterSession } from '@/api/starter/auth'
import { confirmAction } from '@/starter/page'
const appStore = useAppStore()
const route = useRoute(); const router = useRouter()
const collapsed = ref(false)
const drawer = ref(false); const menuButton = ref(); const main = ref(); const error = ref(''); const authBusy = ref(false)
const visiblePages = computed(() => navigationPages(pages, application.context, application.tenant))
const blocked = computed(() => pageStatus(route))
async function restoreNavigationFocus(event) {
  event?.preventDefault()
  drawer.value = false
  await nextTick()
  document.getElementById('application-navigation-trigger')?.focus()
}
const focusMain = () => main.value?.focus()
async function refresh() { try { await refreshContext() } catch { /* Store presents retry. */ } }
const selectTenant = (tenant) => requestNavigation(router, { path: route.path, query: { ...route.query, tenant } })
async function logout() {
  if (application.dirty) { try { await confirmAction('退出将丢失未保存修改。', '退出登录') } catch { return } }
  authBusy.value = true; error.value = ''
  try {
    session.retryAuthentication()
    await session.authenticate(() => endStarterSession())
    clearContext(); await router.replace('/login')
  } catch { error.value = '退出结果未知，已锁定操作，请重试退出。' }
  finally { authBusy.value = false }
}
watch(() => epochs.status, (status) => { if (status === 'expired') { cancelNavigationConfirmation(); clearContext(); router.replace('/login') } })
watch(() => epochs.viewEpoch, cancelNavigationConfirmation)
const beforeUnload = (event) => { if (application.dirty) { event.preventDefault(); event.returnValue = '' } }
onMounted(() => { window.addEventListener('focus', refresh); window.addEventListener('beforeunload', beforeUnload) })
onUnmounted(() => { cancelNavigationConfirmation(); window.removeEventListener('focus', refresh); window.removeEventListener('beforeunload', beforeUnload) })
</script>
<style>
.application-frame { min-height: 100dvh; }
.application-sidebar { width: 240px; flex-shrink: 0; }
.application-sidebar.collapsed { width: 80px; }
.collapse-navigation { margin: .75rem; }
.application-header { display: flex; align-items: center; flex-wrap: wrap; gap: .75rem; padding: .75rem; z-index: 10; }
.application-brand { display: flex; align-items: center; gap: .5rem; font-size: 1.25rem; font-weight: 700; color: inherit; text-decoration: none; }
.application-breadcrumb { flex: 1; }
.application-user { max-inline-size: 15rem; overflow-wrap: anywhere; font-size: .85rem; }
.tenant-label { display: flex; align-items: center; gap: .5rem; }
.tenant-label .el-select { width: 150px; }
.application-main { min-width: 0; padding: 1rem; }
.application-main .starter-projects { max-width: none; margin: 0; padding: 0; }
.application-main .toolbar { flex-wrap: wrap; }
.application-main h1 { font-size: 1.5rem; font-weight: 600; margin-block-end: 1rem; }
.application-main .el-table { max-width: 100%; }
.skip-navigation { position: fixed; top: -100px; z-index: 3000; background: var(--el-bg-color); padding: .75rem; }
.skip-navigation:focus { top: 0; }
.mobile-menu { display: none; }
@media (max-width: 800px) { .application-frame { grid-template-columns: minmax(0, 1fr); } .application-sidebar, .application-breadcrumb { display: none; } .mobile-menu { display: inline-flex; } .application-brand span { font-size: 1rem; } .application-main { padding: .75rem; } }
</style>

<style>.application-drawer { max-inline-size: 280px; }</style>
