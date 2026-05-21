import axios from 'axios'
import {
  MessageBox,
  Message
} from 'element-ui'

const service = axios.create({
  baseURL: process.env.VUE_APP_BASE_API,
  // 查询链上账户/列表等可能超过 5s（虚拟机、链码冷启动），开发环境放宽
  timeout: 60000
})

service.interceptors.response.use(
  response => {
    const res = response.data
    if (res.code !== 200) {
      MessageBox.alert('服务器开小差了', 'error', {
        confirmButtonText: '确定',
        type: 'warning'
      })
      return Promise.reject(new Error(res.msg || 'Error'))
    } else {
      return res.data
    }
  },
  error => {
    if (error.response === undefined) {
      Message({
        message: '请求失败 ' + error.message,
        type: 'error',
        duration: 5 * 1000
      })
      return Promise.reject(error)
    } else {
      Message({
        message: '失败 ' + error.response.data.data,
        type: 'error',
        duration: 5 * 1000
      })
      return Promise.reject(error.response)
    }
  }
)

export default service
