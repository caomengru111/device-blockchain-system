import request from '@/utils/request'

// 获取登录界面角色选择列表（传空 args 表示查全部账号，与链码 queryAccountV2List 一致）
export function queryAccountList() {
    return request({
        url: '/queryAccountV2List',
        method: 'post',
        data: { args: [] }
    })
}

// 登录
export function login(data) {
    return request({
        url: '/queryAccountV2List',
        method: 'post',
        data
    })
}

// 创建角色
export function createAccount(data) {
    return request({
        url: '/createAccountV2',
        method: 'post',
        data
    })
}

// 删除用户（仅管理员；链码侧校验）
export function deleteAccountV2(data) {
    return request({
        url: '/deleteAccountV2',
        method: 'post',
        data
    })
}