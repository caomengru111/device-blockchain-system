<template>
  <div class="container">
    <el-alert
      type="success"
    >
      <p>账户ID: {{ account_id }}</p>
      <p>用户名: {{ account_name }}</p>
    </el-alert>
    <div v-if="accountList.length==0" style="text-align: center;">
      <el-alert
        title="查询不到数据"
        type="warning"
      />
    </div>
    <el-row v-loading="loading" :gutter="20">
      <el-col v-for="val in accountList" :key="val.account_id" :span="6" :offset="1">
        <el-card class="prescription-card">
          <div slot="header" class="clearfix card-header-row">
            <span>
              账户ID:
              <span class="id-highlight">{{ val.account_id }}</span>
            </span>
            <div class="card-actions">
              <el-button
                size="mini"
                type="primary"
                plain
                :disabled="!getDeviceBaseInfoSubmission(val.account_id)"
                @click="openSupplement(val)"
              >
                补充信息
              </el-button>
              <account-delete-button
                v-if="isAdmin"
                :account="val"
                :operator="account_id"
                @deleted="fetchAccounts"
              />
            </div>
          </div>

          <div class="item">
            <el-tag>账户名: </el-tag>
            <span style="margin-left: 5px;">{{ val.account_name }}</span>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-dialog
      title="设备补充信息"
      :visible.sync="supplementVisible"
      width="760px"
    >
      <el-descriptions v-if="supplementCurrent" :column="2" border>
        <el-descriptions-item label="设备账号ID">{{ supplementCurrent.device_account_id }}</el-descriptions-item>
        <el-descriptions-item label="状态">
          <el-tag
            v-if="supplementCurrent.status"
            size="mini"
            :type="statusTagType(supplementCurrent.status)"
          >
            {{ statusText(supplementCurrent.status) }}
          </el-tag>
        </el-descriptions-item>

        <el-descriptions-item label="设备名称">{{ supplementCurrent.device_name }}</el-descriptions-item>
        <el-descriptions-item label="设备类型">{{ supplementCurrent.device_type }}</el-descriptions-item>
        <el-descriptions-item label="设备型号">{{ supplementCurrent.device_model }}</el-descriptions-item>
        <el-descriptions-item label="生产厂商">{{ supplementCurrent.manufacturer }}</el-descriptions-item>
        <el-descriptions-item label="生产地址">{{ supplementCurrent.mfg_address }}</el-descriptions-item>
        <el-descriptions-item label="生产时间">{{ supplementCurrent.mfg_time }}</el-descriptions-item>
        <el-descriptions-item label="SN">{{ supplementCurrent.sn }}</el-descriptions-item>
        <el-descriptions-item label="设备规格">{{ supplementCurrent.specification }}</el-descriptions-item>
        <el-descriptions-item label="使用地点">{{ supplementCurrent.use_location }}</el-descriptions-item>

        <el-descriptions-item label="提交账号ID">{{ supplementCurrent.submitter_account_id }}</el-descriptions-item>
        <el-descriptions-item label="提交时间">{{ supplementCurrent.submitted_at }}</el-descriptions-item>
        <el-descriptions-item label="审核人">{{ supplementCurrent.reviewed_by }}</el-descriptions-item>
        <el-descriptions-item label="审核时间">{{ supplementCurrent.reviewed_at }}</el-descriptions-item>
        <el-descriptions-item label="审核备注" :span="2">{{ supplementCurrent.review_note }}</el-descriptions-item>
        <el-descriptions-item label="链上TxID" :span="2">{{ supplementCurrent.chain_tx_id }}</el-descriptions-item>

        <el-descriptions-item
          v-if="supplementCurrent.attachments && supplementCurrent.attachments.length"
          label="附件"
          :span="2"
        >
          <div v-for="att in supplementCurrent.attachments" :key="att.attachment_id" style="margin-bottom:6px;">
            <el-link :href="downloadUrl(att)" type="primary" target="_blank">
              {{ att.original_name || att.attachment_id }}
            </el-link>
            <span style="margin-left:8px;color:#909399;">{{ (att.size/1024).toFixed(1) }}KB</span>
            <span style="margin-left:8px;color:#909399;">sha256: {{ att.sha256 }}</span>
          </div>
        </el-descriptions-item>
      </el-descriptions>
      <div v-else style="color:#909399;">该账号暂无补充信息</div>

      <span slot="footer" class="dialog-footer">
        <el-button @click="supplementVisible=false">关闭</el-button>
      </span>
    </el-dialog>
  </div>
</template>

<script>
import { mapGetters } from 'vuex'
import { queryAccountList } from '@/api/accountV2'
import { queryDeviceBaseInfoSubmissionList } from '@/api/deviceBaseInfo'
import AccountDeleteButton from '@/components/AccountDeleteButton'

export default {
  name: 'Account',
  components: { AccountDeleteButton },
  data() {
    return {
      loading: true,
      accountList: [],
      deviceBaseInfoSubmissionMap: {},
      supplementVisible: false,
      supplementCurrent: null
    }
  },
  computed: {
    ...mapGetters([
      'account_id',
      'roles',
      'account_name'
    ]),
    isAdmin() {
      return this.roles && this.roles[0] === 'admin'
    }
  },
  created() {
    this.fetchAccounts()
  },
  methods: {
    fetchAccounts() {
      this.loading = true
      Promise.all([
        queryAccountList(),
        queryDeviceBaseInfoSubmissionList({ status: '' })
      ]).then(([accounts, submissions]) => {
        this.accountList = accounts || []
        const m = {}
        ;(submissions || []).forEach((s) => {
          if (s && s.device_account_id) m[s.device_account_id] = s
        })
        this.deviceBaseInfoSubmissionMap = m
      }).catch(() => {}).finally(() => {
        this.loading = false
      })
    },
    getDeviceBaseInfoSubmission(accountId) {
      return this.deviceBaseInfoSubmissionMap ? this.deviceBaseInfoSubmissionMap[accountId] : null
    },
    openSupplement(account) {
      const s = this.getDeviceBaseInfoSubmission(account.account_id)
      this.supplementCurrent = s || null
      this.supplementVisible = true
    },
    statusText(s) {
      if (s === 'pending') return '待审核'
      if (s === 'approved') return '已通过'
      if (s === 'rejected') return '已驳回'
      return s || ''
    },
    statusTagType(s) {
      if (s === 'pending') return 'warning'
      if (s === 'approved') return 'success'
      if (s === 'rejected') return 'info'
      return 'info'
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
.card-header-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px;
}
.card-actions {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}
.id-highlight {
  color: rgb(255, 0, 0);
}
</style>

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

  .prescription-card {
    width: 300px;
    min-height: 160px;
    margin: 18px;
  }
</style>
