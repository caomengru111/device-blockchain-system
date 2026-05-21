import request from '@/utils/request'

// RAG 保险报销智能查询
export function insuranceClaimRAGQuery(data) {
  return request({
    url: '/insuranceClaimRAGQuery',
    method: 'post',
    data
  })
}