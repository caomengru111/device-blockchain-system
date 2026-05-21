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

// CreateMaintenanceOrder 创建维修/保养订单
func CreateMaintenanceOrder(stub shim.ChaincodeStubInterface, args []string) pb.Response {
	if len(args) != 5 {
		return shim.Error("参数个数不满足")
	}
	deviceName := args[0]
	quantity := args[1]
	inspectionRecordID := args[2]
	deviceID := args[3]
	maintenanceOrgID := args[4]

	if deviceName == "" || quantity == "" || inspectionRecordID == "" || deviceID == "" || maintenanceOrgID == "" {
		return shim.Error("参数存在空值")
	}

	resultsAccount, err := utils.GetStateByPartialCompositeKeys(stub, model.AccountV2Key, []string{maintenanceOrgID})
	if err != nil || len(resultsAccount) != 1 {
		return shim.Error(fmt.Sprintf("操作人权限验证失败%s", err))
	}

	record := &model.MaintenanceOrder{
		ID:               stub.GetTxID()[:16],
		DeviceName:       deviceName,
		Quantity:         quantity,
		InspectionRecord: inspectionRecordID,
		Device:           deviceID,
		MaintenanceOrg:   maintenanceOrgID,
		Created:          time.Now().Format("2006-01-02 15:04:05"),
	}

	if err := utils.WriteLedger(record, stub, model.MaintenanceOrderKey, []string{record.Device, record.MaintenanceOrg, record.ID}); err != nil {
		return shim.Error(fmt.Sprintf("%s", err))
	}
	recordByte, err := json.Marshal(record)
	if err != nil {
		return shim.Error(fmt.Sprintf("序列化成功创建的信息出错: %s", err))
	}
	return shim.Success(recordByte)
}

// UpdateMaintenanceOrder 修改维修订单（复合键与 Create 一致：MaintenanceOrderKey + device + maintenance_org + id）
func UpdateMaintenanceOrder(stub shim.ChaincodeStubInterface, args []string) pb.Response {
	if len(args) != 6 {
		return shim.Error("参数个数不满足，需要 6 个")
	}

	deviceID := args[0]
	maintenanceOrgID := args[1]
	id := args[2]
	deviceName := args[3]
	quantity := args[4]
	remark := args[5]

	if deviceID == "" || maintenanceOrgID == "" || id == "" || deviceName == "" || quantity == "" {
		return shim.Error("设备、机构、ID、项目名称、数量不能为空")
	}

	compositeKey, err := stub.CreateCompositeKey(model.MaintenanceOrderKey, []string{deviceID, maintenanceOrgID, id})
	if err != nil {
		return shim.Error(fmt.Sprintf("创建主键失败: %s", err))
	}
	data, err := stub.GetState(compositeKey)
	if err != nil || data == nil {
		return shim.Error("维修订单不存在")
	}

	var order model.MaintenanceOrder
	if err := json.Unmarshal(data, &order); err != nil {
		return shim.Error("订单解析失败：" + err.Error())
	}

	order.DeviceName = deviceName
	order.Quantity = quantity
	order.MaintenanceOrg = maintenanceOrgID
	order.Remark = remark

	newBytes, err := json.Marshal(order)
	if err != nil {
		return shim.Error("序列化失败")
	}
	if err := stub.PutState(compositeKey, newBytes); err != nil {
		return shim.Error("修改保存失败：" + err.Error())
	}
	return shim.Success(newBytes)
}

// DeleteMaintenanceOrder 删除维修订单（复合键与写入一致）
func DeleteMaintenanceOrder(stub shim.ChaincodeStubInterface, args []string) pb.Response {
	if len(args) != 3 {
		return shim.Error("必须传入设备、维修机构与订单ID")
	}
	if args[0] == "" || args[1] == "" || args[2] == "" {
		return shim.Error("设备、机构或订单ID为空")
	}
	if err := utils.DelLedger(stub, model.MaintenanceOrderKey, []string{args[0], args[1], args[2]}); err != nil {
		return shim.Error(fmt.Sprintf("%s", err))
	}
	return shim.Success([]byte("删除成功"))
}

// QueryMaintenanceOrder 返回全部维修订单（无参数）。
// 按 device / maintenance_org 的过滤在 application server 完成，避免 Fabric 链码参数对空串、"*" 等
// 在传递过程中被丢弃或错位。
func QueryMaintenanceOrder(stub shim.ChaincodeStubInterface, args []string) pb.Response {
	if len(args) != 0 {
		return shim.Error("queryMaintenanceOrder: 仅支持无参数调用（查询全部）")
	}
	results, err := utils.GetStateByPartialCompositeKeys2(stub, model.MaintenanceOrderKey, []string{})
	if err != nil {
		return shim.Error(fmt.Sprintf("%s", err))
	}
	list := make([]model.MaintenanceOrder, 0)
	for _, v := range results {
		if v == nil {
			continue
		}
		var p model.MaintenanceOrder
		if err := json.Unmarshal(v, &p); err != nil {
			return shim.Error(fmt.Sprintf("QueryMaintenanceOrder-反序列化出错: %s", err))
		}
		list = append(list, p)
	}
	out, err := json.Marshal(list)
	if err != nil {
		return shim.Error(fmt.Sprintf("QueryMaintenanceOrder-序列化出错: %s", err))
	}
	return shim.Success(out)
}
