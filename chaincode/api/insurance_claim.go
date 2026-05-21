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

// CreateInsuranceClaim 创建保险理赔申请
func CreateInsuranceClaim(stub shim.ChaincodeStubInterface, args []string) pb.Response {
	if len(args) != 3 {
		return shim.Error("参数个数不满足")
	}
	inspectionRecordID := args[0]
	deviceID := args[1]
	status := model.InsuranceStatusConstant()[args[2]]

	if inspectionRecordID == "" || deviceID == "" || status == "" {
		return shim.Error("参数存在空值")
	}

	resultsAccount, err := utils.GetStateByPartialCompositeKeys(stub, model.AccountV2Key, []string{deviceID})
	if err != nil || len(resultsAccount) != 1 {
		return shim.Error(fmt.Sprintf("操作人权限验证失败%s", err))
	}

	record := &model.InsuranceClaim{
		ID:               stub.GetTxID()[:16],
		InspectionRecord: inspectionRecordID,
		Device:           deviceID,
		Status:           status,
		Created:          time.Now().Format("2006-01-02 15:04:05"),
	}

	if err := utils.WriteLedger(record, stub, model.InsuranceClaimKey, []string{record.Device, record.ID}); err != nil {
		return shim.Error(fmt.Sprintf("%s", err))
	}
	recordByte, err := json.Marshal(record)
	if err != nil {
		return shim.Error(fmt.Sprintf("序列化成功创建的信息出错: %s", err))
	}
	return shim.Success(recordByte)
}

// QueryInsuranceClaim 查询保险理赔
func QueryInsuranceClaim(stub shim.ChaincodeStubInterface, args []string) pb.Response {
	var list []model.InsuranceClaim
	results, err := utils.GetStateByPartialCompositeKeys2(stub, model.InsuranceClaimKey, args)
	if err != nil {
		return shim.Error(fmt.Sprintf("%s", err))
	}
	for _, v := range results {
		if v != nil {
			var p model.InsuranceClaim
			if err := json.Unmarshal(v, &p); err != nil {
				return shim.Error(fmt.Sprintf("QueryInsuranceClaim-反序列化出错: %s", err))
			}
			list = append(list, p)
		}
	}
	out, err := json.Marshal(list)
	if err != nil {
		return shim.Error(fmt.Sprintf("QueryInsuranceClaim-序列化出错: %s", err))
	}
	return shim.Success(out)
}

// UpdateInsuranceClaim 更新理赔状态（保险机构）
func UpdateInsuranceClaim(stub shim.ChaincodeStubInterface, args []string) pb.Response {
	if len(args) != 4 {
		return shim.Error("参数个数不满足")
	}
	claimID := args[0]
	insuranceID := args[1]
	status := args[2]
	deviceID := args[3]

	if claimID == "" || status == "" {
		return shim.Error("参数存在空值")
	}

	resultsAccount, err := utils.GetStateByPartialCompositeKeys(stub, model.AccountV2Key, []string{insuranceID})
	if err != nil || len(resultsAccount) != 1 {
		return shim.Error(fmt.Sprintf("操作人权限验证失败%s", err))
	}

	var claim model.InsuranceClaim
	results, err := utils.GetStateByPartialCompositeKeys2(stub, model.InsuranceClaimKey, []string{deviceID, claimID})
	if err != nil {
		return shim.Error(fmt.Sprintf("%s", err))
	}
	if len(results) == 0 {
		return shim.Error("未找到理赔记录")
	}
	if err = json.Unmarshal(results[0], &claim); err != nil {
		return shim.Error(fmt.Sprintf("UpdateInsuranceClaim-反序列化出错: %s", err))
	}

	claim.Status = model.InsuranceStatusConstant()[status]

	if err := utils.WriteLedger(claim, stub, model.InsuranceClaimKey, []string{claim.Device, claim.ID}); err != nil {
		return shim.Error(fmt.Sprintf("%s", err))
	}

	recordByte, err := json.Marshal(claim)
	if err != nil {
		return shim.Error(fmt.Sprintf("序列化成功创建的信息出错: %s", err))
	}
	return shim.Success(recordByte)
}

// DeleteInsuranceClaim 删除理赔记录（保险机构）
func DeleteInsuranceClaim(stub shim.ChaincodeStubInterface, args []string) pb.Response {
	if len(args) != 4 {
		return shim.Error("参数个数不满足")
	}
	claimID := args[0]
	insuranceID := args[1]
	status := args[2]
	deviceID := args[3]

	if claimID == "" || status == "" {
		return shim.Error("参数存在空值")
	}

	resultsAccount, err := utils.GetStateByPartialCompositeKeys(stub, model.AccountV2Key, []string{insuranceID})
	if err != nil || len(resultsAccount) != 1 {
		return shim.Error(fmt.Sprintf("操作人权限验证失败%s", err))
	}

	var claim model.InsuranceClaim
	results, err := utils.GetStateByPartialCompositeKeys2(stub, model.InsuranceClaimKey, []string{deviceID, claimID})
	if err != nil {
		return shim.Error(fmt.Sprintf("%s", err))
	}
	if len(results) == 0 {
		return shim.Error("未找到理赔记录")
	}
	if err = json.Unmarshal(results[0], &claim); err != nil {
		return shim.Error(fmt.Sprintf("DeleteInsuranceClaim-反序列化出错: %s", err))
	}

	if err := utils.DelLedger(stub, model.InsuranceClaimKey, []string{claim.Device, claim.ID}); err != nil {
		return shim.Error(fmt.Sprintf("%s", err))
	}

	return shim.Success(results[0])
}
