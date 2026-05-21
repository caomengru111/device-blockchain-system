<template>
  <div class="app-container">
    <el-alert
      v-if="submission && submission.status === 'approved'"
      type="success"
      show-icon
      :closable="false"
      title="补充信息已审核通过并上链（含附件哈希与交易哈希）。"
      class="mb12"
    />
    <el-alert
      v-else-if="submission && submission.status === 'pending'"
      type="warning"
      show-icon
      :closable="false"
      title="补充信息正在审核中（可查看已提交内容）。"
      class="mb12"
    />
    <el-alert
      v-else-if="submission && submission.status === 'rejected'"
      type="error"
      show-icon
      :closable="false"
      :title="`补充信息已被驳回：${submission.review_note || '（无备注）'}`"
      class="mb12"
    />

    <div v-if="submission && submission.status === 'approved'" class="kv-card">
      <div class="kv-row"><span class="k">设备账号ID：</span><span class="v">{{ submission.device_account_id }}</span></div>
      <div class="kv-row"><span class="k">设备名称：</span><span class="v">{{ submission.device_name }}</span></div>
      <div class="kv-row"><span class="k">设备类型：</span><span class="v">{{ submission.device_type }}</span></div>
      <div class="kv-row"><span class="k">设备型号：</span><span class="v">{{ submission.device_model }}</span></div>
      <div class="kv-row"><span class="k">生产厂商：</span><span class="v">{{ submission.manufacturer }}</span></div>
      <div class="kv-row"><span class="k">生产地址：</span><span class="v">{{ submission.mfg_address }}</span></div>
      <div class="kv-row"><span class="k">生产时间：</span><span class="v">{{ submission.mfg_time }}</span></div>
      <div class="kv-row"><span class="k">SN：</span><span class="v">{{ submission.sn }}</span></div>
      <div class="kv-row"><span class="k">设备规格：</span><span class="v">{{ submission.specification }}</span></div>
      <div class="kv-row"><span class="k">使用地点：</span><span class="v">{{ submission.use_location }}</span></div>
      <div class="kv-row"><span class="k">审核人：</span><span class="v">{{ submission.reviewed_by }}</span></div>
      <div class="kv-row"><span class="k">审核时间：</span><span class="v">{{ submission.reviewed_at }}</span></div>
      <div class="kv-row"><span class="k">交易哈希(TxID)：</span><span class="v mono">{{ submission.chain_tx_id }}</span></div>

      <div v-if="submission.attachments && submission.attachments.length" class="kv-attachments">
        <div class="kv-row"><span class="k">附件（sha256）：</span><span class="v"></span></div>
        <div v-for="att in submission.attachments" :key="att.attachment_id" class="att-row">
          <el-link :href="downloadUrl(att)" type="primary" target="_blank">
            {{ att.original_name || att.attachment_id }}
          </el-link>
          <div class="att-hash">sha256: <span class="mono">{{ att.sha256 }}</span></div>
        </div>
      </div>
    </div>

    <div
      v-if="submission && submission.status === 'approved' && submission.attachments && submission.attachments.length"
      class="verify-card"
    >
      <div class="verify-title">附件完整性校验</div>
      <p class="verify-desc">
        请先下载上方附件，再选择本地文件计算 SHA256 哈希，与链上记录比对，确认文件未被篡改。
      </p>
      <div
        v-for="att in submission.attachments"
        :key="'verify-' + att.attachment_id"
        class="verify-row"
      >
        <div class="verify-att-name">{{ att.original_name || att.attachment_id }}</div>
        <div class="verify-expected">
          链上记录 sha256：<span class="mono">{{ att.sha256 }}</span>
        </div>
        <div class="verify-actions">
          <el-upload
            action=""
            :auto-upload="false"
            :show-file-list="true"
            :limit="1"
            :on-change="(file, list) => onVerifyFileChange(att.attachment_id, file, list)"
            :on-remove="() => onVerifyFileRemove(att.attachment_id)"
            :file-list="verifyFileList[att.attachment_id] || []"
          >
            <el-button size="small">选择本地文件</el-button>
          </el-upload>
          <el-button
            size="small"
            type="primary"
            :loading="verifyLoading[att.attachment_id]"
            :disabled="!verifyFiles[att.attachment_id]"
            style="margin-left: 8px;"
            @click="computeAndVerify(att)"
          >
            计算哈希并校验
          </el-button>
        </div>
        <div v-if="verifyResults[att.attachment_id]" class="verify-result">
          <div>本地计算 sha256：<span class="mono">{{ verifyResults[att.attachment_id].computed }}</span></div>
          <el-tag
            :type="verifyResults[att.attachment_id].match ? 'success' : 'danger'"
            size="small"
            style="margin-top: 6px;"
          >
            {{ verifyResults[att.attachment_id].match ? '校验通过：文件未被篡改' : '校验失败：哈希不一致，文件可能已被修改' }}
          </el-tag>
        </div>
      </div>
    </div>

    <el-form v-else ref="form" v-loading="loading" :model="form" :rules="rules" label-width="120px">

      <el-form-item label="设备名称：" prop="device_name">
        <el-input v-model="form.device_name" placeholder="请输入设备名称" />
      </el-form-item>

      <el-form-item label="设备类型：" prop="device_type">
        <el-input v-model="form.device_type" placeholder="如：CT/监护仪/超声等" />
      </el-form-item>

      <el-form-item label="设备型号：" prop="device_model">
        <el-input v-model="form.device_model" placeholder="请输入设备型号" />
      </el-form-item>

      <el-form-item label="生产厂商：" prop="manufacturer">
        <el-input v-model="form.manufacturer" placeholder="请输入生产厂商" />
      </el-form-item>

      <el-form-item label="生产地址：" prop="mfg_address">
        <el-input v-model="form.mfg_address" placeholder="请输入生产地址" />
      </el-form-item>

      <el-form-item label="生产时间：" prop="mfg_time">
        <el-date-picker
          v-model="form.mfg_time"
          type="date"
          value-format="yyyy-MM-dd"
          placeholder="选择日期"
          style="width: 100%;"
        />
      </el-form-item>

      <el-form-item label="出厂序列号(SN)：" prop="sn">
        <el-input v-model="form.sn" placeholder="请输入 SN 码" />
      </el-form-item>

      <el-form-item label="设备规格：" prop="specification">
        <el-input v-model="form.specification" placeholder="请输入设备规格" />
      </el-form-item>

      <el-form-item label="使用地点：" prop="use_location">
        <el-input v-model="form.use_location" placeholder="请输入使用地点" />
      </el-form-item>

      <el-form-item label="附件（可选）">
        <el-upload
          class="upload-demo"
          action=""
          :http-request="handleUpload"
          :file-list="fileList"
          :on-change="handleChange"
          :on-remove="handleRemove"
          :before-upload="beforeUpload"
          :limit="5"
          :on-exceed="handleExceed"
          multiple
        >
          <el-button size="small" type="primary">选择文件并上传</el-button>
          <div slot="tip" class="el-upload__tip">单个文件最大 10MB，最多 5 个。文件链下保存，链上仅记录 sha256 与引用。</div>
        </el-upload>
      </el-form-item>

      <el-form-item>
        <el-button type="primary" @click="submit">提交审核</el-button>
        <el-button @click="reset">重置</el-button>
      </el-form-item>
    </el-form>
  </div>
