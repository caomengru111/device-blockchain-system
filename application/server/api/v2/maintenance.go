package v2

import (
	bc "application/blockchain"
	"application/model"
	"application/pkg/app"
	"application/pkg/audit"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func filterMaintenanceOrders(rows []map[string]interface{}, device, maintenanceOrg string) []map[string]interface{} {
	if len(rows) == 0 {
		return rows
	}
	out := make([]map[string]interface{}, 0, len(rows))
	for _, row := range rows {
		if device != "" {
			if d, _ := row["device"].(string); d != device {
				continue
			}
		}
		if maintenanceOrg != "" {
			if o, _ := row["maintenance_org"].(string); o != maintenanceOrg {
				continue
			}
		}
		out = append(out, row)
	}
	return out
}

// CreateMaintenanceOrder 创建维修/保养订单
func CreateMaintenanceOrder(c *gin.Context) {
	appG := app.Gin{C: c}
	body := new(model.MaintenanceOrderRequestBody)

	if err := c.ShouldBind(body); err != nil {
		appG.Response(http.StatusBadRequest, "失败", fmt.Sprintf("参数出错%s", err.Error()))
		return
	}
	if body.DeviceName == "" || body.Quantity == "" || body.InspectionRecord == "" || body.Device == "" || body.MaintenanceOrg == "" {
		appG.Response(http.StatusBadRequest, "失败", "参数存在空值")
		return
	}
	var bodyBytes [][]byte
	bodyBytes = append(bodyBytes, []byte(body.DeviceName))
	bodyBytes = append(bodyBytes, []byte(body.Quantity))
	bodyBytes = append(bodyBytes, []byte(body.InspectionRecord))
	bodyBytes = append(bodyBytes, []byte(body.Device))
	bodyBytes = append(bodyBytes, []byte(body.MaintenanceOrg))

	resp, err := bc.ChannelExecute("createMaintenanceOrder", bodyBytes)
	if err != nil {
		appG.Response(http.StatusInternalServerError, "失败", err.Error())
		return
	}
	var data map[string]interface{}
	if err = json.Unmarshal(bytes.NewBuffer(resp.Payload).Bytes(), &data); err != nil {
		appG.Response(http.StatusInternalServerError, "失败", err.Error())
		return
	}
	if id, ok := data["id"].(string); ok {
		audit.Log(body.MaintenanceOrg, audit.ActionCreate, audit.ModuleMaintenance, id, string(resp.TransactionID))
	}
	appG.Response(http.StatusOK, "成功", data)
}

// UpdateMaintenanceOrder 修改维修/保养订单
func UpdateMaintenanceOrder(c *gin.Context) {
	appG := app.Gin{C: c}
	body := new(model.UpdateMaintenanceOrderRequestBody)

	if err := c.ShouldBind(body); err != nil {
		appG.Response(http.StatusBadRequest, "失败", fmt.Sprintf("参数出错%s", err.Error()))
		return
	}
	if body.Device == "" || body.MaintenanceOrg == "" || body.ID == "" || body.DeviceName == "" || body.Quantity == "" {
		appG.Response(http.StatusBadRequest, "失败", "设备、维修机构、订单ID、项目名称、数量不能为空")
		return
	}

	var bodyBytes [][]byte
	bodyBytes = append(bodyBytes, []byte(body.Device))
	bodyBytes = append(bodyBytes, []byte(body.MaintenanceOrg))
	bodyBytes = append(bodyBytes, []byte(body.ID))
	bodyBytes = append(bodyBytes, []byte(body.DeviceName))
	bodyBytes = append(bodyBytes, []byte(body.Quantity))
	bodyBytes = append(bodyBytes, []byte(body.Remark))

	resp, err := bc.ChannelExecute("updateMaintenanceOrder", bodyBytes)
	if err != nil {
		appG.Response(http.StatusInternalServerError, "失败", err.Error())
		return
	}

	var data map[string]interface{}
	if err = json.Unmarshal(bytes.NewBuffer(resp.Payload).Bytes(), &data); err != nil {
		appG.Response(http.StatusInternalServerError, "失败", err.Error())
		return
	}
	audit.Log(body.MaintenanceOrg, audit.ActionUpdate, audit.ModuleMaintenance, body.ID, string(resp.TransactionID))
	appG.Response(http.StatusOK, "修改成功", data)
}

// DeleteMaintenanceOrder 删除维修/保养订单
func DeleteMaintenanceOrder(c *gin.Context) {
	appG := app.Gin{C: c}
	body := new(model.DeleteMaintenanceOrderRequestBody)

	if err := c.ShouldBind(body); err != nil {
		appG.Response(http.StatusBadRequest, "失败", "参数错误")
		return
	}
	if body.Device == "" || body.MaintenanceOrg == "" || body.ID == "" {
		appG.Response(http.StatusBadRequest, "失败", "设备、维修机构、订单ID不能为空")
		return
	}

	var bodyBytes [][]byte
	bodyBytes = append(bodyBytes, []byte(body.Device))
	bodyBytes = append(bodyBytes, []byte(body.MaintenanceOrg))
	bodyBytes = append(bodyBytes, []byte(body.ID))

	resp, err := bc.ChannelExecute("deleteMaintenanceOrder", bodyBytes)
	if err != nil {
		appG.Response(http.StatusInternalServerError, "失败", err.Error())
		return
	}
	audit.Log(body.MaintenanceOrg, audit.ActionDelete, audit.ModuleMaintenance, body.ID, string(resp.TransactionID))

	appG.Response(http.StatusOK, "删除成功", nil)
}

// QueryMaintenanceOrderList 查询维修订单列表
func QueryMaintenanceOrderList(c *gin.Context) {
	appG := app.Gin{C: c}
	body := new(model.MaintenanceOrderQueryRequestBody)
	if err := c.ShouldBind(body); err != nil {
		appG.Response(http.StatusBadRequest, "失败", fmt.Sprintf("参数出错%s", err.Error()))
		return
	}
	// Chaincode only supports query-all (zero args). Filter by device / maintenance_org here — Fabric drops or
	// misaligns empty string args in chaincode invocation, so conditional queries cannot be trusted on-chain.
	resp, err := bc.ChannelQuery("queryMaintenanceOrder", nil)
	if err != nil {
		appG.Response(http.StatusInternalServerError, "失败", err.Error())
		return
	}
	var data []map[string]interface{}
	if err = json.Unmarshal(bytes.NewBuffer(resp.Payload).Bytes(), &data); err != nil {
		appG.Response(http.StatusInternalServerError, "失败", err.Error())
		return
	}
	if data == nil {
		data = []map[string]interface{}{}
	}
	data = filterMaintenanceOrders(data, body.Device, body.MaintenanceOrg)
	appG.Response(http.StatusOK, "成功", data)
}
