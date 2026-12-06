<template>
  <div id="userLayout" class="w-full h-full relative">
    <div
      class="rounded-lg flex items-center justify-evenly w-full h-full md:w-screen md:h-screen md:bg-[#194bfb] bg-white"
    >
      <div class="md:w-3/5 w-10/12 h-full flex items-center justify-evenly">
        <div
          class="oblique h-[130%] w-3/5 bg-white dark:bg-slate-900 transform -rotate-12 absolute -ml-52"
        />
        <!-- 分割斜块 -->
        <div
          class="z-[999] pt-12 pb-10 md:w-96 w-full rounded-lg flex flex-col justify-between box-border"
        >
          <div>
            <div class="flex items-center justify-center">
              <Logo :size="6" />
            </div>
            <div class="mb-9">
              <p class="text-center text-4xl font-bold">
                {{ $GIN_VUE_ADMIN.appName }}
              </p>
              <p class="text-center text-sm font-normal text-gray-500 mt-2.5">
                A management platform using Golang and Vue
              </p>
            </div>
            <div v-if="epochs.status === 'auth-unknown' || recoveryBusy" role="alert" class="mb-6">
              <p id="login-auth-recovery-hint" class="mb-3">认证变更结果未知。请先结束先前会话，再重新选择登录方式。</p>
              <el-button native-type="button" :loading="recoveryBusy" :disabled="recoveryBusy" aria-describedby="login-auth-recovery-hint" @click="retryEndSession">重试结束会话</el-button>
            </div>
            <p v-if="recoveryMessage" role="status" class="mb-6">{{ recoveryMessage }}</p>
            <el-form
              ref="loginForm"
              :model="loginFormData"
              :rules="rules"
              :validate-on-rule-change="false"
              @keyup.enter="submitForm"
            >
              <el-form-item prop="username" label="用户名" class="mb-6">
                <el-input
                  v-model="loginFormData.username"
                  size="large"
                  placeholder="请输入用户名"
                  suffix-icon="user"
                />
              </el-form-item>
              <el-form-item prop="password" label="密码" class="mb-6">
                <el-input
                  v-model="loginFormData.password"
                  show-password
                  size="large"
                  type="password"
                  placeholder="请输入密码"
                />
              </el-form-item>
              <el-form-item
                v-if="loginFormData.openCaptcha"
                prop="captcha"
                class="mb-6"
              >
                <div class="flex w-full justify-between">
                  <el-input
                    v-model="loginFormData.captcha"
                    placeholder="请输入验证码"
                    size="large"
                    class="flex-1 mr-5"
                  />
                  <div class="w-1/3 h-11 bg-[#c3d4f2] rounded">
                    <img
                      v-if="picPath"
                      class="w-full h-full"
                      :src="picPath"
                      alt="请输入验证码"
                      @click="loginVerify()"
                    />
                  </div>
                </div>
              </el-form-item>
              <el-form-item class="mb-6">
                <el-button
                  class="shadow shadow-active h-11 w-full"
                  type="primary"
                  size="large"
                  :disabled="loginLocked"
                  @click="submitForm"
                  >登 录</el-button
                >
              </el-form-item>
              <el-form-item v-if="isDev" class="mb-6">
                <el-button
                  class="shadow shadow-active h-11 w-full"
                  type="primary"
                  size="large"
                  @click="checkInit"
                  >前往初始化</el-button
                >
              </el-form-item>
            </el-form>
            <div v-if="starterProviders.length" class="flex flex-col gap-3 mb-4">
              <el-divider>企业统一登录</el-divider>
              <el-button v-for="provider in starterProviders" :key="provider.id" :disabled="loginLocked" @click="startSSO(provider)">
                使用 {{ provider.label }} 登录
              </el-button>
            </div>
          </div>
        </div>
      </div>
      <div class="hidden md:block w-1/2 h-full float-right bg-[#194bfb]">
        <img
          class="h-full"
          src="@/assets/login_right_banner.jpg"
          alt="banner"
        />
      </div>
    </div>

    <BottomInfo class="left-0 right-0 absolute bottom-3 mx-auto w-full z-20">
      <div class="links items-center justify-center gap-2 hidden md:flex">
        <a href="https://www.gin-vue-admin.com/" target="_blank">
          <img src="@/assets/docs.png" class="w-8 h-8" alt="文档" />
        </a>
        <a href="https://support.qq.com/product/371961" target="_blank">
          <img src="@/assets/kefu.png" class="w-8 h-8" alt="客服" />
        </a>
        <a
          href="https://github.com/flipped-aurora/gin-vue-admin"
          target="_blank"
        >
          <img src="@/assets/github.png" class="w-8 h-8" alt="github" />
        </a>
        <a href="https://space.bilibili.com/322210472" target="_blank">
          <img src="@/assets/video.png" class="w-8 h-8" alt="视频站" />
        </a>
      </div>
    </BottomInfo>
  </div>
</template>

