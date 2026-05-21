import request from '@/utils/request'

// 设备端提交基础信息（暂存待审核）
export function submitDeviceBaseInfo(data) {
  return request({
    url: '/submitDeviceBaseInfo',
    method: 'post',
    data
  })
}

// 管理员查询提交记录（本地暂存）
export function queryDeviceBaseInfoSubmissionList(data) {
  return request({
    url: '/queryDeviceBaseInfoSubmissionList',
    method: 'post',
    data
  })
}

// 设备端查询自己提交记录（含审核状态/附件hash/上链交易hash）
export function queryMyDeviceBaseInfoSubmission(data) {
  return request({
    url: '/queryMyDeviceBaseInfoSubmission',
    method: 'post',
    data
  })
}

// 管理员审核（approve/reject）
export function auditDeviceBaseInfoSubmission(data) {
  return request({
    url: '/auditDeviceBaseInfoSubmission',
    method: 'post',
    data
  })
}

// 查询链上设备基础信息
export function queryDeviceBaseInfoOnChain(data) {
  return request({
    url: '/queryDeviceBaseInfoOnChain',
    method: 'post',
    data
  })
}

// 设备端上传附件（链下保存；返回 attachment_id + sha256 等元数据）
export function uploadDeviceBaseInfoAttachment(formData) {
  return request({
    url: '/uploadDeviceBaseInfoAttachment',
    method: 'post',
    data: formData
  })
}

