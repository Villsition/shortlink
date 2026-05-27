<template>
  <div>
    <div class="tabs">
      <button v-for="t in tabs" :key="t.key" :class="{ active: tab === t.key }" @click="tab = t.key">
        {{ t.label }}
      </button>
    </div>

    <!-- 商品列表 -->
    <div v-if="tab === 'products'">
      <div class="product-grid" v-if="products.length">
        <div class="product-card" v-for="p in products" :key="p.id">
          <div class="cover" @click="$router.push(`/seckill/${p.id}`)">{{ p.cover_image ? '' : '无图片' }}</div>
          <div class="name" @click="$router.push(`/seckill/${p.id}`)">{{ p.name }}</div>
          <div class="desc" @click="$router.push(`/seckill/${p.id}`)">{{ p.description || '暂无描述' }}</div>
          <div class="footer">
            <span class="price" @click="$router.push(`/seckill/${p.id}`)">{{ p.price }}</span>
            <span :class="['status', statusClass(p)]">{{ statusText(p) }}</span>
          </div>
          <div class="sold-info">已售 {{ p.sold }} 件</div>
          <div class="actions" v-if="user && p.user_id === user.user_id">
            <button class="btn-edit" @click.stop="startEdit(p)">编辑</button>
            <button class="btn-del" @click.stop="handleDelete(p.id)">删除</button>
          </div>
        </div>
      </div>
      <div v-else class="empty">暂无商品，快去创建一个吧</div>
    </div>

    <!-- 创建 / 编辑商品 -->
    <div v-if="tab === 'create' || editing" class="card">
      <h2>{{ editing ? '编辑商品' : '创建秒杀商品' }}</h2>
      <div class="form-group"><label>商品名称</label><input v-model="form.name" placeholder="请输入商品名称"></div>
      <div class="form-group"><label>封面图片URL</label><input v-model="form.cover_image" placeholder="http://... (可选)"></div>
      <div class="form-group"><label>商品描述</label><textarea v-model="form.description" placeholder="请输入描述（可选）"></textarea></div>
      <div class="form-group"><label>秒杀价格</label><input v-model="form.price" type="number" step="0.01" min="0.01"></div>
      <div class="form-group"><label>库存数量</label><input v-model="form.stock" type="number" min="0"></div>
      <div class="form-group"><label>秒杀开始时间</label><input v-model="form.seckill_start_time" type="datetime-local"></div>
      <div class="form-group"><label>秒杀结束时间</label><input v-model="form.seckill_end_time" type="datetime-local"></div>
      <button class="btn btn-primary" @click="handleSubmit" :disabled="submitting">
        {{ submitting ? '提交中...' : editing ? '保存修改' : '创建商品' }}
      </button>
      <button v-if="editing" class="btn btn-secondary" @click="cancelEdit" style="margin-left:8px">取消</button>
      <div v-if="created" class="create-result">
        <div class="success-msg">{{ editing ? '修改成功' : '创建成功！' }}</div>
        <div v-if="!editing" class="link-box">
          <input :value="created.short_url" readonly ref="linkInput">
          <button class="btn btn-primary" @click="copyLink">复制</button>
        </div>
        <div v-if="!editing" class="short-code">短码: {{ created.short_code }}</div>
      </div>
    </div>

    <!-- 我的订单 -->
    <div v-if="tab === 'orders'" class="card">
      <h2>我的抢购订单</h2>
      <div v-if="orders.length">
        <div class="order-item" v-for="o in orders" :key="o.id">
          <div class="order-info">
            <div class="order-no">订单号: {{ o.order_no }}</div>
            <div class="order-name">{{ o.product_name }} x{{ o.quantity }}</div>
          </div>
          <div class="order-price">¥{{ o.total_price }}</div>
        </div>
      </div>
      <div v-else class="empty">暂无订单</div>
    </div>
  </div>
</template>

<script setup>
import { ref, inject, onMounted, watch } from 'vue'
import { getProducts, createProduct, updateProduct, deleteProduct, getOrders } from '../api'

const props = defineProps({ user: Object })
const toast = inject('toast')

const tab = ref('products')
const tabs = [
  { key: 'products', label: '商品列表' },
  { key: 'create', label: '创建商品' },
  { key: 'orders', label: '我的订单' },
]

const products = ref([])
const orders = ref([])
const submitting = ref(false)
const created = ref(null)
const editing = ref(null)
const linkInput = ref(null)

const emptyForm = () => ({ name: '', cover_image: '', description: '', price: '', stock: '', seckill_start_time: '', seckill_end_time: '' })
const form = ref(emptyForm())

const statusText = (p) => {
  const now = Date.now()
  if (now > new Date(p.seckill_end_time).getTime()) return '已结束'
  if (now >= new Date(p.seckill_start_time).getTime()) return '进行中'
  return '未开始'
}

const statusClass = (p) => {
  const now = Date.now()
  if (now > new Date(p.seckill_end_time).getTime()) return 'ended'
  if (now >= new Date(p.seckill_start_time).getTime()) return 'active'
  return 'pending'
}

const loadProducts = async () => {
  try {
    const { data } = await getProducts({ size: 50 })
    products.value = data.data || []
  } catch (e) {
    console.error('加载商品列表失败:', e)
  }
}

const loadOrders = async () => {
  if (!props.user) return toast('请先登录', 'error')
  try {
    const { data } = await getOrders()
    orders.value = data.data || []
  } catch (e) {
    console.error('加载订单失败:', e)
  }
}

const toDatetimeLocal = (s) => {
  if (!s) return ''
  return s.replace(' ', 'T').slice(0, 16)
}

