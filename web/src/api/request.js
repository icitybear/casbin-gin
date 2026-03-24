import axios from 'axios'
import { MessagePlugin } from 'tdesign-vue-next'

const request = axios.create({
  baseURL: 'http://127.0.0.1:8080',
  timeout: 10000,
})

request.interceptors.response.use(
  (response) => response.data,
  (error) => {
    const msg = error.response?.data?.msg || error.message || '请求失败'
    MessagePlugin.error(msg)
    return Promise.reject(error)
  }
)

export default request
