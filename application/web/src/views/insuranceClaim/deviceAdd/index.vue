<template>
  <div class="app-container">
    <el-form ref="ruleForm" v-loading="loading" :model="ruleForm" :rules="rules" label-width="100px">

      <el-form-item label="检测单" prop="inspection_record">
        <el-select v-model="ruleForm.inspection_record" placeholder="请选择检测单" @change="selectInspection">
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


      <el-form-item>
        <el-button type="primary" @click="submitForm('ruleForm')">立即创建</el-button>
        <el-button @click="resetForm('ruleForm')">重置</el-button>
      </el-form-item>
    </el-form>
  </div>
</template>

<script>
import { mapGetters } from 'vuex'
import { createInsuranceClaim } from '@/api/insuranceClaim'
import { queryInspectionRecordList } from '@/api/inspectionRecord'

export default {
  name: 'DeviceAddInsuranceClaim',
  data() {
    return {
      ruleForm: {
        inspection_record: '',
        status: 'processing'
      },
      inspectionList: [],
      rules: {},
      loading: false
    }
  },
  computed: {
    ...mapGetters([
      'account_id',
      'account_name'
    ])
  },
  created() {
    queryInspectionRecordList({ device: this.account_id }).then(response => {
      this.inspectionList = response || []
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
            createInsuranceClaim({
              device: this.account_id,
              inspection_record: this.ruleForm.inspection_record,
              status: this.ruleForm.status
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
    selectInspection(id) {
      this.ruleForm.inspection_record = id
    }
  }
}
</script>

<style scoped>
</style>
