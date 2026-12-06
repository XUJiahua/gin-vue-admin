<template>
  <nav aria-label="业务导航" :class="{ collapsed }" class="application-nav">
    <router-link :to="{ path: '/starter', query: { tenant } }" @click="emit('navigate')">工作台</router-link>
    <router-link v-for="page in pages" :key="page.name" :aria-label="page.title" :to="{ name: page.name, query: { tenant } }" @click="emit('navigate')">
      <el-icon aria-hidden="true"><component :is="page.icon" /></el-icon><span>{{ page.title }}</span>
    </router-link>
  </nav>
</template>
<script setup>
defineProps({ pages: { type: Array, required: true }, collapsed: { type: Boolean, default: false }, tenant: { type: String, default: '' } })
const emit = defineEmits(['navigate'])
</script>
<style scoped>
.application-nav { display: grid; gap: .25rem; padding: .5rem; }
a { display: flex; align-items: center; gap: .75rem; padding: .9rem; color: inherit; text-decoration: none; border-inline-start: 3px solid transparent; border-radius: var(--el-border-radius-base); }
a[aria-current="page"] { border-inline-start-color: var(--el-color-primary); background: var(--el-color-primary-light-9); font-weight: 600; }
.collapsed a span { display: none; }
</style>
