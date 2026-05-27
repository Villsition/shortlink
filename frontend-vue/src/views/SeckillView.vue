<template>
  <div>
    <button class="btn btn-secondary" @click="$router.push('/')" style="margin-bottom:16px">&larr; 返回首页</button>
    <div class="card">
      <div class="seckill-header">
        <div class="cover-img">{{ product.cover_image ? '' : '无图片' }}</div>
        <div class="product-name">{{ product.name }}</div>
        <div class="product-desc">{{ product.description || '' }}</div>
        <div class="price-tag">{{ product.price }}</div>
      </div>

      <div :class="['countdown-status', status.class]">{{ status.text }}</div>
      <div class="countdown-box" v-if="status.showCountdown">
        <div class="countdown-item"><div class="num">{{ h }}</div><div class="label">时</div></div>
        <div class="countdown-item"><div class="num">{{ m }}</div><div class="label">分</div></div>
        <div class="countdown-item"><div class="num">{{ s }}</div><div class="label">秒</div></div>
      </div>

      <div class="stock-info">剩余库存：<strong>{{ stock }}</strong> 件 &nbsp;|&nbsp; 已售：<strong>{{ product.sold }}</strong> 件</div>

      <div class="buy-section">
        <input type="number" class="qty-input" v-model="qty" min="1" max="10">
        <button class="btn btn-primary" :disabled="!canBuy" @click="handleSeckill">立即抢购</button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted, inject } from 'vue'
import { useRoute } from 'vue-router'
import { getProduct, getSeckillStock, doSeckill } from '../api'

const props = defineProps({ user: Object })
const toast = inject('toast')
const route = useRoute()

const product = ref({})
const stock = ref('-')
const qty = ref(1)
const now = ref(Date.now())
let timer = null

const startTime = computed(() => new Date(product.value.seckill_start_time).getTime())
const endTime = computed(() => new Date(product.value.seckill_end_time).getTime())

const status = computed(() => {
  if (now.value < startTime.value) return { text: '距离秒杀开始', class: 'pending', showCountdown: true, target: startTime.value }
  if (now.value < endTime.value) return { text: '秒杀进行中', class: 'active', showCountdown: true, target: endTime.value }
  return { text: '秒杀已结束', class: 'ended', showCountdown: false, target: 0 }
})

const canBuy = computed(() => status.value.class === 'active' && props.user)

const target = computed(() => status.value.target)
const diff = computed(() => Math.max(0, target.value - now.value))
const h = computed(() => String(Math.floor(diff.value / 3600000)).padStart(2, '0'))
const m = computed(() => String(Math.floor((diff.value % 3600000) / 60000)).padStart(2, '0'))
const s = computed(() => String(Math.floor((diff.value % 60000) / 1000)).padStart(2, '0'))

const loadProduct = async () => {
  try {
    const { data } = await getProduct(route.params.id)
    if (data.code === 200) product.value = data.data
  } catch {}
}

const loadStock = async () => {
  try {
    const { data } = await getSeckillStock(route.params.id)
    stock.value = data.stock
  } catch {}
}

const handleSeckill = async () => {
  if (!props.user) return toast('请先登录', 'error')
  try {
    const { data } = await doSeckill(route.params.id, { quantity: qty.value })
    if (data.code === 200) {
      toast('抢购成功！订单号: ' + data.data.order_no)
      product.value.sold = (product.value.sold || 0) + qty.value
      loadStock()
    } else {
      toast(data.message, 'error')
    }
  } catch (e) {
    toast(e.message, 'error')
  }
}

onMounted(() => {
  loadProduct()
  loadStock()
  timer = setInterval(() => { now.value = Date.now() }, 1000)
})

onUnmounted(() => clearInterval(timer))
</script>

<style scoped>
.seckill-header{text-align:center;padding:20px 0}
.seckill-header .cover-img{width:300px;height:300px;background:#eee;border-radius:12px;display:flex;align-items:center;justify-content:center;color:#999;margin:0 auto 20px}
.seckill-header .product-name{font-size:24px;font-weight:700;margin-bottom:8px}
.seckill-header .product-desc{font-size:14px;color:#888;margin-bottom:16px}
.seckill-header .price-tag{font-size:36px;color:#e4393c;font-weight:700}
.seckill-header .price-tag::before{content:'¥';font-size:22px}
.countdown-status{text-align:center;font-size:16px;font-weight:600;margin-bottom:12px}
.countdown-status.pending{color:#ff9800}
.countdown-status.active{color:#4caf50}
.countdown-status.ended{color:#999}
.countdown-box{display:flex;justify-content:center;gap:12px;margin:20px 0}
.countdown-item{background:#333;color:#fff;padding:10px 16px;border-radius:8px;text-align:center;min-width:60px}
.countdown-item .num{font-size:28px;font-weight:700}
.countdown-item .label{font-size:11px;color:#aaa;margin-top:2px}
.stock-info{text-align:center;font-size:14px;color:#666;margin-bottom:12px}
.stock-info strong{color:#e4393c}
.buy-section{display:flex;align-items:center;justify-content:center;gap:16px}
.qty-input{width:70px;padding:10px;border:1px solid #ddd;border-radius:6px;text-align:center;font-size:16px}
.qty-input:focus{outline:none;border-color:#e4393c}
</style>
