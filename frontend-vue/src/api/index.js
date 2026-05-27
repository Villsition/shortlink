import axios from 'axios'

const api = axios.create({
  baseURL: 'http://localhost:8000',
  withCredentials: true,
})

api.interceptors.response.use(
  (res) => res,
  (err) => {
    const msg = err.response?.data?.message || err.message || '网络错误'
    return Promise.reject(new Error(msg))
  }
)

export function login(data) { return api.post('/login', data) }
export function register(data) { return api.post('/register', data) }
export function logout() { return api.post('/user/logout') }
export function getUserInfo() { return api.get('/user/info') }

export function getProducts(params) { return api.get('/products', { params }) }
export function getProduct(id) { return api.get(`/products/${id}`) }
export function createProduct(data) { return api.post('/products', data) }
export function updateProduct(id, data) { return api.put(`/products/${id}`, data) }
export function deleteProduct(id) { return api.delete(`/products/${id}`) }

export function getSeckillStock(id) { return api.get(`/seckill/stock/${id}`) }
export function getSeckillStatus(id) { return api.get(`/seckill/status/${id}`) }
export function doSeckill(id, data) { return api.post(`/seckill/${id}`, data) }
export function getOrders() { return api.get('/seckill/orders') }

export default api
