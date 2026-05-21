import request from '@/utils/request'

// 新建理赔申请
export function createInsuranceClaim(data) {
  return request({
    url: '/createInsuranceClaim',
    method: 'post',
    data
  })
}

// 查询理赔记录
export function queryInsuranceClaimList(data) {
  return request({
    url: '/queryInsuranceClaimList',
    method: 'post',
    data
  })
}

// 更新理赔状态
export function updateInsuranceClaim(data) {
  return request({
    url: '/updateInsuranceClaim',
    method: 'post',
    data
  })
}
