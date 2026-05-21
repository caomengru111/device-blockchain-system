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

// CreateInspectionRecord 上链创建检测记录
func CreateInspectionRecord(c *gin.Context) {
	appG := app.Gin{C: c}
	body := new(model.InspectionRecordRequestBody)

	if err := c.ShouldBind(body); err != nil {
		appG.Response(http.StatusBadRequest, "失败", fmt.Sprintf("参数出错%s", err.Error()))
		return
	}
	if body.Inspector == "" || body.Device == "" || body.InspectionResult == "" || body.InspectionOrg == "" {
		appG.Response(http.StatusBadRequest, "失败", "参数存在空值")
		return
	}
	var bodyBytes [][]byte
	bodyBytes = append(bodyBytes, []byte(body.Inspector))
	bodyBytes = append(bodyBytes, []byte(body.Device))
	bodyBytes = append(bodyBytes, []byte(body.InspectionResult))
	bodyBytes = append(bodyBytes, []byte(body.DeviceName))
	bodyBytes = append(bodyBytes, []byte(body.Quantity))
	bodyBytes = append(bodyBytes, []byte(body.InspectionOrg))
	bodyBytes = append(bodyBytes, []byte(body.Remark))

	resp, err := bc.ChannelExecute("createInspectionRecord", bodyBytes)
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
		audit.Log(body.Inspector, audit.ActionCreate, audit.ModuleInspection, id, string(resp.TransactionID))
	}
	appG.Response(http.StatusOK, "成功", data)
}

// UpdateInspectionRecord 修改检测记录
func UpdateInspectionRecord(c *gin.Context) {
	appG := app.Gin{C: c}
	body := new(model.UpdateInspectionRecordRequestBody)

	if err := c.ShouldBind(body); err != nil {
		appG.Response(http.StatusBadRequest, "失败", "参数错误："+err.Error())
		return
	}
	if body.Device == "" || body.ID == "" || body.Operator == "" {
		appG.Response(http.StatusBadRequest, "失败", "设备、记录ID或操作人不能为空")
		return
	}

	var bodyBytes [][]byte
	bodyBytes = append(bodyBytes, []byte(body.Device))
	bodyBytes = append(bodyBytes, []byte(body.ID))
	bodyBytes = append(bodyBytes, []byte(body.InspectionResult))
	bodyBytes = append(bodyBytes, []byte(body.Remark))
	bodyBytes = append(bodyBytes, []byte(body.Operator))

	resp, err := bc.ChannelExecute("updateInspectionRecord", bodyBytes)
	if err != nil {
		appG.Response(http.StatusInternalServerError, "失败", err.Error())
		return
	}

	var data map[string]interface{}
	if err = json.Unmarshal(bytes.NewBuffer(resp.Payload).Bytes(), &data); err != nil {
		appG.Response(http.StatusInternalServerError, "失败", err.Error())
		return
	}
	audit.Log(audit.OperatorOrDefault(body.Operator), audit.ActionUpdate, audit.ModuleInspection, body.ID, string(resp.TransactionID))
	appG.Response(http.StatusOK, "修改成功", data)
}

// DeleteInspectionRecord 删除检测记录
func DeleteInspectionRecord(c *gin.Context) {
	appG := app.Gin{C: c}
	body := new(model.DeleteInspectionRecordRequestBody)

	if err := c.ShouldBind(body); err != nil {
		appG.Response(http.StatusBadRequest, "失败", "参数错误")
		return
	}
	if body.Device == "" || body.ID == "" {
		appG.Response(http.StatusBadRequest, "失败", "设备或记录ID不能为空")
		return
	}

	var bodyBytes [][]byte
	bodyBytes = append(bodyBytes, []byte(body.Device))
	bodyBytes = append(bodyBytes, []byte(body.ID))

	resp, err := bc.ChannelExecute("deleteInspectionRecord", bodyBytes)
	if err != nil {
		appG.Response(http.StatusInternalServerError, "失败", err.Error())
		return
	}
	audit.Log(audit.OperatorOrDefault(body.Operator), audit.ActionDelete, audit.ModuleInspection, body.ID, string(resp.TransactionID))

	appG.Response(http.StatusOK, "删除成功", nil)
}





// QueryInspectionRecordList 查询检测记录列表
func QueryInspectionRecordList(c *gin.Context) {
	appG := app.Gin{C: c}
	body := new(model.InspectionRecordQueryRequestBody)
	if err := c.ShouldBind(body); err != nil {
		appG.Response(http.StatusBadRequest, "失败", fmt.Sprintf("参数出错%s", err.Error()))
		return
	}
	var bodyBytes [][]byte
	if body.Device != "" {
		bodyBytes = append(bodyBytes, []byte(body.Device))
	}
	resp, err := bc.ChannelQuery("queryInspectionRecord", bodyBytes)
	if err != nil {
		appG.Response(http.StatusInternalServerError, "失败", err.Error())
		return
	}
	var data []map[string]interface{}
	if err = json.Unmarshal(bytes.NewBuffer(resp.Payload).Bytes(), &data); err != nil {
		appG.Response(http.StatusInternalServerError, "失败", err.Error())
		return
	}
	appG.Response(http.StatusOK, "成功", data)
}
