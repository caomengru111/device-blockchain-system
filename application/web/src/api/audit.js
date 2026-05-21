import request from '@/utils/request'

// 查询全部审计日志（管理员）
export function queryAuditLogs(data = {}) {
  return request({
    url: '/queryAuditLogs',
    method: 'post',
    data
  })
}

// 按交易ID查询交易详情（用于审计页面展示）
export function queryTransactionDetail(data) {
  return request({
    url: '/queryTransactionDetail',
    method: 'post',
    data
  })
}

// 设备端：只查与该设备相关的审计日志
export function queryAuditLogsForDevice(data) {
  return request({
    url: '/queryAuditLogsForDevice',
    method: 'post',
    data
  })
}
