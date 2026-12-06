<template>
  <section><h1>工作台</h1><p>当前租户：{{ application.tenant || '尚无可用租户' }}</p>
    <el-empty v-if="!available.length" description="当前租户尚无可用业务，请联系管理员。" />
    <div class="starter-home-links"><el-card v-for="page in available" :key="page.name"><router-link :to="{ name: page.name, query: { tenant: application.tenant } }">{{ page.title }}</router-link></el-card></div>
  </section>
</template>
<script setup>
import { computed } from 'vue'
import { pages } from '@/starter/modules'
import { application } from '@/starter/context'
import { canEnter } from '@/starter/modules/registry'
const available = computed(() => pages.filter((p) => canEnter(p, application.context, application.tenant)))
</script>
<style scoped>.starter-home-links { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 220px), 1fr)); gap: 1rem; margin-block: 1rem; }</style>
