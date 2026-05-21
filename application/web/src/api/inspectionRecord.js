import request from '@/utils/request'

// 新建检测记录
export function createInspectionRecord(data) {
  return request({
    url: '/createInspectionRecord',
    method: 'post',
    data
  })
}

// 查询检测记录；空对象查全部，传 device 查某设备
export function queryInspectionRecordList(data) {
  return request({
    url: '/queryInspectionRecord',
    method: 'post',
    data
  })
}

// 修改检测记录
export function updateInspectionRecord(data) {
  return request({
    url: '/updateInspectionRecord',
    method: 'post',
    data
  })
}

// 删除检测记录
export function deleteInspectionRecord(data) {
  return request({
    url: '/deleteInspectionRecord',
    method: 'post',
    data
  })
}