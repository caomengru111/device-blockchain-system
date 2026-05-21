<template>
  <div class="app-container">
    <el-row :gutter="12" class="mb12">
      <el-col :span="8">
        <el-select v-model="status" placeholder="筛选状态" style="width: 100%;" @change="load">
          <el-option label="全部" value="" />
          <el-option label="待审核" value="pending" />
          <el-option label="已通过" value="approved" />
          <el-option label="已驳回" value="rejected" />
        </el-select>
      </el-col>
      <el-col :span="16" style="text-align:right;">
        <el-button type="primary" @click="load">刷新</el-button>
      </el-col>
    </el-row>

    <el-table v-loading="loading" :data="rows" border>
      <el-table-column prop="device_account_id" label="设备账号ID" width="160" />
      <el-table-column prop="device_name" label="设备名称" />
      <el-table-column prop="submitter_account_id" label="提交账号ID" width="150" />
      <el-table-column prop="status" label="状态" width="110">
        <template slot-scope="scope">
          <el-tag v-if="scope.row.status==='pending'" type="warning">待审核</el-tag>
          <el-tag v-else-if="scope.row.status==='approved'" type="success">已通过</el-tag>
          <el-tag v-else type="info">已驳回</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="submitted_at" label="提交时间" width="170" />
      <el-table-column prop="reviewed_at" label="审核时间" width="170" />
      <el-table-column label="操作" width="220" fixed="right">
        <template slot-scope="scope">
          <el-button size="mini" @click="openDetail(scope.row)">详情</el-button>
          <el-button size="mini" type="success" :disabled="scope.row.status!=='pending'" @click="approve(scope.row)">通过</el-button>
          <el-button size="mini" type="danger" :disabled="scope.row.status!=='pending'" @click="reject(scope.row)">驳回</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog title="设备基础信息" :visible.sync="detailVisible" width="720px">
      <el-descriptions v-if="current" :column="2" border>
        <el-descriptions-item label="设备账号ID">{{ current.device_account_id }}</el-descriptions-item>
        <el-descriptions-item label="设备名称">{{ current.device_name }}</el-descriptions-item>
        <el-descriptions-item label="设备类型">{{ current.device_type }}</el-descriptions-item>
        <el-descriptions-item label="设备型号">{{ current.device_model }}</el-descriptions-item>
        <el-descriptions-item label="生产厂商">{{ current.manufacturer }}</el-descriptions-item>
        <el-descriptions-item label="生产地址">{{ current.mfg_address }}</el-descriptions-item>
        <el-descriptions-item label="生产时间">{{ current.mfg_time }}</el-descriptions-item>
        <el-descriptions-item label="SN">{{ current.sn }}</el-descriptions-item>
        <el-descriptions-item label="设备规格">{{ current.specification }}</el-descriptions-item>
        <el-descriptions-item label="使用地点">{{ current.use_location }}</el-descriptions-item>
        <el-descriptions-item label="提交账号ID">{{ current.submitter_account_id }}</el-descriptions-item>
        <el-descriptions-item label="提交时间">{{ current.submitted_at }}</el-descriptions-item>
        <el-descriptions-item label="审核人">{{ current.reviewed_by }}</el-descriptions-item>
        <el-descriptions-item label="审核时间">{{ current.reviewed_at }}</el-descriptions-item>
        <el-descriptions-item label="审核备注" :span="2">{{ current.review_note }}</el-descriptions-item>
        <el-descriptions-item label="链上TxID" :span="2">{{ current.chain_tx_id }}</el-descriptions-item>
        <el-descriptions-item v-if="current.attachments && current.attachments.length" label="附件" :span="2">
          <div v-for="att in current.attachments" :key="att.attachment_id" style="margin-bottom:6px;">
            <el-link :href="downloadUrl(att)" type="primary" target="_blank">
              {{ att.original_name || att.attachment_id }}
            </el-link>
            <span style="margin-left:8px;color:#909399;">{{ (att.size/1024).toFixed(1) }}KB</span>
            <span style="margin-left:8px;color:#909399;">sha256: {{ att.sha256 }}</span>
          </div>
        </el-descriptions-item>
      </el-descriptions>
      <span slot="footer" class="dialog-footer">
        <el-button @click="detailVisible=false">关闭</el-button>
      </span>
    </el-dialog>
  </div>
</template>

<script>
import { mapGetters } from 'vuex'
import { queryDeviceBaseInfoSubmissionList, auditDeviceBaseInfoSubmission } from '@/api/deviceBaseInfo'

export default {
  name: 'DeviceBaseInfoAudit',
  data() {
    return {
      loading: false,
      status: 'pending',
      rows: [],
      detailVisible: false,
      current: null
    }
  },
  computed: {
    ...mapGetters(['account_id'])
  },
  created() {
    this.load()
  },
  methods: {
    load() {
      this.loading = true
      queryDeviceBaseInfoSubmissionList({ status: this.status }).then((res) => {
        this.rows = res || []
        this.loading = false
      }).catch(() => {
        this.loading = false
      })
    },
    openDetail(row) {
      this.current = row
      this.detailVisible = true
    },
    approve(row) {
      this.$prompt('可选：填写审核备注', '通过审核', {
        confirmButtonText: '通过并上链',
        cancelButtonText: '取消',
        inputPlaceholder: '备注（可不填）'
      }).then(({ value }) => {
        this.loading = true
        auditDeviceBaseInfoSubmission({
          device_account_id: row.device_account_id,
          action: 'approve',
          reviewer: this.account_id,
          note: value || ''
        }).then(() => {
          this.$message({ type: 'success', message: '已通过并上链' })
          this.load()
        }).catch(() => {
          this.loading = false
        })
      }).catch(() => {})
    },
    reject(row) {
      this.$prompt('请填写驳回原因', '驳回', {
        confirmButtonText: '确认驳回',
        cancelButtonText: '取消',
        inputPlaceholder: '必填：驳回原因',
        inputValidator: (v) => (v && v.trim().length > 0) || '请输入驳回原因'
      }).then(({ value }) => {
        this.loading = true
        auditDeviceBaseInfoSubmission({
          device_account_id: row.device_account_id,
          action: 'reject',
          reviewer: this.account_id,
          note: value
        }).then(() => {
          this.$message({ type: 'success', message: '已驳回' })
          this.load()
        }).catch(() => {
          this.loading = false
        })
      }).catch(() => {})
    },
    downloadUrl(att) {
      const base = process.env.VUE_APP_BASE_API || ''
      const id = encodeURIComponent(att.attachment_id || '')
      return `${base}/downloadAttachment?attachment_id=${id}`
    }
  }
}
</script>

<style scoped>
.mb12 {
  margin-bottom: 12px;
}
</style>

