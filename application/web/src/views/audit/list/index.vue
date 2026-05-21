<template>
  <div class="app-container">
    <el-alert type="info" show-icon :closable="false" title="审计日志由服务端在业务上链成功后自动写入，按时间可在链上追溯。" />
    <div class="toolbar">
      <el-input
        ref="operatorInput"
        v-model="query.operator"
        placeholder="操作人ID"
        clearable
        size="small"
        style="width: 220px; margin-right: 8px;"
        @keydown.enter.native.prevent="fetchLogs"
        @clear="fetchLogs"
      />
      <el-input
        ref="objectIdInput"
        v-model="query.object_id"
        placeholder="对象ID"
        clearable
        size="small"
        style="width: 220px; margin-right: 8px;"
        @keydown.enter.native.prevent="fetchLogs"
        @clear="fetchLogs"
      />
      <el-button size="small" @click="resetQuery" style="margin-right: 8px;">重置</el-button>
      <el-button size="small" type="primary" plain @click="fetchLogs" style="margin-right: 8px;">查询</el-button>
      <el-button type="primary" icon="el-icon-refresh" :loading="loading" @click="fetchLogs">刷新</el-button>
    </div>
    <el-table v-loading="loading" :data="sortedLogs" stripe border style="width: 100%; margin-top: 16px">
      <el-table-column prop="timestamp" label="时间" width="170" />
      <el-table-column prop="operator" label="操作人ID" min-width="120" show-overflow-tooltip />
      <el-table-column prop="action" label="操作" width="90" />
      <el-table-column prop="module" label="模块" width="90" />
      <el-table-column prop="object_id" label="对象ID" min-width="140" show-overflow-tooltip />
      <el-table-column prop="id" label="日志ID" width="150" show-overflow-tooltip />
      <el-table-column prop="tx_id" label="审计交易哈希" min-width="180" show-overflow-tooltip />
      <el-table-column prop="ref_tx_id" label="业务交易哈希" min-width="180" show-overflow-tooltip />
      <el-table-column label="交易内容" width="110" fixed="right">
        <template slot-scope="{ row }">
          <el-button size="mini" type="primary" :loading="txLoading && row.tx_id === currentTxId" @click="openTxDetail(row)">
            查看
          </el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog title="交易内容" :visible.sync="txDialogVisible" width="720px">
      <div v-loading="txLoading" style="min-height: 120px;">
        <el-alert v-if="txError" type="error" show-icon :closable="false" :title="txError" style="margin-bottom: 12px;" />
        <el-alert v-if="txSummaryText" type="info" show-icon :closable="false" :title="txSummaryText" style="margin-bottom: 12px;" />
        <el-input v-model="txBodyText" type="textarea" :rows="14" readonly placeholder="正文为空" />
        <el-collapse v-model="advancedOpen" style="margin-top: 12px;">
          <el-collapse-item title="高级信息（入参 / 写集 / 原始数据）" name="adv">
            <el-input v-model="txAdvancedText" type="textarea" :rows="12" readonly placeholder="暂无" />
          </el-collapse-item>
        </el-collapse>
      </div>
      <span slot="footer" class="dialog-footer">
        <el-button @click="txDialogVisible = false">关闭</el-button>
      </span>
    </el-dialog>
  </div>
</template>

<script>
import { queryAuditLogs, queryAuditLogsForDevice, queryTransactionDetail } from '@/api/audit'
import store from '@/store'

export default {
  name: 'AuditLogList',
  data() {
    return {
      loading: false,
      logs: [],
      query: {
        operator: '',
        object_id: ''
      },
      txDialogVisible: false,
      txLoading: false,
      txSummaryText: '',
      txBodyText: '',
      txAdvancedText: '',
      advancedOpen: [],
      txError: '',
      currentTxId: ''
    }
  },
  computed: {
    sortedLogs() {
      const operator = String(this.query.operator || '').trim()
      const objectId = String(this.query.object_id || '').trim()

      const filtered = (this.logs || []).filter(item => {
        if (!item) return false
        if (operator && String(item.operator || '').indexOf(operator) === -1) return false
        if (objectId && String(item.object_id || '').indexOf(objectId) === -1) return false
        return true
      })

      const arr = [...filtered]
      arr.sort((a, b) => String(b.timestamp || '').localeCompare(String(a.timestamp || '')))
      return arr
    }
  },
  created() {
    this.fetchLogs()
  },
  mounted() {
    window.addEventListener('keydown', this.onEnterKeydown, true)
  },
  beforeDestroy() {
    window.removeEventListener('keydown', this.onEnterKeydown, true)
  },
  methods: {
    onEnterKeydown(e) {
      if (!e || e.key !== 'Enter') return
      const active = document && document.activeElement
      const op = this.$refs.operatorInput && this.$refs.operatorInput.$el && this.$refs.operatorInput.$el.querySelector('input')
      const obj = this.$refs.objectIdInput && this.$refs.objectIdInput.$el && this.$refs.objectIdInput.$el.querySelector('input')
      if (active && (active === op || active === obj)) {
        e.preventDefault()
        this.fetchLogs()
      }
    },
    resetQuery() {
      this.query.operator = ''
      this.query.object_id = ''
      this.fetchLogs()
    },
    fetchLogs() {
      this.loading = true
      const roles = (store.getters && store.getters.roles) || []
      const isDevice = Array.isArray(roles) && roles.includes('device')
      const data = {}
      const operator = String(this.query.operator || '').trim()
      const objectId = String(this.query.object_id || '').trim()
      if (operator) data.operator = operator
      if (objectId) data.object_id = objectId
      if (isDevice) data.device_id = store.getters.account_id

      const req = isDevice ? queryAuditLogsForDevice(data) : queryAuditLogs(data)
      req.then(res => {
        this.logs = res || []
      })
        .catch(() => {})
        .finally(() => {
          this.loading = false
        })
    },
    openTxDetail(row) {
      const txId = (row && (row.ref_tx_id || row.tx_id)) || ''
      this.currentTxId = txId
      this.txDialogVisible = true
      this.txLoading = true
      this.txError = ''
      this.txSummaryText = ''
      this.txBodyText = ''
      this.txAdvancedText = ''
      this.advancedOpen = []
      if (!txId) {
        this.txLoading = false
        this.txError = '该条记录缺少交易ID'
        return
      }
      queryTransactionDetail({ tx_id: txId })
        .then(res => {
          const data = res || {}
          const chaincode = data.chaincode || ''
          const fcn = data.function || ''
          this.txSummaryText = [chaincode && `链码：${chaincode}`, fcn && `函数：${fcn}`, txId && `TxID：${txId}`].filter(Boolean).join('  |  ')

          // “正文”：优先链码返回值（通常就是业务 JSON）
          const body = data.response_payload
          if (body && typeof body === 'object') {
            this.txBodyText = JSON.stringify(body, null, 2)
          } else {
            this.txBodyText = String(body || '')
          }

          // 高级信息：入参 / 写集 / raw
          const adv = {
            args: data.args || [],
            writes: data.writes || [],
            timestamp: data.timestamp,
            channel_id: data.channel_id,
            type: data.type,
            raw_base64: data.raw_base64
          }
          this.txAdvancedText = JSON.stringify(adv, null, 2)
        })
        .catch(err => {
          const msg = (err && err.data && err.data.data) || (err && err.message) || '查询失败'
          this.txError = String(msg)
        })
        .finally(() => {
          this.txLoading = false
        })
    }
  }
}
</script>

<style scoped>
.toolbar {
  margin-top: 16px;
  display: flex;
  align-items: center;
  flex-wrap: wrap;
}
</style>
