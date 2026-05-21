<template>
  <div class="container">
    <el-alert type="success">
      <p>账户ID: {{ account_id }}</p>
      <p>用户名: {{ account_name }}</p>
    </el-alert>

    <el-card class="mainPage-card" >
      <div slot="header" class="mainPageHeader" style="text-align: center;">
        项目说明
      </div>

      <div class="mainPageNote">
        <el-tag>系统角色: </el-tag>
        <span style="margin-left: 5px;"> {{ '监管机构、检测员、设备、维修机构、保险机构' }}</span>
      </div><br>

      <div class="mainPageNote">
        <el-tag type="success">检测员功能: </el-tag>
        <span style="margin-left: 5px;"> {{ '创建检测记录、查看检测记录' }}</span>
      </div><br>

      <div class="mainPageNote">
        <el-tag type="warning">设备功能: </el-tag>
        <span style="margin-left: 5px;"> {{ '填写设备信息、查看检测记录、查看维修记录、查看保险理赔记录、发起保险理赔申请、使用智能保险查询功能、查看与自己有关的日志' }}</span>
      </div><br>

      <div class="mainPageNote">
        <el-tag type="success">维修机构功能: </el-tag>
        <span style="margin-left: 5px;"> {{ '查看检测记录、创建维修记录、查看维修记录' }}</span>
      </div><br>

      <div class="mainPageNote">
        <el-tag>保险机构功能: </el-tag>
        <span style="margin-left: 5px;"> {{ '查看检测记录、查看保险理赔记录、创建保险理赔记录、审核设备发起的理赔申请' }}</span>
      </div><br>

      <div class="mainPageNote">
        <el-tag type="danger">监管机构（admin）: </el-tag>
        <span style="margin-left: 5px;"> {{ '查看各类记录、管理用户账户（创建/查询、审核设备信息）、查看审计日志' }}</span>
      </div><br>

    </el-card>


  </div>

</template>


<script>
import { mapGetters } from 'vuex'

export default {
  computed: {
    ...mapGetters([
      'account_id',
      'roles',
      'account_name',
    ])
  },

}
</script>

<style>
  .container p{
    font-size: 15px;
    width: 100%;
    /*text-align: center;*/
    min-height: 100%;
    overflow: hidden;
  }
  .mainPage-card {
    width: 80%;
    height: 400px;
    margin: 18px auto; /* auto可以使其水平居中 */
  }

  .mainPage-card .mainPageHeader {
    text-align: center;
    font-size: 20px;
  }

  .mainPage-card .mainPageNote {
    font-size: 16px;
  }
</style>
