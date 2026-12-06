<template>
  <nav v-if="items.length" aria-label="已打开页面" class="application-tabs bg-white dark:bg-slate-900">
    <div v-for="item in items" :key="item.fullPath" class="application-tab">
      <router-link :to="item.fullPath">{{ item.title }}</router-link>
      <el-button link :aria-label="`关闭${item.title}`" @click="emit('close', item)">×</el-button>
    </div>
  </nav>
</template>
<script setup>
defineProps({ items: { type: Array, required: true } })
const emit = defineEmits(['close'])
</script>
<style scoped>
.application-tabs { display: flex; gap: .5rem; overflow-x: auto; flex-shrink: 0; padding: .5rem; border-bottom: 1px solid var(--el-border-color-light); }
.application-tab { display: flex; align-items: center; gap: .5rem; flex-shrink: 0; padding-inline: .5rem; border: 1px solid var(--el-border-color); border-radius: var(--el-border-radius-base); }
a { color: inherit; text-decoration: none; padding: .25rem; }
a[aria-current="page"] { font-weight: 700; text-decoration: underline; text-underline-offset: .3rem; }
</style>