const startEdit = (p) => {
  editing.value = p.id
  form.value = {
    name: p.name,
    cover_image: p.cover_image || '',
    description: p.description || '',
    price: p.price,
    stock: p.stock,
    seckill_start_time: toDatetimeLocal(p.seckill_start_time),
    seckill_end_time: toDatetimeLocal(p.seckill_end_time),
  }
  created.value = null
  tab.value = 'create'
}

const cancelEdit = () => {
  editing.value = null
  form.value = emptyForm()
  created.value = null
  tab.value = 'products'
}

const handleSubmit = async () => {
  if (!props.user) return toast('请先登录', 'error')
  const f = form.value
  if (!f.name || !f.price || !f.seckill_start_time || !f.seckill_end_time) return toast('请填写必填项', 'error')

  submitting.value = true
  const fmt = (s) => s.replace('T', ' ') + ':00'
  const payload = {
    name: f.name,
    price: parseFloat(f.price),
    stock: parseInt(f.stock) || 0,
    description: f.description,
    cover_image: f.cover_image,
    seckill_start_time: fmt(f.seckill_start_time),
    seckill_end_time: fmt(f.seckill_end_time),
  }

  try {
    if (editing.value) {
      const { data } = await updateProduct(editing.value, payload)
      if (data.code === 200) {
        toast('修改成功')
        cancelEdit()
        loadProducts()
      } else {
        toast(data.message, 'error')
      }
    } else {
      const { data } = await createProduct(payload)
      if (data.code === 200) {
        created.value = { short_url: data.data.short_url, short_code: data.data.short_code }
        form.value = emptyForm()
        toast('创建成功')
        loadProducts()
      } else {
        toast(data.message, 'error')
      }
    }
  } catch (e) {
    toast(e.message, 'error')
  }
  submitting.value = false
}

const handleDelete = async (id) => {
  if (!confirm('确定删除该商品？')) return
  try {
    const { data } = await deleteProduct(id)
    if (data.code === 200) {
      toast('删除成功')
      loadProducts()
    } else {
      toast(data.message, 'error')
    }
  } catch (e) {
    toast(e.message, 'error')
  }
}

const copyLink = () => {
  linkInput.value.select()
  document.execCommand('copy')
  toast('短链接已复制')
}

onMounted(() => {
  loadProducts()
})

watch(tab, (val) => {
  if (val === 'orders') loadOrders()
})

defineExpose({ loadOrders })
</script>

<style scoped>
.tabs{display:flex;gap:0;margin-bottom:16px;border-bottom:2px solid #f0f0f0}
.tabs button{padding:10px 20px;border:none;background:none;font-size:14px;color:#888;cursor:pointer;border-bottom:2px solid transparent;margin-bottom:-2px;transition:all .2s}
.tabs button.active{color:#e4393c;border-bottom-color:#e4393c}
.product-grid{display:grid;grid-template-columns:repeat(auto-fill,minmax(240px,1fr));gap:16px}
.product-card{background:#fff;border-radius:8px;padding:20px;box-shadow:0 1px 4px rgba(0,0,0,.06);transition:box-shadow .2s}
.product-card:hover{box-shadow:0 4px 12px rgba(0,0,0,.12)}
.product-card .cover{width:100%;height:160px;background:#eee;border-radius:6px;display:flex;align-items:center;justify-content:center;color:#999;font-size:14px;margin-bottom:12px;cursor:pointer}
.product-card .name{font-size:16px;font-weight:600;color:#333;margin-bottom:6px;cursor:pointer}
.product-card .desc{font-size:13px;color:#888;margin-bottom:10px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;cursor:pointer}
.product-card .footer{display:flex;justify-content:space-between;align-items:center;margin-bottom:10px}
.product-card .price{font-size:22px;color:#e4393c;font-weight:700;cursor:pointer}
.product-card .price::before{content:'¥';font-size:14px}
.product-card .status{font-size:12px}
.product-card .status.pending{color:#ff9800}
.product-card .status.active{color:#4caf50}
.product-card .status.ended{color:#999}
.sold-info{font-size:12px;color:#999;margin-top:4px}
.actions{display:flex;gap:8px;padding-top:10px;border-top:1px solid #f0f0f0}
.btn-edit,.btn-del{padding:4px 12px;border:1px solid #ddd;border-radius:4px;font-size:12px;cursor:pointer;background:#fff}
.btn-edit{color:#1890ff;border-color:#1890ff}
.btn-edit:hover{background:#e6f7ff}
.btn-del{color:#ff4d4f;border-color:#ff4d4f}
.btn-del:hover{background:#fff1f0}
.form-group{margin-bottom:14px}
.form-group label{display:block;margin-bottom:4px;font-size:14px;color:#555}
.form-group input,.form-group textarea{width:100%;padding:10px 12px;border:1px solid #ddd;border-radius:6px;font-size:14px;transition:border-color .2s}
.form-group input:focus,.form-group textarea:focus{outline:none;border-color:#e4393c}
.form-group textarea{resize:vertical;min-height:80px}
.create-result{margin-top:16px}
.success-msg{color:#4caf50;font-size:14px;margin-bottom:8px}
.link-box{display:flex;align-items:center;gap:8px}
.link-box input{flex:1;padding:8px;border:1px solid #ddd;border-radius:4px;font-size:13px;background:#f9f9f9}
.short-code{font-size:12px;color:#888;margin-top:4px}
.order-item{display:flex;justify-content:space-between;align-items:center;padding:14px 0;border-bottom:1px solid #f0f0f0}
.order-item:last-child{border-bottom:none}
.order-item .order-no{font-size:12px;color:#999;margin-bottom:4px}
.order-item .order-name{font-size:14px;font-weight:600;color:#333}
.order-item .order-price{font-size:16px;color:#e4393c;font-weight:600}
.empty{text-align:center;padding:60px;color:#999}
</style>
