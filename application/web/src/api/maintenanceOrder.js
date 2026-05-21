import request from '@/utils/request'

// 新建维修/保养订单
export function createMaintenanceOrder(data) {
  return request({
    url: '/createMaintenanceOrder',
    method: 'post',
    data
  })
}

// 修改维修订单
export function updateMaintenanceOrder(data) {
  return request({
    url: '/updateMaintenanceOrder',
    method: 'post',
    data
  })
}

// 删除维修订单
export function deleteMaintenanceOrder(data) {
  return request({
    url: '/deleteMaintenanceOrder',
    method: 'post',
    data
  })
}

// 查询维修订单
export function queryMaintenanceOrderList(data) {
  return request({
    url: '/queryMaintenanceOrderList',
    method: 'post',
    data
  })
}