</template>

<script>
import { mapGetters } from 'vuex'
import { submitDeviceBaseInfo, uploadDeviceBaseInfoAttachment, queryMyDeviceBaseInfoSubmission } from '@/api/deviceBaseInfo'

export default {
  name: 'DeviceBaseInfoSubmit',
  data() {
    return {
      loading: false,
      submission: null,
      form: {
        device_name: '',
        device_type: '',
        device_model: '',
        manufacturer: '',
        mfg_address: '',
        mfg_time: '',
        sn: '',
        specification: '',
        use_location: ''
      },
      fileList: [],
      attachments: [],
      verifyFiles: {},
      verifyFileList: {},
      verifyResults: {},
      verifyLoading: {},
      rules: {
        device_name: [{ required: true, message: '设备名称必填', trigger: 'blur' }]
      }
    }
  },
  computed: {
    ...mapGetters(['account_id'])
  },
  created() {
    this.loadMySubmission()
  },
  methods: {
    loadMySubmission() {
      if (!this.account_id) return
      this.loading = true
      queryMyDeviceBaseInfoSubmission({ device_account_id: this.account_id })
        .then((res) => {
          this.submission = res || null
          this.verifyFiles = {}
          this.verifyFileList = {}
          this.verifyResults = {}
          this.verifyLoading = {}
          if (this.submission && this.submission.status !== 'approved') {
            const s = this.submission
            this.form = {
              device_name: s.device_name || '',
              device_type: s.device_type || '',
              device_model: s.device_model || '',
              manufacturer: s.manufacturer || '',
              mfg_address: s.mfg_address || '',
              mfg_time: s.mfg_time || '',
              sn: s.sn || '',
              specification: s.specification || '',
              use_location: s.use_location || ''
            }
            this.attachments = Array.isArray(s.attachments) ? s.attachments : []
            this.fileList = this.attachments.map(a => ({
              name: a.original_name || a.attachment_id,
              attachment_id: a.attachment_id,
              response: a
            }))
          }
        })
        .catch(() => {})
        .finally(() => {
          this.loading = false
        })
    },
    submit() {
      this.$refs.form.validate((valid) => {
        if (!valid) return
        this.$confirm('确认提交并进入管理员审核流程？', '提示', {
          confirmButtonText: '确定',
          cancelButtonText: '取消',
          type: 'warning'
        }).then(() => {
          this.loading = true
          submitDeviceBaseInfo({
            ...this.form,
            submitter_account_id: this.account_id,
            attachments: this.attachments.map(a => ({
              attachment_id: a.attachment_id,
              sha256: a.sha256,
              original_name: a.original_name,
              size: a.size,
              content_type: a.content_type
            }))
          }).then(() => {
            this.loading = false
            this.$message({ type: 'success', message: '提交成功，等待管理员审核' })
            this.loadMySubmission()
          }).catch(() => {
            this.loading = false
          })
        }).catch(() => {})
      })
    },
    reset() {
      this.$refs.form.resetFields()
      this.fileList = []
      this.attachments = []
    },
    beforeUpload(file) {
      const max = 10 * 1024 * 1024
      if (file.size > max) {
        this.$message.error('文件过大（最大 10MB）')
        return false
      }
      return true
    },
    handleExceed() {
      this.$message.warning('最多上传 5 个附件')
    },
    async handleUpload(req) {
      try {
        const fd = new FormData()
        fd.append('file', req.file)
        fd.append('owner_account', this.account_id)
        const meta = await uploadDeviceBaseInfoAttachment(fd)
        this.attachments.push(meta)
        req.onSuccess(meta)
      } catch (e) {
        req.onError(e)
      }
    },
    handleRemove(file) {
      // 只影响本次提交引用，不做链下物理删除（避免误删已被其他业务引用的文件）
      const id = (file.response && file.response.attachment_id) || (file.attachment_id)
      if (!id) return
      this.attachments = this.attachments.filter(a => a.attachment_id !== id)
      this.fileList = this.fileList.filter(f => ((f.response && f.response.attachment_id) || f.attachment_id) !== id)
    },
    handleChange(file, fileList) {
      this.fileList = fileList
    },
    downloadUrl(att) {
      const base = process.env.VUE_APP_BASE_API || ''
      const id = encodeURIComponent(att.attachment_id || '')
      return `${base}/downloadAttachment?attachment_id=${id}`
    },
    onVerifyFileChange(attachmentId, file, fileList) {
      this.$set(this.verifyFileList, attachmentId, fileList.slice(-1))
      const raw = file.raw || (fileList[0] && fileList[0].raw)
      this.$set(this.verifyFiles, attachmentId, raw || null)
      this.$delete(this.verifyResults, attachmentId)
    },
    onVerifyFileRemove(attachmentId) {
      this.$set(this.verifyFileList, attachmentId, [])
      this.$set(this.verifyFiles, attachmentId, null)
      this.$delete(this.verifyResults, attachmentId)
    },
    async sha256File(file) {
      const buf = await file.arrayBuffer()
      const hashBuffer = await window.crypto.subtle.digest('SHA-256', buf)
      const hashArray = Array.from(new Uint8Array(hashBuffer))
      return hashArray.map(b => b.toString(16).padStart(2, '0')).join('')
    },
    async computeAndVerify(att) {
      const id = att.attachment_id
      const file = this.verifyFiles[id]
      if (!file) {
        this.$message.warning('请先选择本地文件')
        return
      }
      this.$set(this.verifyLoading, id, true)
      try {
        const computed = await this.sha256File(file)
        const expected = (att.sha256 || '').toLowerCase()
        const match = computed === expected
        this.$set(this.verifyResults, id, { computed, match })
        if (match) {
          this.$message.success('校验通过，文件未被篡改')
        } else {
          this.$message.error('校验失败，哈希与链上记录不一致')
        }
      } catch (e) {
        this.$message.error('计算哈希失败，请换用较新的浏览器重试')
      } finally {
        this.$set(this.verifyLoading, id, false)
      }
    }
  }
}
</script>

