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
      <el-col v-for="val in orderList" :key="val.id + '-' + val.maintenance_org + '-' + val.device" :span="6" :offset="1">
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
            <el-tag>检测单ID: </el-tag>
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

          <div v-if="canManageOrder" class="card-actions">
            <el-button type="primary" plain size="mini" icon="el-icon-edit" @click="openEdit(val)">修 改</el-button>
            <el-button type="danger" plain size="mini" icon="el-icon-delete" @click="confirmDelete(val)">删 除</el-button>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <maintenance-order-edit-dialog
      :visible.sync="editDialogVisible"
      :record="editingRecord"
      @success="fetchOrders"
    />
  </div>
</template>

<script>
import { mapGetters } from 'vuex'
import { MessageBox } from 'element-ui'
import { queryMaintenanceOrderList, deleteMaintenanceOrder } from '@/api/maintenanceOrder'
import MaintenanceOrderEditDialog from '@/components/MaintenanceOrderEditDialog'

export default {
  name: 'MaintenanceOrderList',
  components: { MaintenanceOrderEditDialog },
  data() {
    return {
      loading: true,
      orderList: [],
      editDialogVisible: false,
      editingRecord: null
    }
  },
  computed: {
    ...mapGetters([
      'account_id',
      'roles',
      'account_name'
    ]),
    canManageOrder() {
      const r = this.roles[0]
      return r === 'admin' || r === 'maintenance'
    }
  },
  created() {
    this.fetchOrders()
  },
  methods: {
    fetchOrders() {
      this.loading = true
      const req =
        this.roles[0] === 'admin'
          ? queryMaintenanceOrderList({})
          : queryMaintenanceOrderList({ maintenance_org: this.account_id })
      req
        .then(response => {
          if (response !== null) {
            this.orderList = response
          }
        })
        .catch(() => {})
        .finally(() => {
          this.loading = false
        })
    },
    openEdit(row) {
      this.editingRecord = row
      this.editDialogVisible = true
    },
    confirmDelete(row) {
      MessageBox.confirm(
        `确定删除订单「${row.id}」？删除后不可恢复。`,
        '删除确认',
        {
          confirmButtonText: '删 除',
          cancelButtonText: '取 消',
          type: 'warning'
        }
      )
        .then(() =>
          deleteMaintenanceOrder({
            device: row.device,
            maintenance_org: row.maintenance_org,
            id: row.id
          })
        )
        .then(() => {
          this.$message.success('删除成功')
          this.fetchOrders()
        })
        .catch(() => {})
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
    min-height: 360px;
    margin: 18px;
    display: flex;
    flex-direction: column;
  }

  .card-actions {
    margin-top: auto;
    padding-top: 12px;
    display: flex;
    gap: 8px;
    justify-content: center;
    flex-wrap: wrap;
  }
</style>