<script setup>
  import request from '@/api/starter/client'
  import { epochs, session } from '@/starter/session'
  import { clearContext } from '@/starter/context'
  const captcha = () => request({ url: '/base/captcha', method: 'post', publicRequest: true, sessionOnly: true })
  import { checkDB } from '@/api/initdb'
  import BottomInfo from '@/components/bottomInfo/bottomInfo.vue'
  import { computed, reactive, ref, onMounted } from 'vue'
  import { getStarterProviders, passwordLogin, endStarterSession } from '@/api/starter/auth'
  import { ElMessage } from 'element-plus'
  import { useRouter } from 'vue-router'
  import { useUserStore } from '@/pinia/modules/user'
  import Logo from '@/components/logo/index.vue'
  import { isDev } from '@/utils/env.js'

  defineOptions({
    name: 'Login'
  })

  const router = useRouter()
  const starterProviders = ref([])
  const recoveryBusy = ref(false)
  const recoveryMessage = ref('')
  const loginLocked = computed(() => recoveryBusy.value || ['auth-unknown', 'redirecting'].includes(epochs.status))
  const retryEndSession = async () => {
    if (recoveryBusy.value || epochs.status !== 'auth-unknown') return
    recoveryBusy.value = true
    recoveryMessage.value = ''
    try {
      await session.recoverLogout(endStarterSession)
      clearContext()
      recoveryMessage.value = '已结束先前会话，请重新选择登录方式。'
    } catch (err) { ElMessage.error(err.message) }
    finally { recoveryBusy.value = false }
  }
  onMounted(async () => {
    try { const result = await getStarterProviders(); starterProviders.value = result.data || [] }
    catch { starterProviders.value = [] }
  })
  const startSSO = async (provider) => {
    if (loginLocked.value) return
    recoveryMessage.value = ''
    try {
      await session.authenticate(async ({ logoutConfirmed }) => { await endStarterSession(); logoutConfirmed(); return { external: true } })
      clearContext()
      window.location.assign(provider.loginUrl)
    }
    catch (err) { ElMessage.error(err.message) }
  }
  const captchaRequiredLength = ref(6)
  // 验证函数
  const checkUsername = (rule, value, callback) => {
    if (value.length < 5) {
      return callback(new Error('请输入正确的用户名'))
    } else {
      callback()
    }
  }
  const checkPassword = (rule, value, callback) => {
    if (value.length < 6) {
      return callback(new Error('请输入正确的密码'))
    } else {
      callback()
    }
  }
  const checkCaptcha = (rule, value, callback) => {
    if (!loginFormData.openCaptcha) {
      return callback()
    }
    const sanitizedValue = (value || '').replace(/\s+/g, '')
    if (!sanitizedValue) {
      return callback(new Error('请输入验证码'))
    }
    if (!/^\d+$/.test(sanitizedValue)) {
      return callback(new Error('验证码须为数字'))
    }
    if (sanitizedValue.length < captchaRequiredLength.value) {
      return callback(
        new Error(`请输入至少${captchaRequiredLength.value}位数字验证码`)
      )
    }
    if (sanitizedValue !== value) {
      loginFormData.captcha = sanitizedValue
    }
    callback()
  }

  // Captcha replies belong to the current auth attempt and latest refresh only.
  let captchaSeq = 0
  const loginVerify = async () => {
    const current = ++captchaSeq
    try {
    const ele = await captcha()
    if (current !== captchaSeq) return
    captchaRequiredLength.value = Number(ele.data?.captchaLength) || 0
    picPath.value = ele.data?.picPath
    loginFormData.captchaId = ele.data?.captchaId
    loginFormData.openCaptcha = ele.data?.openCaptcha
    } catch (err) { if (!err.stale && current === captchaSeq) ElMessage.error(err.message || '验证码暂不可用，请重试') }
  }
  loginVerify()

  // 登录相关操作
  const loginForm = ref(null)
  const picPath = ref('')
  const loginFormData = reactive({
    username: 'admin',
    password: '',
    captcha: '',
    captchaId: '',
    openCaptcha: false
  })
  const rules = reactive({
    username: [{ validator: checkUsername, trigger: 'blur' }],
    password: [{ validator: checkPassword, trigger: 'blur' }],
    captcha: [{ validator: checkCaptcha, trigger: 'blur' }]
  })

  const userStore = useUserStore()
  const login = async () => {
    try {
      await passwordLogin(loginFormData)
      clearContext()
      const redirect = router.currentRoute.value.query.redirect
      await router.replace(typeof redirect === 'string' && (redirect === '/starter' || redirect.startsWith('/starter/')) && router.resolve(redirect).name !== 'StarterNotFound' ? redirect : '/starter')
      return true
    } catch (err) { ElMessage.error(err.message); return false }
  }
  const submitForm = () => {
    if (loginLocked.value) return
    recoveryMessage.value = ''
    loginForm.value.validate(async (v) => {
      if (!v) {
        // 未通过前端静态验证
        ElMessage({
          type: 'error',
          message: '请正确填写登录信息',
          showClose: true
        })
        return false
      }

      // 通过验证，请求登陆
      const flag = await login()

      // 登陆失败，刷新验证码
      if (!flag) {
        await loginVerify()
        return false
      }

      // 登陆成功
      return true
    })
  }

  // 跳转初始化
  const checkInit = async () => {
    const res = await checkDB()
    if (res.code === 0) {
      if (res.data?.needInit) {
        userStore.NeedInit()
        await router.push({ name: 'Init' })
      } else {
        ElMessage({
          type: 'info',
          message: '已配置数据库信息，无法初始化'
        })
      }
    }
  }
</script>
