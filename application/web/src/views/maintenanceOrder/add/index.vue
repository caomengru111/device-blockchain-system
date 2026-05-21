<template>
  <div class="app-container">
    <el-form ref="ruleForm" v-loading="loading" :model="ruleForm" :rules="rules" label-width="120px">

      <el-form-item label="设备" prop="device">
        <el-select v-model="ruleForm.device" placeholder="请选择设备" @change="selectGetDevice">
          <el-option
            v-for="item in accountList"
            :key="item.account_id"
            :label="item.account_name"
            :value="item.account_id"
          >
            <span style="float: left">{{ item.account_name }}</span>
            <span style="float: right; color: #8492a6; font-size: 13px">{{ item.account_id }}</span>
          </el-option>
        </el-select>
      </el-form-item>

      <el-form-item label="检测单" prop="inspection_record">
        <el-select v-model="ruleForm.inspection_record" placeholder="请选择检测单" :disabled="!ruleForm.device" @change="selectInspection">
          <el-option
            v-for="item in inspectionList"
            :key="item.id"
            :label="item.inspection_result"
            :value="item.id"
          >
            <span style="float: left">{{ item.id }}</span>
            <span style="float: right; color: #8492a6; font-size: 13px">{{ item.inspection_result }}</span>
          </el-option>
        </el-select>
      </el-form-item>

      <el-form-item label="保养/维修项目" prop="device_name">
        <el-input v-model="ruleForm.device_name" style="width: 197px" />
      </el-form-item>
      <el-form-item label="更换零件数量" prop="quantity">
        <el-input-number v-model="ruleForm.quantity" :precision="0" :step="1" :min="1" style="width: 197px" />
      </el-form-item>

      <el-form-item>
        <el-button type="primary" @click="submitForm('ruleForm')">立即创建</el-button>
        <el-button @click="resetForm('ruleForm')">重置</el-button>
      </el-form-item>
    </el-form>
  </div>
</template>

<script>
import { mapGetters } from 'vuex'
import { queryAccountList } from '@/api/accountV2'
import { queryInspectionRecordList } from '@/api/inspectionRecord'
import { createMaintenanceOrder } from '@/api/maintenanceOrder'

export default {
  name: 'AddMaintenanceOrder',
  data() {
    return {
      ruleForm: {
        device: '',
        inspection_record: '',
        device_name: '',
        quantity: '',
        maintenance_org: ''
      },
      accountList: [],
      inspectionList: [],
      rules: {
        device: [
          { required: true, message: '请选择设备', trigger: 'change' }
        ]
      },
      loading: false
    }
  },
  computed: {
    ...mapGetters([
      'account_id'
    ])
  },
  created() {
    queryAccountList().then(response => {
      if (response !== null) {
        this.accountList = response.filter(item =>
          /设备$/.test(item.account_name)
        )
      }
    })
  },
  methods: {
    submitForm(formName) {
      this.$refs[formName].validate((valid) => {
        if (valid) {
          this.$confirm('是否立即创建?', '提示', {
            confirmButtonText: '确定',
            cancelButtonText: '取消',
            type: 'success'
          }).then(() => {
            this.loading = true
            createMaintenanceOrder({
              device: this.ruleForm.device,
              inspection_record: this.ruleForm.inspection_record,
              device_name: this.ruleForm.device_name,
              quantity: this.ruleForm.quantity.toString(),
              maintenance_org: this.account_id
            }).then(response => {
              this.loading = false
              if (response !== null) {
                this.$message({
                  type: 'success',
                  message: '创建成功!'
                })
              } else {
                this.$message({
                  type: 'error',
                  message: '创建失败!'
                })
              }
            }).catch(_ => {
              this.loading = false
            })
          }).catch(() => {
            this.loading = false
            this.$message({
              type: 'info',
              message: '已取消创建'
            })
          })
        } else {
          return false
        }
      })
    },
    resetForm(formName) {
      this.$refs[formName].resetFields()
    },
    selectGetDevice(account_id) {
      this.ruleForm.device = account_id
      queryInspectionRecordList({ device: account_id }).then(response => {
        this.inspectionList = response || []
      })
    },
    selectInspection(id) {
      this.ruleForm.inspection_record = id
    }
  }
}
</script>

<style scoped>
</style>
