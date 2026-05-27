<template>
  <div id="app">
    <nav class="navbar">
      <router-link to="/" class="logo">秒杀商城</router-link>
      <div class="user-info">
        <span v-if="user">{{ user.username }}</span>
        <span v-else>未登录</span>
        <button v-if="!user" @click="$router.push('/login')">登录</button>
        <button v-else @click="handleLogout">退出</button>
      </div>
    </nav>
    <main class="container">
      <router-view :user="user" @login="fetchUser" />
    </main>
    <div v-if="toast.msg" :class="['toast', toast.type]">{{ toast.msg }}</div>
  </div>
</template>

<script setup>
import { ref, provide, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { getUserInfo, logout } from './api'

const router = useRouter()
const user = ref(null)
const toast = ref({ msg: '', type: '' })

provide('toast', (msg, type = 'success') => {
  toast.value = { msg, type }
  setTimeout(() => (toast.value = { msg: '', type: '' }), 2500)
})

const fetchUser = async () => {
  try {
    const { data } = await getUserInfo()
    if (data.code === 200) user.value = data.data
  } catch {
    user.value = null
  }
}

const handleLogout = async () => {
  await logout()
  user.value = null
  router.push('/')
}

onMounted(fetchUser)
</script>

<style>
*{margin:0;padding:0;box-sizing:border-box}
body{font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',sans-serif;background:#f5f5f5;min-height:100vh}
.container{max-width:900px;margin:0 auto;padding:20px}
.navbar{background:#fff;padding:14px 20px;box-shadow:0 1px 4px rgba(0,0,0,.08);display:flex;justify-content:space-between;align-items:center}
.navbar .logo{font-size:20px;font-weight:700;color:#e4393c;text-decoration:none}
.navbar .user-info{display:flex;align-items:center;gap:12px}
.navbar .user-info span{color:#666;font-size:14px}
.navbar button{padding:6px 16px;border:none;border-radius:6px;cursor:pointer;font-size:13px;background:#e4393c;color:#fff}
.navbar button:hover{background:#c62f30}
.card{background:#fff;border-radius:8px;padding:24px;box-shadow:0 1px 4px rgba(0,0,0,.06);margin-bottom:16px}
.card h2{font-size:18px;margin-bottom:16px}
.btn{display:inline-block;padding:10px 24px;border:none;border-radius:6px;font-size:14px;cursor:pointer;transition:all .2s}
.btn-primary{background:#e4393c;color:#fff}
.btn-primary:hover{background:#c62f30}
.btn-primary:disabled{background:#ccc;cursor:not-allowed}
.btn-secondary{background:#f0f0f0;color:#333}
.btn-secondary:hover{background:#e0e0e0}
.toast{position:fixed;top:20px;left:50%;transform:translateX(-50%);padding:12px 24px;border-radius:8px;color:#fff;font-size:14px;z-index:999;animation:fadeIn .3s}
.toast.success{background:#4caf50}
.toast.error{background:#f44336}
@keyframes fadeIn{from{opacity:0;transform:translateX(-50%) translateY(-10px)}to{opacity:1;transform:translateX(-50%) translateY(0)}}
</style>
