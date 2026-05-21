<template>
  <div class="container">
    <el-alert
      type="success"
    >
      <p>账户ID: {{ account_id }}</p>
      <p>用户名: {{ account_name }}</p>

    </el-alert>
    <div v-if="claimList.length==0" style="text-align: center;">
      <el-alert
        title="查询不到数据"
        type="warning"
      />
    </div>
    <el-row v-loading="loading" :gutter="20">
      <el-col v-for="(val,index) in claimList" :key="index" :span="6" :offset="1">
        <el-card class="claim-card">
          <div slot="header" class="clearfix">
            理赔状态:
            <span :style="{ color: getStatusColor(val.status) }">{{ val.status }}</span>
          </div>

          <div class="item">
            <el-tag>理赔记录ID: </el-tag>
            <span style="margin-left: 5px;">{{ val.id }}</span>
          </div>
          <div class="item">
            <el-tag type="success">检测单ID: </el-tag>
            <span style="margin-left: 5px;">{{ val.inspection_record }}</span>
          </div>
          <div class="item">
            <el-tag type="warning">设备ID: </el-tag>
            <span style="margin-left: 5px;">{{ val.device }}</span>
          </div>
          <div class="item">
            <el-tag type="info">创建时间: </el-tag>
            <span style="margin-left: 5px;">{{ val.created }}</span>
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script>
import { mapGetters } from 'vuex'
import { queryInsuranceClaimList } from '@/api/insuranceClaim'

export default {
  name: 'InsuranceClaimMine',
  data() {
    return {
      loading: true,
      claimList: []
    }
  },
  computed: {
    ...mapGetters([
      'account_id',
      'roles',
      'account_name'
    ])
  },
  created() {
    queryInsuranceClaimList({ device: this.account_id }).then(response => {
      if (response !== null) {
        this.claimList = response
      }
      this.loading = false
    }).catch(_ => {
      this.loading = false
    })
  },
  methods: {
    getStatusColor(status) {
      if (status === '处理中') {
        return 'blue'
      } else if (status === '已通过') {
        return 'green'
      } else {
        return 'red'
      }
    }
  }
}

</script>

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
  .claim-card {
    width: 280px;
    height: 300px;
    margin: 18px;
  }
</style>
