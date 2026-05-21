package main

import (
	"chaincode/api"
	"chaincode/model"
	"chaincode/pkg/utils"
	"fmt"
	"time"

	"github.com/hyperledger/fabric/core/chaincode/shim"
	pb "github.com/hyperledger/fabric/protos/peer"
)

// BlockChainDeviceManageSystem 设备检测与维保链码
type BlockChainDeviceManageSystem struct {
}

// Init 链码部署初始化（幂等：upgrade 会再次调用 Init，已存在内置账户则跳过，避免覆盖链上业务/改账户数据）
func (t *BlockChainDeviceManageSystem) Init(stub shim.ChaincodeStubInterface) pb.Response {
	fmt.Println("链码初始化")

	// 若管理员账户已写入，视为已完成首次实例化，仅升级链码逻辑时不再重写 7 个内置账户
	existing, err := utils.GetStateByPartialCompositeKeys(stub, model.AccountV2Key, []string{"0feceb66ffc1"})
	if err != nil {
		return shim.Error(fmt.Sprintf("%s", err))
	}
	if len(existing) >= 1 && len(existing[0]) > 0 {
		fmt.Println("Init: 已存在内置账户，跳过种子数据写入")
		return shim.Success(nil)
	}

	var accountV2Ids = [7]string{"0feceb66ffc1", "1feceb66ffc1", "2b86b273ff31", "34735e3a261e", "4e17408561be", "5b227771d4dd", "6f2d121de37b"}
	var userNameV2s = [7]string{"管理员", "检测员", "①号设备", "②号设备", "③号设备", "维修机构", "保险机构"}
	for i, val := range accountV2Ids {
		account := &model.AccountV2{
			AccountId:   val,
			AccountName: userNameV2s[i],
		}
		if err := utils.WriteLedger(account, stub, model.AccountV2Key, []string{val}); err != nil {
			return shim.Error(fmt.Sprintf("%s", err))
		}
	}

	return shim.Success(nil)
}

// Invoke 智能合约入口
func (t *BlockChainDeviceManageSystem) Invoke(stub shim.ChaincodeStubInterface) pb.Response {
	funcName, args := stub.GetFunctionAndParameters()
	switch funcName {
	case "hello":
		return api.Hello(stub, args)
	case "createAccountV2":
		return api.CreateAccountV2(stub, args)
	case "deleteAccountV2":
		return api.DeleteAccountV2(stub, args)
	case "queryAccountV2List":
		return api.QueryAccountV2List(stub, args)
	case "createDeviceBaseInfo":
		return api.CreateDeviceBaseInfo(stub, args)
	case "queryDeviceBaseInfo":
		return api.QueryDeviceBaseInfo(stub, args)
	case "createAuditLog":
		return api.CreateAuditLog(stub, args)
	case "queryAuditLogs":
		return api.QueryAuditLogs(stub, args)
	case "createInspectionRecord":
		return api.CreateInspectionRecord(stub, args)
	case "updateInspectionRecord":
		return api.UpdateInspectionRecord(stub, args)
	case "deleteInspectionRecord":
		return api.DeleteInspectionRecord(stub, args)
	case "queryInspectionRecord":
		return api.QueryInspectionRecord(stub, args)
	case "createInsuranceClaim":
		return api.CreateInsuranceClaim(stub, args)
	case "queryInsuranceClaim":
		return api.QueryInsuranceClaim(stub, args)
	case "updateInsuranceClaim":
		return api.UpdateInsuranceClaim(stub, args)
	case "deleteInsuranceClaim":
		return api.DeleteInsuranceClaim(stub, args)
	case "createMaintenanceOrder":
		return api.CreateMaintenanceOrder(stub, args)
	case "updateMaintenanceOrder":
		return api.UpdateMaintenanceOrder(stub, args)
	case "deleteMaintenanceOrder":
		return api.DeleteMaintenanceOrder(stub, args)
	case "queryMaintenanceOrder":
		return api.QueryMaintenanceOrder(stub, args)
	default:
		return shim.Error(fmt.Sprintf("没有该功能: %s", funcName))
	}
}

func main() {
	timeLocal, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		panic(err)
	}
	time.Local = timeLocal
	err = shim.Start(new(BlockChainDeviceManageSystem))
	if err != nil {
		fmt.Printf("Error starting chaincode: %s", err)
	}
}
