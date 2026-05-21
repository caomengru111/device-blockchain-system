<template>
  <div class="container">
    <el-alert
      type="success"
    >
      <p>账户ID: {{ account_id }}</p>
      <p>用户名: {{ account_name }}</p>

    </el-alert>
    <div v-if="recordList.length==0" style="text-align: center;">
      <el-alert
        title="查询不到数据"
        type="warning"
      />
    </div>
    <el-row v-loading="loading" :gutter="20">
      <el-col v-for="val in recordList" :key="val.id" :span="6" :offset="1">
        <el-card class="inspection-card">
          <div slot="header" class="clearfix">
            检测单ID:
            <span style="color: rgb(255, 0, 0);">{{ val.id }}</span>
          </div>

          <div class="item">
            <el-tag>设备ID: </el-tag>
            <span style="margin-left: 5px;">{{ val.device }}</span>
          </div>
          <div class="item">
            <el-tag type="success">检测员ID: </el-tag>
            <span style="margin-left: 5px;">{{ val.inspector }}</span>
          </div>
          <div class="item">
            <el-tag type="warning">检测结果: </el-tag>
            <span style="margin-left: 5px;">{{ val.inspection_result }}</span>
          </div>
          <div class="item">
            <el-tag type="danger">保养/维修项目: </el-tag>
            <span style="margin-left: 5px;">
              <span v-for="(row, idx) in (val.device_info || [])" :key="idx">{{ row.device_name }} {{ row.quantity }}份 <br v-if="idx !== (val.device_info || []).length - 1"></span>
            </span>
          </div>
          <div class="item">
            <el-tag type="danger">备注: </el-tag>
            <span style="margin-left: 5px;">{{ val.remark }}</span>
          </div>
          <div class="item">
            <el-tag type="info">创建时间: </el-tag>
            <span style="margin-left: 5px;">{{ val.created }}</span>
          </div>

          <div v-if="canManageRecord" class="card-actions">
            <el-button type="primary" plain size="mini" icon="el-icon-edit" @click="openEdit(val)">修 改</el-button>
            <el-button type="danger" plain size="mini" icon="el-icon-delete" @click="confirmDelete(val)">删 除</el-button>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <inspection-record-edit-dialog
      :visible.sync="editDialogVisible"
      :record="editingRecord"
      @success="fetchRecords"
    />
  </div>
</template>

<script>
import { mapGetters } from 'vuex'
import { MessageBox } from 'element-ui'
import { queryInspectionRecordList, deleteInspectionRecord } from '@/api/inspectionRecord'
import InspectionRecordEditDialog from '@/components/InspectionRecordEditDialog'

export default {
  name: 'InspectionRecordList',
  components: { InspectionRecordEditDialog },
  data() {
    return {
      loading: true,
      recordList: [],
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
    canManageRecord() {
      const r = this.roles[0]
      return r === 'admin' || r === 'inspector'
    }
  },
  created() {
    this.fetchRecords()
  },
  methods: {
    fetchRecords() {
      this.loading = true
      const req =
        this.roles[0] === 'admin' || this.roles[0] === 'inspector'
          ? queryInspectionRecordList()
          : queryInspectionRecordList({ device: this.account_id })
      req
        .then(response => {
          if (response !== null) {
            this.recordList = response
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
        `确定删除检测单「${row.id}」？链上删除后不可恢复。`,
        '删除确认',
        {
          confirmButtonText: '删 除',
          cancelButtonText: '取 消',
          type: 'warning'
        }
      )
        .then(() => {
          return deleteInspectionRecord({
            device: row.device,
            id: row.id,
            operator: this.account_id
          })
        })
        .then(() => {
          this.$message.success('删除成功')
          this.fetchRecords()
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
  .tag {
    float: left;
  }

  .item {
    font-size: 14px;
    margin-bottom: 18px;
    color: #999;
  }

  .clearfix:before,
  .clearfix:after {
    display: table;
  }
  .clearfix:after {
    clear: both
  }

  .inspection-card {
    width: 280px;
    min-height: 380px;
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
