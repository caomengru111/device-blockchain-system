<template>
  <div class="container">
    <el-alert
      type="success"
    >
      <p>账户ID: {{ account_id }}</p>
      <p>用户名: {{ account_name }}</p>

    </el-alert>
    <div v-if="orderList.length==0" style="text-align: center;">
      <el-alert
        title="查询不到数据"
        type="warning"
      />
    </div>
    <el-row v-loading="loading" :gutter="20">
      <el-col v-for="val in orderList" :key="val.id + '-' + val.maintenance_org" :span="6" :offset="1">
        <el-card class="maintenance-card">
          <div slot="header" class="clearfix">
            订单ID:
            <span style="color: rgb(255, 0, 0);">{{ val.id }}</span>
          </div>

          <div class="item">
            <el-tag>保养/维修项目: </el-tag>
            <span style="margin-left: 5px;">{{ val.device_name }}</span>
          </div>
          <div class="item">
            <el-tag type="success">数量: </el-tag>
            <span style="margin-left: 5px;">{{ val.quantity }}</span>
          </div>
          <div class="item">
            <el-tag type="warning">维修机构: </el-tag>
            <span style="margin-left: 5px;">{{ val.maintenance_org }}</span>
          </div>
          <div class="item">
            <el-tag type="success">检测单ID: </el-tag>
            <span style="margin-left: 5px;">{{ val.inspection_record }}</span>
          </div>
          <div class="item">
            <el-tag type="warning">设备ID: </el-tag>
            <span style="margin-left: 5px;">{{ val.device }}</span>
          </div>
          <div class="item">
            <el-tag type="info">备注: </el-tag>
            <span style="margin-left: 5px;">{{ val.remark || '—' }}</span>
          </div>
          <div class="item">
            <el-tag type="info">创建时间: </el-tag>
            <span style="margin-left: 5px;">{{ val.created }}</span>
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script>
import { mapGetters } from 'vuex'
import { queryMaintenanceOrderList } from '@/api/maintenanceOrder'

export default {
  name: 'MaintenanceOrderMine',
  data() {
    return {
      loading: true,
      orderList: []
    }
  },
  computed: {
    ...mapGetters([
      'account_id',
      'roles',
      'account_name'
    ])
  },
  created() {
    this.fetchOrders()
  },
  methods: {
    fetchOrders() {
      this.loading = true
      queryMaintenanceOrderList({ device: this.account_id })
        .then(response => {
          if (response !== null) {
            this.orderList = response
          }
        })
        .catch(() => {})
        .finally(() => {
          this.loading = false
        })
    }
  }
}

</script>

<style>
  .container{
    width: 100%;
    min-height: 100%;
    overflow: hidden;
    font-size: 15px;
  }
  .item {
    font-size: 14px;
    margin-bottom: 18px;
    color: #999;
  }
  .maintenance-card {
    width: 300px;
    min-height: 320px;
    margin: 18px;
  }
</style>