<style scoped>
.mb12 {
  margin-bottom: 12px;
}

.kv-card {
  border: 1px solid #EBEEF5;
  border-radius: 4px;
  padding: 12px 14px;
  background: #fff;
}
.kv-row {
  display: flex;
  padding: 8px 0;
  border-bottom: 1px dashed #EBEEF5;
}
.kv-row:last-child {
  border-bottom: none;
}
.k {
  width: 140px;
  color: #606266;
  flex: 0 0 auto;
}
.v {
  color: #303133;
  flex: 1 1 auto;
  word-break: break-all;
}
.mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, "Liberation Mono", "Courier New", monospace;
}
.kv-attachments {
  margin-top: 6px;
}
.att-row {
  padding: 8px 0;
  border-top: 1px solid #F2F6FC;
}
.att-hash {
  margin-top: 4px;
  color: #909399;
  word-break: break-all;
}

.verify-card {
  margin-top: 16px;
  border: 1px solid #DCDFE6;
  border-radius: 4px;
  padding: 14px 16px;
  background: #F5F7FA;
}
.verify-title {
  font-size: 15px;
  font-weight: 600;
  color: #303133;
  margin-bottom: 8px;
}
.verify-desc {
  margin: 0 0 12px;
  font-size: 13px;
  color: #606266;
  line-height: 1.5;
}
.verify-row {
  padding: 12px;
  margin-bottom: 10px;
  border: 1px solid #EBEEF5;
  border-radius: 4px;
  background: #fff;
}
.verify-row:last-child {
  margin-bottom: 0;
}
.verify-att-name {
  font-weight: 500;
  color: #303133;
  margin-bottom: 6px;
}
.verify-expected {
  font-size: 12px;
  color: #909399;
  word-break: break-all;
  margin-bottom: 10px;
}
.verify-actions {
  display: flex;
  align-items: flex-start;
  flex-wrap: wrap;
}
.verify-result {
  margin-top: 10px;
  font-size: 13px;
  color: #606266;
  word-break: break-all;
}
</style>

