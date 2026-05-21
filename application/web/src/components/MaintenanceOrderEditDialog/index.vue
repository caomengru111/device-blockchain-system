<template>
  <el-dialog
    title="修改维修/保养订单"
    :visible.sync="dialogVisible"
    width="560px"
    append-to-body
    :close-on-click-modal="false"
    @closed="onClosed"
  >
    <el-form
      v-if="record"
      ref="formRef"
      :model="form"
      :rules="rules"
      label-width="120px"
      class="edit-form"
    >
      <el-form-item label="订单ID">
        <el-input :value="record.id" disabled />
      </el-form-item>
      <el-form-item label="设备ID">
        <el-input :value="record.device" disabled />
      </el-form-item>
      <el-form-item label="维修机构">
        <el-input :value="record.maintenance_org" disabled />
      </el-form-item>
      <el-form-item label="检测单ID">
        <el-input :value="record.inspection_record" disabled />
      </el-form-item>
      <el-form-item label="保养/维修项目" prop="device_name">
        <el-input v-model="form.device_name" placeholder="项目名称" />
      </el-form-item>
      <el-form-item label="数量" prop="quantity">
        <el-input-number v-model="qtyNum" :min="1" :precision="0" :step="1" style="width: 100%" />
      </el-form-item>
      <el-form-item label="备注" prop="remark">
        <el-input v-model="form.remark" type="textarea" :rows="3" maxlength="500" show-word-limit placeholder="可选" />
      </el-form-item>
    </el-form>
    <div slot="footer" class="dialog-footer">
      <el-button @click="dialogVisible = false">取 消</el-button>
      <el-button type="primary" :loading="submitting" @click="submit">保 存</el-button>
    </div>
  </el-dialog>
</template>

<script>
import { updateMaintenanceOrder } from '@/api/maintenanceOrder'

export default {
  name: 'MaintenanceOrderEditDialog',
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
        device_name: '',
        quantity: '',
        remark: ''
      },
      rules: {
        device_name: [{ required: true, message: '请填写项目名称', trigger: 'blur' }]
      }
    }
  },
  computed: {
    dialogVisible: {
      get() {
        return this.visible
      },
      set(v) {
        this.$emit('update:visible', v)
      }
    },
    qtyNum: {
      get() {
        const n = parseInt(this.form.quantity, 10)
        return Number.isNaN(n) ? 1 : n
      },
      set(v) {
        this.form.quantity = String(v)
      }
    }
  },
  watch: {
    visible(val) {
      if (val && this.record) {
        const q = this.record.quantity != null ? String(this.record.quantity) : '1'
        this.form = {
          device_name: this.record.device_name || '',
          quantity: q,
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
        updateMaintenanceOrder({
          device: this.record.device,
          maintenance_org: this.record.maintenance_org,
          id: this.record.id,
          device_name: (this.form.device_name || '').trim(),
          quantity: String(this.qtyNum),
          remark: (this.form.remark || '').trim()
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
