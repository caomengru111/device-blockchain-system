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

// CreateInsuranceClaim 创建理赔申请
func CreateInsuranceClaim(c *gin.Context) {
	appG := app.Gin{C: c}
	body := new(model.InsuranceClaimRequestBody)

	if err := c.ShouldBind(body); err != nil {
		appG.Response(http.StatusBadRequest, "失败", fmt.Sprintf("参数出错%s", err.Error()))
		return
	}
	if body.InspectionRecord == "" || body.Device == "" || body.Status == "" {
		appG.Response(http.StatusBadRequest, "失败", "参数存在空值")
		return
	}
	var bodyBytes [][]byte
	bodyBytes = append(bodyBytes, []byte(body.InspectionRecord))
	bodyBytes = append(bodyBytes, []byte(body.Device))
	bodyBytes = append(bodyBytes, []byte(body.Status))

	resp, err := bc.ChannelExecute("createInsuranceClaim", bodyBytes)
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
		audit.Log(body.Device, audit.ActionCreate, audit.ModuleInsurance, id, string(resp.TransactionID))
	}
	appG.Response(http.StatusOK, "成功", data)
}

// QueryInsuranceClaimList 查询理赔列表
func QueryInsuranceClaimList(c *gin.Context) {
	appG := app.Gin{C: c}
	body := new(model.InsuranceClaimQueryRequestBody)
	if err := c.ShouldBind(body); err != nil {
		appG.Response(http.StatusBadRequest, "失败", fmt.Sprintf("参数出错%s", err.Error()))
		return
	}
	var bodyBytes [][]byte
	if body.Device != "" {
		bodyBytes = append(bodyBytes, []byte(body.Device))
	}
	if body.InsuranceClaim != "" {
		bodyBytes = append(bodyBytes, []byte(body.InsuranceClaim))
	}
	resp, err := bc.ChannelQuery("queryInsuranceClaim", bodyBytes)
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

// UpdateInsuranceClaim 更新理赔状态
func UpdateInsuranceClaim(c *gin.Context) {
	appG := app.Gin{C: c}
	body := new(model.UpdateInsuranceClaimRequestBody)
	if err := c.ShouldBind(body); err != nil {
		appG.Response(http.StatusBadRequest, "失败", fmt.Sprintf("参数出错%s", err.Error()))
		return
	}
	var bodyBytes [][]byte
	bodyBytes = append(bodyBytes, []byte(body.InsuranceClaim))
	bodyBytes = append(bodyBytes, []byte(body.InsuranceID))
	bodyBytes = append(bodyBytes, []byte(body.Status))
	bodyBytes = append(bodyBytes, []byte(body.Device))

	resp, err := bc.ChannelExecute("updateInsuranceClaim", bodyBytes)
	if err != nil {
		appG.Response(http.StatusInternalServerError, "失败", err.Error())
		return
	}
	var data map[string]interface{}
	if err = json.Unmarshal(bytes.NewBuffer(resp.Payload).Bytes(), &data); err != nil {
		appG.Response(http.StatusInternalServerError, "失败", err.Error())
		return
	}
	audit.Log(audit.OperatorOrDefault(body.Operator), audit.ActionUpdate, audit.ModuleInsurance, body.InsuranceClaim, string(resp.TransactionID))
	appG.Response(http.StatusOK, "成功", data)
}

// DeleteInsuranceClaim 删除理赔记录
func DeleteInsuranceClaim(c *gin.Context) {
	appG := app.Gin{C: c}
	body := new(model.UpdateInsuranceClaimRequestBody)
	if err := c.ShouldBind(body); err != nil {
		appG.Response(http.StatusBadRequest, "失败", fmt.Sprintf("参数出错%s", err.Error()))
		return
	}
	var bodyBytes [][]byte
	bodyBytes = append(bodyBytes, []byte(body.InsuranceClaim))
	bodyBytes = append(bodyBytes, []byte(body.InsuranceID))
	bodyBytes = append(bodyBytes, []byte(body.Status))
	bodyBytes = append(bodyBytes, []byte(body.Device))

	resp, err := bc.ChannelExecute("deleteInsuranceClaim", bodyBytes)
	if err != nil {
		appG.Response(http.StatusInternalServerError, "失败", err.Error())
		return
	}
	var data map[string]interface{}
	if err = json.Unmarshal(bytes.NewBuffer(resp.Payload).Bytes(), &data); err != nil {
		appG.Response(http.StatusInternalServerError, "失败", err.Error())
		return
	}
	audit.Log(audit.OperatorOrDefault(body.Operator), audit.ActionDelete, audit.ModuleInsurance, body.InsuranceClaim, string(resp.TransactionID))
	appG.Response(http.StatusOK, "成功", data)
}
