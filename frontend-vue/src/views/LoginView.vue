<template>
  <div class="card" style="max-width:400px;margin:60px auto">
    <div class="tabs">
      <button :class="{ active: mode === 'login' }" @click="mode = 'login'">登录</button>
      <button :class="{ active: mode === 'register' }" @click="mode = 'register'">注册</button>
    </div>

    <div v-if="mode === 'login'">
      <div class="form-group"><label>用户名</label><input v-model="loginForm.username"></div>
      <div class="form-group"><label>密码</label><input v-model="loginForm.password" type="password"></div>
      <button class="btn btn-primary" @click="handleLogin" style="width:100%">登录</button>
    </div>

    <div v-else>
      <div class="form-group"><label>用户名</label><input v-model="regForm.username"></div>
      <div class="form-group"><label>密码</label><input v-model="regForm.password" type="password"></div>
      <button class="btn btn-primary" @click="handleRegister" style="width:100%">注册</button>
    </div>

    <button class="btn btn-secondary" @click="$router.push('/')" style="width:100%;margin-top:12px">返回首页</button>
  </div>
</template>

<script setup>
import { ref, inject } from 'vue'
import { useRouter } from 'vue-router'
import { login, register } from '../api'

const router = useRouter()
const toast = inject('toast')
const emit = defineEmits(['login'])

const mode = ref('login')
const loginForm = ref({ username: '', password: '' })
const regForm = ref({ username: '', password: '' })

const handleLogin = async () => {
  const f = loginForm.value
  if (!f.username || !f.password) return toast('请填写用户名和密码', 'error')
  try {
    const { data } = await login({ username: f.username, password: f.password })
    if (data.code === 200) { toast('登录成功'); emit('login'); router.push('/') }
    else toast(data.message, 'error')
  } catch (e) { toast(e.message, 'error') }
}

const handleRegister = async () => {
  const f = regForm.value
  if (!f.username || !f.password) return toast('请填写用户名和密码', 'error')
  try {
    const { data } = await register({ username: f.username, password: f.password })
    if (data.code === 200) { toast('注册成功，请登录'); mode.value = 'login' }
    else toast(data.message, 'error')
  } catch (e) { toast(e.message, 'error') }
}
</script>

<style scoped>
.tabs{display:flex;gap:0;margin-bottom:16px;border-bottom:2px solid #f0f0f0}
.tabs button{padding:10px 20px;border:none;background:none;font-size:14px;color:#888;cursor:pointer;border-bottom:2px solid transparent;margin-bottom:-2px;transition:all .2s}
.tabs button.active{color:#e4393c;border-bottom-color:#e4393c}
.form-group{margin-bottom:14px}
.form-group label{display:block;margin-bottom:4px;font-size:14px;color:#555}
.form-group input{width:100%;padding:10px 12px;border:1px solid #ddd;border-radius:6px;font-size:14px;transition:border-color .2s}
.form-group input:focus{outline:none;border-color:#e4393c}
</style>
