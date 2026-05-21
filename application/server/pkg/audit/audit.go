package audit

import (
	"log"

	bc "application/blockchain"
)

// OperatorUnspecified 请求体未带操作人时的占位（仍写入链上便于检索）
const OperatorUnspecified = "未指定"

const (
	ModuleUser        = "用户"
	ModuleInspection  = "检测"
	ModuleMaintenance = "维修"
	ModuleInsurance   = "保险"
)

const (
	ActionCreate = "创建"
	ActionUpdate = "修改"
	ActionDelete = "删除"
)

// OperatorOrDefault 请求体中的操作人，空则记为未指定
func OperatorOrDefault(operator string) string {
	if operator == "" {
		return OperatorUnspecified
	}
	return operator
}

// Log 业务成功后再写审计；失败仅打日志，不返回给调用方以免掩盖业务结果
// refTxID: 业务交易ID（可为空）。用于在审计页直接回看业务正文。
func Log(operator, action, module, objectID, refTxID string) {
	if objectID == "" {
		return
	}
	if operator == "" {
		operator = OperatorUnspecified
	}
	args := [][]byte{[]byte(operator), []byte(action), []byte(module), []byte(objectID)}
	if refTxID != "" {
		args = append(args, []byte(refTxID))
	}
	_, err := bc.ChannelExecute("createAuditLog", args)
	if err != nil {
		log.Printf("[audit] createAuditLog failed: %v", err)
	}
}
