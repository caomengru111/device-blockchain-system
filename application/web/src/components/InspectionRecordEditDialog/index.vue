<template>
  <el-dialog
    title="修改检测记录"
    :visible.sync="dialogVisible"
    width="520px"
    append-to-body
    :close-on-click-modal="false"
    @closed="onClosed"
  >
    <el-form
      v-if="record"
      ref="formRef"
      :model="form"
      :rules="rules"
      label-width="100px"
      class="edit-form"
    >
      <el-form-item label="检测单ID">
        <el-input :value="record.id" disabled />
      </el-form-item>
      <el-form-item label="检测结果" prop="inspection_result">
        <el-input
          v-model="form.inspection_result"
          type="textarea"
          :rows="4"
          maxlength="2000"
          show-word-limit
          placeholder="请输入检测结果"
        />
      </el-form-item>
      <el-form-item label="备注" prop="remark">
        <el-input
          v-model="form.remark"
          type="textarea"
          :rows="3"
          maxlength="1000"
          show-word-limit
          placeholder="备注（可选）"
        />
      </el-form-item>
    </el-form>
    <div slot="footer" class="dialog-footer">
      <el-button @click="dialogVisible = false">取 消</el-button>
      <el-button type="primary" :loading="submitting" @click="submit">保 存</el-button>
    </div>
  </el-dialog>
</template>

<script>
import { mapGetters } from 'vuex'
import { updateInspectionRecord } from '@/api/inspectionRecord'

export default {
  name: 'InspectionRecordEditDialog',
  props: {
    visible: {
      type: Boolean,
      default: false
    },
    record: {
      type: Object,
      default: null
    }
  },
  data() {
    return {
      submitting: false,
      form: {
        inspection_result: '',
        remark: ''
      },
      rules: {
        inspection_result: [
          { required: true, message: '请填写检测结果', trigger: 'blur' }
        ]
      }
    }
  },
  computed: {
    ...mapGetters(['account_id']),
    dialogVisible: {
      get() {
        return this.visible
      },
      set(v) {
        this.$emit('update:visible', v)
      }
    }
  },
  watch: {
    visible(val) {
      if (val && this.record) {
        this.form = {
          inspection_result: this.record.inspection_result || '',
          remark: this.record.remark || ''
        }
        this.$nextTick(() => {
          if (this.$refs.formRef) {
            this.$refs.formRef.clearValidate()
          }
        })
      }
    }
  },
  methods: {
    onClosed() {
      this.submitting = false
      if (this.$refs.formRef) {
        this.$refs.formRef.resetFields()
      }
    },
    submit() {
      if (!this.record || !this.$refs.formRef) return
      this.$refs.formRef.validate(valid => {
        if (!valid) return
        this.submitting = true
        updateInspectionRecord({
          device: this.record.device,
          id: this.record.id,
          inspection_result: this.form.inspection_result.trim(),
          remark: (this.form.remark || '').trim(),
          operator: this.account_id
        })
          .then(() => {
            this.$message.success('修改成功')
            this.dialogVisible = false
            this.$emit('success')
          })
          .finally(() => {
            this.submitting = false
          })
      })
    }
  }
}
</script>

<style scoped>
.edit-form {
  padding-right: 8px;
}
.dialog-footer {
  text-align: right;
}
</style>
