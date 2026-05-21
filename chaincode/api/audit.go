package api

import (
	"chaincode/model"
	"chaincode/pkg/utils"
	"encoding/json"
	"fmt"
	"time"

	"github.com/hyperledger/fabric/core/chaincode/shim"
	pb "github.com/hyperledger/fabric/protos/peer"
)

// CreateAuditLog 写入审计日志（复合键 operator + 日志 id）
func CreateAuditLog(stub shim.ChaincodeStubInterface, args []string) pb.Response {
	if len(args) != 4 && len(args) != 5 {
		return shim.Error("参数错误：需要 4 或 5 个参数")
	}
	operator := args[0]
	action := args[1]
	module := args[2]
	objectID := args[3]
	refTxID := ""
	if len(args) == 5 {
		refTxID = args[4]
	}
	if objectID == "" {
		return shim.Error("object_id 不能为空")
	}
	txID := stub.GetTxID()
	now := time.Now().Format("2006-01-02 15:04:05")
	rec := &model.AuditLog{
		ID:        txID[:16],
		Operator:  operator,
		Action:    action,
		Module:    module,
		ObjectID:  objectID,
		Timestamp: now,
		TxID:      txID,
		RefTxID:   refTxID,
	}
	if err := utils.WriteLedger(rec, stub, model.AuditLogKey, []string{rec.Operator, rec.ID}); err != nil {
		return shim.Error("审计日志保存失败：" + err.Error())
	}
	out, err := json.Marshal(rec)
	if err != nil {
		return shim.Error(err.Error())
	}
	return shim.Success(out)
}

// QueryAuditLogs 查询全部审计日志
func QueryAuditLogs(stub shim.ChaincodeStubInterface, args []string) pb.Response {
	if len(args) != 0 {
		return shim.Error("queryAuditLogs: 仅支持无参数查询全部")
	}
	results, err := utils.GetStateByPartialCompositeKeys2(stub, model.AuditLogKey, []string{})
	if err != nil {
		return shim.Error(fmt.Sprintf("%s", err))
	}
	list := make([]model.AuditLog, 0)
	for _, v := range results {
		if v == nil {
			continue
		}
		var p model.AuditLog
		if err := json.Unmarshal(v, &p); err != nil {
			return shim.Error(fmt.Sprintf("QueryAuditLogs-反序列化: %s", err))
		}
		list = append(list, p)
	}
	out, err := json.Marshal(list)
	if err != nil {
		return shim.Error(fmt.Sprintf("QueryAuditLogs-序列化: %s", err))
	}
	return shim.Success(out)
}
