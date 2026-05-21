package api

import (
	"chaincode/model"
	"chaincode/pkg/utils"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/hyperledger/fabric/core/chaincode/shim"
	pb "github.com/hyperledger/fabric/protos/peer"
)

// CreateInspectionRecord 创建检测记录（检测员/管理员）
func CreateInspectionRecord(stub shim.ChaincodeStubInterface, args []string) pb.Response {
	if len(args) != 7 {
		return shim.Error("参数个数不满足")
	}
	inspectorID := args[0]
	deviceID := args[1]
	inspectionResult := args[2]
	deviceName := args[3]
	quantity := args[4]
	inspectionOrgID := args[5]
	remark := args[6]
	if inspectorID == "" || deviceID == "" || inspectionResult == "" || deviceName == "" || quantity == "" || inspectionOrgID == "" {
		return shim.Error("参数存在空值")
	}

	var items []model.DeviceInfo
	names := strings.Split(deviceName, ",")
	qtys := strings.Split(quantity, ",")
	for i, v := range names {
		items = append(items, model.DeviceInfo{
			DeviceName: v,
			Quantity:   qtys[i],
		})
	}

	resultsAccount, err := utils.GetStateByPartialCompositeKeys(stub, model.AccountV2Key, []string{inspectorID})
	if err != nil || len(resultsAccount) != 1 {
		return shim.Error(fmt.Sprintf("操作人权限验证失败%s", err))
	}
	var account model.AccountV2
	if err = json.Unmarshal(resultsAccount[0], &account); err != nil {
		return shim.Error(fmt.Sprintf("查询操作人信息-反序列化出错: %s", err))
	}
	if account.AccountName != "检测员" && account.AccountName != "管理员" {
		return shim.Error("操作人权限不足")
	}

	resultsDevice, err := utils.GetStateByPartialCompositeKeys(stub, model.AccountV2Key, []string{deviceID})
	if err != nil || len(resultsDevice) != 1 {
		return shim.Error(fmt.Sprintf("设备信息验证失败%s", err))
	}

	rec := &model.InspectionRecord{
		ID:               stub.GetTxID()[:16],
		Device:           deviceID,
		InspectionResult: inspectionResult,
		DeviceInfo:       items,
		Inspector:        inspectorID,
		InspectionOrg:    inspectionOrgID,
		Created:          time.Now().Format("2006-01-02 15:04:05"),
		Remark:           remark,
	}
	if err := utils.WriteLedger(rec, stub, model.InspectionRecordKey, []string{rec.Device, rec.ID}); err != nil {
		return shim.Error(fmt.Sprintf("%s", err))
	}
	out, err := json.Marshal(rec)
	if err != nil {
		return shim.Error(fmt.Sprintf("序列化成功创建的信息出错: %s", err))
	}
	return shim.Success(out)
}

// UpdateInspectionRecord 修改检测记录（检测员/管理员；与 Create 相同复合键：InspectionRecordKey + device + id）
func UpdateInspectionRecord(stub shim.ChaincodeStubInterface, args []string) pb.Response {
	if len(args) != 5 {
		return shim.Error("参数数量错误")
	}
	deviceID := args[0]
	id := args[1]
	newResult := args[2]
	newRemark := args[3]
	operatorID := args[4]
	if deviceID == "" || id == "" || operatorID == "" {
		return shim.Error("设备ID、记录ID或操作人不能为空")
	}

	resultsAccount, err := utils.GetStateByPartialCompositeKeys(stub, model.AccountV2Key, []string{operatorID})
	if err != nil || len(resultsAccount) != 1 {
		return shim.Error(fmt.Sprintf("操作人权限验证失败%s", err))
	}
	var account model.AccountV2
	if err = json.Unmarshal(resultsAccount[0], &account); err != nil {
		return shim.Error(fmt.Sprintf("查询操作人信息-反序列化出错: %s", err))
	}
	if account.AccountName != "检测员" && account.AccountName != "管理员" {
		return shim.Error("操作人权限不足")
	}

	compositeKey, err := stub.CreateCompositeKey(model.InspectionRecordKey, []string{deviceID, id})
	if err != nil {
		return shim.Error(fmt.Sprintf("创建主键失败: %s", err))
	}
	data, err := stub.GetState(compositeKey)
	if err != nil || data == nil {
		return shim.Error("记录不存在")
	}

	var rec model.InspectionRecord
	if err = json.Unmarshal(data, &rec); err != nil {
		return shim.Error("解析失败")
	}

	rec.InspectionResult = newResult
	rec.Remark = newRemark

	newData, err := json.Marshal(rec)
	if err != nil {
		return shim.Error("序列化失败")
	}
	if err = stub.PutState(compositeKey, newData); err != nil {
		return shim.Error("修改失败")
	}

	return shim.Success(newData)
}

// DeleteInspectionRecord 删除检测记录（复合键与写入一致）
func DeleteInspectionRecord(stub shim.ChaincodeStubInterface, args []string) pb.Response {
	if len(args) != 2 {
		return shim.Error("必须传入设备ID与记录ID")
	}
	if args[0] == "" || args[1] == "" {
		return shim.Error("设备ID或记录ID为空")
	}
	if err := utils.DelLedger(stub, model.InspectionRecordKey, []string{args[0], args[1]}); err != nil {
		return shim.Error(fmt.Sprintf("%s", err))
	}

	return shim.Success([]byte("删除成功"))
}
// QueryInspectionRecord 查询检测记录（可按设备部分键筛选）
func QueryInspectionRecord(stub shim.ChaincodeStubInterface, args []string) pb.Response {
	var list []model.InspectionRecord
	results, err := utils.GetStateByPartialCompositeKeys2(stub, model.InspectionRecordKey, args)
	if err != nil {
		return shim.Error(fmt.Sprintf("%s", err))
	}
	for _, v := range results {
		if v != nil {
			var p model.InspectionRecord
			if err := json.Unmarshal(v, &p); err != nil {
				return shim.Error(fmt.Sprintf("QueryInspectionRecord-反序列化出错: %s", err))
			}
			list = append(list, p)
		}
	}
	out, err := json.Marshal(list)
	if err != nil {
		return shim.Error(fmt.Sprintf("QueryInspectionRecord-序列化出错: %s", err))
	}
	return shim.Success(out)
}

// QueryDevice 查询设备档案账本（旧 Patient，预留）
func QueryDevice(stub shim.ChaincodeStubInterface, args []string) pb.Response {
	var list []model.Device
	results, err := utils.GetStateByPartialCompositeKeys2(stub, model.DeviceKey, args)
	if err != nil {
		return shim.Error(fmt.Sprintf("%s", err))
	}
	for _, v := range results {
		if v != nil {
			var p model.Device
			if err := json.Unmarshal(v, &p); err != nil {
				return shim.Error(fmt.Sprintf("QueryDevice-反序列化出错: %s", err))
			}
			list = append(list, p)
		}
	}
	out, err := json.Marshal(list)
	if err != nil {
		return shim.Error(fmt.Sprintf("QueryDevice-序列化出错: %s", err))
	}
	return shim.Success(out)
}
