<template>
  <span class="account-delete-wrap">
    <el-tooltip :disabled="!isSelf" content="不能删除当前登录账户" placement="top">
      <span>
        <el-button
          type="danger"
          plain
          size="mini"
          icon="el-icon-delete"
          :disabled="isSelf"
          @click="onClick"
        >
          删除
        </el-button>
      </span>
    </el-tooltip>
  </span>
</template>

<script>
import { MessageBox } from 'element-ui'
import { deleteAccountV2 } from '@/api/accountV2'

const SEED_ACCOUNT_IDS = new Set([
  '0feceb66ffc1',
  '1feceb66ffc1',
  '2b86b273ff31',
  '34735e3a261e',
  '4e17408561be',
  '5b227771d4dd',
  '6f2d121de37b'
])

export default {
  name: 'AccountDeleteButton',
  props: {
    account: {
      type: Object,
      required: true
    },
    operator: {
      type: String,
      required: true
    }
  },
  computed: {
    isSeedAccount() {
      return this.account && SEED_ACCOUNT_IDS.has(this.account.account_id)
    },
    isSelf() {
      return this.account && this.account.account_id === this.operator
    }
  },
  methods: {
    onClick() {
      const name = this.account.account_name || this.account.account_id
      const seedHint = this.isSeedAccount
        ? '【系统内置种子账户】删除后可能导致无法登录或业务异常，请仅在测试环境操作。'
        : ''
      MessageBox.confirm(
        `${seedHint}确定从链上删除用户「${name}」（${this.account.account_id}）？此操作不可恢复。`,
        '删除用户',
        {
          confirmButtonText: '仍要删除',
          cancelButtonText: '取消',
          type: 'warning'
        }
      )
        .then(() =>
          deleteAccountV2({
            account_id: this.account.account_id,
            operator: this.operator
          })
        )
        .then(() => {
          this.$message.success('已删除')
          this.$emit('deleted')
        })
        .catch(() => {})
    }
  }
}
</script>

<style scoped>
.account-delete-wrap {
  display: inline-block;
  margin-left: 8px;
}
</style>
