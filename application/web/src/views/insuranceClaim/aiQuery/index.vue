<template>
  <div class="app-container">
    <h3 class="page-title">智能报销答疑</h3>
    <el-alert type="success" :closable="false" show-icon>
      <p>账户ID: {{ account_id }}</p>
      <p>用户名: {{ account_name }}</p>
    </el-alert>
    <insurance-rag-panel class="rag-wrap" />
  </div>
</template>

<script>
import { mapGetters } from 'vuex'
import InsuranceRagPanel from '@/components/InsuranceRAGPanel'

export default {
  name: 'InsuranceClaimAIQuery',
  components: { InsuranceRagPanel },
  computed: {
    ...mapGetters(['account_id', 'account_name'])
  }
}
</script>

<style scoped>
.page-title {
  margin: 0 0 16px;
  font-size: 18px;
  font-weight: 600;
  color: #303133;
}
.rag-wrap {
  margin-top: 20px;
}
</style>
