<template>
  <div>
    <div class="w-full h-screen bg-gray-50 flex items-center justify-center">
      <div class="flex flex-col items-center text-2xl gap-4">
        <img class="w-1/3" src="../../assets/404.png" />
        <p class="text-lg">页面被神秘力量吸走了</p>
        <p class="text-lg">
          请检查地址，或返回工作台选择可访问的模块。
        </p>
        <p>
          项目地址：<a
            href="https://github.com/flipped-aurora/gin-vue-admin"
            target="_blank"
            class="text-blue-600"
            >https://github.com/flipped-aurora/gin-vue-admin</a
          >
        </p>
        <el-button @click="toDashboard">返回首页</el-button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { useRouter } from 'vue-router'
const router = useRouter()
const toDashboard = () => router.push('/starter')
</script>
