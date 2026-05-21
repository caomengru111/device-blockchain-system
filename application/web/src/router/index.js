import Vue from 'vue'
import Router from 'vue-router'

Vue.use(Router)

import Layout from '@/layout'

export const constantRoutes = [{
  path: '/login',
  component: () => import('@/views/login/index'),
  hidden: true
},

{
  path: '/404',
  component: () => import('@/views/404'),
  hidden: true
},

{
  path: '/',
  component: Layout,
  redirect: '/main',
  children: [{
    path: 'main',
    name: 'main',
    component: () => import('@/views/mainPage/list/index'),
    meta: {
      title: '主页',
      icon: 'realestate'
    }
  }]
}
]

export const asyncRoutes = [
  {
    path: '/account',
    component: Layout,
    redirect: '/account/all',
    name: 'Account',
    alwaysShow: true,
    meta: {
      roles: ['admin'],
      title: '账户',
      icon: 'donating'
    },
    children: [
      {
        path: 'all',
        name: 'AccountAll',
        component: () => import('@/views/account/list/index'),
        meta: {
          roles: ['admin'],
          title: '所有账户',
          icon: 'donatingAll'
        }
      },

      {
        path: 'add',
        name: 'Add',
        component: () => import('@/views/account/add/index'),
        meta: {
          roles: ['admin'],
          title: '新增账户',
          icon: 'addRealestate'
        }
      }
    ]
  },

  {
    path: '/audit',
    component: Layout,
    redirect: '/audit/logs',
    name: 'Audit',
    alwaysShow: true,
    meta: {
      roles: ['admin'],
      title: '审计',
      icon: 'documentation'
    },
    children: [
      {
        path: 'logs',
        name: 'AuditLogs',
        component: () => import('@/views/audit/list/index'),
        meta: {
          roles: ['admin'],
          title: '审计日志',
          icon: 'documentation'
        }
      }
    ]
  },

  {
    path: '/device-audit',
    component: Layout,
    redirect: '/device-audit/logs',
    name: 'DeviceAudit',
    alwaysShow: true,
    meta: {
      roles: ['device'],
      title: '审计',
      icon: 'documentation'
    },
    children: [
      {
        path: 'logs',
        name: 'DeviceAuditLogs',
        component: () => import('@/views/audit/list/index'),
        meta: {
          roles: ['device'],
          title: '与我相关的日志',
          icon: 'documentation'
        }
      }
    ]
  },

  {
    path: '/inspection-record',
    component: Layout,
    redirect: '/inspection-record/all',
    name: 'InspectionRecord',
    alwaysShow: true,
    meta: {
      roles: ['admin', 'inspector', 'device'],
      title: '检测',
      icon: 'donating'
    },
    children: [
      {
        path: 'all',
        name: 'InspectionRecordAll',
        component: () => import('@/views/inspectionRecord/list/index'),
        meta: {
          roles: ['admin', 'inspector'],
          title: '所有检测单',
          icon: 'donatingAll'
        }
      },
      {
        path: 'mine',
        name: 'InspectionRecordMine',
        component: () => import('@/views/inspectionRecord/mine/index'),
        meta: {
          roles: ['admin', 'device'],
          title: '我的检测单',
          icon: 'donatingDonor'
        }
      },
      {
        path: 'add',
        name: 'AddInspectionRecord',
        component: () => import('@/views/inspectionRecord/add/index'),
        meta: {
          roles: ['admin', 'inspector'],
          title: '新增检测',
          icon: 'addRealestate'
        }
      }
    ]
  },

  {
    path: '/insurance-claim',
    component: Layout,
    redirect: '/insurance-claim/all',
    name: 'InsuranceClaim',
    alwaysShow: true,
    meta: {
      roles: ['admin', 'insurance', 'device'],
      title: '保险理赔',
      icon: 'donating'
    },
    children: [{
      path: 'all',
      name: 'InsuranceClaimAll',
      component: () => import('@/views/insuranceClaim/list/index'),
      meta: {
        roles: ['admin', 'insurance'],
        title: '所有理赔记录',
        icon: 'donatingAll'
      }
    },
      {
        path: 'mine',
        name: 'InsuranceClaimMine',
        component: () => import('@/views/insuranceClaim/mine/index'),
        meta: {
          roles: ['admin', 'device'],
          title: '已发起的理赔',
          icon: 'donatingDonor'
        }
      },
      {
        path: 'add',
        name: 'AddInsuranceClaim',
        component: () => import('@/views/insuranceClaim/add/index'),
        meta: {
          roles: ['admin', 'insurance'],
          title: '新增理赔',
          icon: 'addRealestate'
        }
      },
      {
        path: 'deviceAdd',
        name: 'DeviceAddClaim',
        component: () => import('@/views/insuranceClaim/deviceAdd/index'),
        meta: {
          roles: ['admin', 'device'],
          title: '申请理赔',
          icon: 'addRealestate'
        }
      },
      {
        path: 'ai-query',
        name: 'InsuranceClaimAIQuery',
        component: () => import('@/views/insuranceClaim/aiQuery/index'),
        meta: {
          roles: ['admin', 'insurance', 'device'],
          title: '智能报销答疑',
          icon: 'donatingAll'
        }
      }
    ]
  },

  {
    path: '/maintenance-order',
    component: Layout,
    redirect: '/maintenance-order/all',
    name: 'MaintenanceOrder',
    alwaysShow: true,
    meta: {
      roles: ['admin', 'maintenance', 'device'],
      title: '保养/维修订单',
      icon: 'donating'
    },
    children: [{
      path: 'all',
      name: 'MaintenanceOrderAll',
      component: () => import('@/views/maintenanceOrder/list/index'),
      meta: {
        roles: ['admin', 'maintenance'],
        title: '所有订单',
        icon: 'donatingAll'
      }
    },
      {
        path: 'mine',
        name: 'MaintenanceOrderMine',
        component: () => import('@/views/maintenanceOrder/mine/index'),
        meta: {
          roles: ['admin', 'device'],
          title: '我的订单',
          icon: 'donatingAll'
        }
      },
      {
        path: 'add',
        name: 'AddMaintenanceOrder',
        component: () => import('@/views/maintenanceOrder/add/index'),
        meta: {
          roles: ['admin', 'maintenance'],
          title: '新增订单',
          icon: 'addRealestate'
        }
      }]
  },

  {
    path: '/device-base-info',
    component: Layout,
    redirect: '/device-base-info/submit',
    name: 'DeviceBaseInfo',
    alwaysShow: true,
    meta: {
      roles: ['admin', 'device'],
      title: '设备基础信息',
      icon: 'documentation'
    },
    children: [
      {
        path: 'submit',
        name: 'DeviceBaseInfoSubmit',
        component: () => import('@/views/deviceBaseInfo/submit/index'),
        meta: {
          roles: ['device', 'admin'],
          title: '补充信息',
          icon: 'addRealestate'
        }
      },
      {
        path: 'audit',
        name: 'DeviceBaseInfoAudit',
        component: () => import('@/views/deviceBaseInfo/audit/index'),
        meta: {
          roles: ['admin'],
          title: '信息审核',
          icon: 'documentation'
        }
      }
    ]
  },

  {
    path: '*',
    redirect: '/404',
    hidden: true
  }
]

const createRouter = () => new Router({
  base: '/',
  scrollBehavior: () => ({
    y: 0
  }),
  routes: constantRoutes
})

const router = createRouter()

export function resetRouter() {
  const newRouter = createRouter()
  router.matcher = newRouter.matcher
}

export default router
