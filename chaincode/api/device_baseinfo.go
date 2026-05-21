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

// CreateDeviceBaseInfo 管理员审核通过后，将设备基础信息写入链上（以设备账号ID为唯一键）
// args:
// 0 device_account_id
// 1 device_name
// 2 device_type
// 3 device_model
// 4 manufacturer
// 5 mfg_address
// 6 mfg_time
// 7 sn
// 8 specification
// 9 use_location
// 10 approved_by (管理员账户 ID)
// 11 attachments_json (可为空；链上仅存 hash + attachment_id)
func CreateDeviceBaseInfo(stub shim.ChaincodeStubInterface, args []string) pb.Response {
	if len(args) != 12 {
		return shim.Error("参数个数不满足")
	}

	deviceAccountID := args[0]
	deviceName := args[1]
	deviceType := args[2]
	deviceModel := args[3]
	manufacturer := args[4]
	mfgAddress := args[5]
	mfgTime := args[6]
	sn := args[7]
	specification := args[8]
	useLocation := args[9]
	approvedBy := args[10]
	attachmentsJSON := args[11]

	if deviceAccountID == "" || approvedBy == "" {
		return shim.Error("device_account_id 与 approved_by 不能为空")
	}

	// 权限校验：必须是管理员
	resultsAccount, err := utils.GetStateByPartialCompositeKeys(stub, model.AccountV2Key, []string{approvedBy})
	if err != nil || len(resultsAccount) != 1 {
		return shim.Error(fmt.Sprintf("操作人权限验证失败%s", err))
	}
	var account model.AccountV2
	if err = json.Unmarshal(resultsAccount[0], &account); err != nil {
		return shim.Error(fmt.Sprintf("查询操作人信息-反序列化出错: %s", err))
	}
	if account.AccountName != "管理员" {
		return shim.Error("操作人权限不足：仅管理员可审核上链")
	}

	// 唯一性校验：同一个设备账号ID不可重复
	exist, err := utils.GetStateByPartialCompositeKeys(stub, model.DeviceBaseInfoKey, []string{deviceAccountID})
	if err != nil {
		return shim.Error(fmt.Sprintf("查询设备基础信息失败: %s", err))
	}
	if len(exist) >= 1 && len(exist[0]) > 0 {
		return shim.Error("设备账号ID已存在，不可重复")
	}

	rec := &model.DeviceBaseInfo{
		DeviceAccountID: deviceAccountID,
		DeviceName:    deviceName,
		DeviceType:    deviceType,
		DeviceModel:   deviceModel,
		Manufacturer:  manufacturer,
		MfgAddress:    mfgAddress,
		MfgTime:       mfgTime,
		SN:            sn,
		Specification: specification,
		UseLocation:   useLocation,
		Attachments:   nil,
		ApprovedBy:    approvedBy,
		ApprovedAt:    time.Now().Format("2006-01-02 15:04:05"),
	}

	if attachmentsJSON != "" {
		var atts []model.AttachmentRef
		if err := json.Unmarshal([]byte(attachmentsJSON), &atts); err != nil {
			return shim.Error(fmt.Sprintf("attachments_json 反序列化失败: %s", err))
		}
		rec.Attachments = atts
	}

	if err := utils.WriteLedger(rec, stub, model.DeviceBaseInfoKey, []string{rec.DeviceAccountID}); err != nil {
		return shim.Error(fmt.Sprintf("%s", err))
	}
	out, err := json.Marshal(rec)
	if err != nil {
		return shim.Error(fmt.Sprintf("序列化失败: %s", err))
	}
	return shim.Success(out)
}

// QueryDeviceBaseInfo 查询设备基础信息（支持按 device_account_id 前缀/精确筛选；空参数返回全部）
func QueryDeviceBaseInfo(stub shim.ChaincodeStubInterface, args []string) pb.Response {
	var list []model.DeviceBaseInfo
	results, err := utils.GetStateByPartialCompositeKeys2(stub, model.DeviceBaseInfoKey, args)
	if err != nil {
		return shim.Error(fmt.Sprintf("%s", err))
	}
	for _, v := range results {
		if v != nil {
			var p model.DeviceBaseInfo
			if err := json.Unmarshal(v, &p); err != nil {
				return shim.Error(fmt.Sprintf("QueryDeviceBaseInfo-反序列化出错: %s", err))
			}
			list = append(list, p)
		}
	}
	out, err := json.Marshal(list)
	if err != nil {
		return shim.Error(fmt.Sprintf("QueryDeviceBaseInfo-序列化出错: %s", err))
	}
	return shim.Success(out)
}

