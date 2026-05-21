<template>
  <div class="insurance-rag-panel">
    <div class="panel-head">
      <i class="el-icon-chat-line-round"></i>
      <span class="title">保险报销智能查询</span>
      <span class="sub">基于链上检测记录 + RAG 规则（需启动 ai_server :5001）</span>
    </div>

    <el-form class="panel-form" @submit.native.prevent="handleQuery">
      <el-form-item label="检测记录 ID">
        <el-input
          v-model.trim="inspectionRecordId"
          placeholder="请输入链上检测单 ID"
          clearable
          maxlength="64"
          show-word-limit
          @keyup.enter.native="handleQuery"
        />
      </el-form-item>
      <el-form-item>
        <el-button
          type="primary"
          icon="el-icon-search"
          :loading="loading"
          :disabled="!inspectionRecordId"
          @click="handleQuery"
        >
          AI 查询是否可报销
        </el-button>
      </el-form-item>
    </el-form>

    <div v-if="answer" class="answer-card">
      <div class="answer-label">AI 结论与说明</div>
      <div class="answer-body">{{ answer }}</div>
    </div>

    <el-collapse v-if="recordJson" v-model="collapseNames" class="record-collapse">
      <el-collapse-item title="本次引用的链上检测记录（只读）" name="1">
        <pre class="record-pre">{{ recordJson }}</pre>
      </el-collapse-item>
    </el-collapse>
  </div>
</template>

<script>
import { insuranceClaimRAGQuery } from '@/api/ai'

export default {
  // 勿用 InsuranceRAGPanel：Vue 会转成 insurance-r-a-g-panel，与模板 insurance-rag-panel 不一致导致无法渲染
  name: 'InsuranceRagPanel',
  props: {
    /** 外部可传入默认检测单 ID（例如从列表跳转） */
    defaultInspectionId: {
      type: String,
      default: ''
    }
  },
  data() {
    return {
      inspectionRecordId: '',
      loading: false,
      answer: '',
      record: null,
      collapseNames: []
    }
  },
  computed: {
    recordJson() {
      if (!this.record) return ''
      try {
        return JSON.stringify(this.record, null, 2)
      } catch (e) {
        return String(this.record)
      }
    }
  },
  watch: {
    defaultInspectionId: {
      immediate: true,
      handler(v) {
        if (v) {
          this.inspectionRecordId = v
        }
      }
    }
  },
  methods: {
    async handleQuery() {
      const id = (this.inspectionRecordId || '').trim()
      if (!id) {
        this.$message.warning('请输入检测记录 ID')
        return
      }
      this.loading = true
      this.answer = ''
      this.record = null
      this.collapseNames = []
      try {
        const res = await insuranceClaimRAGQuery({
          inspection_record_id: id
        })
        // axios 拦截器已返回 res.data，此处为 { answer, record }
        this.answer = (res && res.answer) || ''
        this.record = res && res.record ? res.record : null
        if (this.record) {
          this.collapseNames = ['1']
        }
      } catch (e) {
        // 错误提示已由 @/utils/request 拦截器弹出
      } finally {
        this.loading = false
      }
    }
  }
}
</script>

<style scoped>
.insurance-rag-panel {
  max-width: 720px;
}

.panel-head {
  margin-bottom: 20px;
}

.panel-head .el-icon-chat-line-round {
  font-size: 22px;
  color: #409eff;
  margin-right: 8px;
  vertical-align: middle;
}

.panel-head .title {
  font-size: 18px;
  font-weight: 600;
  color: #303133;
  vertical-align: middle;
}

.panel-head .sub {
  display: block;
  margin-top: 8px;
  font-size: 13px;
  color: #909399;
}

.panel-form {
  max-width: 560px;
}

.answer-card {
  margin-top: 8px;
  padding: 16px;
  background: #f5f7fa;
  border-radius: 8px;
  border: 1px solid #ebeef5;
}

.answer-label {
  font-weight: 600;
  color: #606266;
  margin-bottom: 10px;
}

.answer-body {
  white-space: pre-wrap;
  word-break: break-word;
  line-height: 1.6;
  color: #303133;
  font-size: 14px;
}

.record-collapse {
  margin-top: 16px;
}

.record-pre {
  margin: 0;
  font-size: 12px;
  line-height: 1.5;
  max-height: 280px;
  overflow: auto;
  background: #fff;
  padding: 12px;
  border-radius: 4px;
}
</style>
