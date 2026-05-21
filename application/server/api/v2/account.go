package v2

import (
	bc "application/blockchain"
	"application/model"
	"application/pkg/app"
	"application/pkg/audit"
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
)

func QueryAccountV2List(c *gin.Context) {
	appG := app.Gin{C: c}
	body := new(model.AccountRequestBody)
	//解析Body参数
	if err := c.ShouldBind(body); err != nil {
		appG.Response(http.StatusBadRequest, "失败", fmt.Sprintf("参数出错%s", err.Error()))
		return
	}
	var bodyBytes [][]byte
	for _, val := range body.Args {
		bodyBytes = append(bodyBytes, []byte(val.AccountId))
	}
	//调用智能合约
	resp, err := bc.ChannelQuery("queryAccountV2List", bodyBytes)
	if err != nil {
		appG.Response(http.StatusInternalServerError, "失败", err.Error())
		return
	}
	// 反序列化json
	var data []map[string]interface{}
	if err = json.Unmarshal(bytes.NewBuffer(resp.Payload).Bytes(), &data); err != nil {
		appG.Response(http.StatusInternalServerError, "失败", err.Error())
		return
	}
	appG.Response(http.StatusOK, "成功", data)
}

func CreateAccountV2(c *gin.Context) {
	appG := app.Gin{C: c}
	body := new(model.CreateAccountBody)

	//解析Body参数
	if err := c.ShouldBind(body); err != nil {
		appG.Response(http.StatusBadRequest, "失败", fmt.Sprintf("参数出错%s", err.Error()))
		return
	}
	if body.AccountName == "" || body.Operator == "" {
		appG.Response(http.StatusBadRequest, "失败", "参数存在空值")
		return
	}
	var bodyBytes [][]byte
	bodyBytes = append(bodyBytes, []byte(body.AccountName))
	bodyBytes = append(bodyBytes, []byte(body.Operator))

	// 调用智能合约
	resp, err := bc.ChannelExecute("createAccountV2", bodyBytes)
	if err != nil {
		appG.Response(http.StatusInternalServerError, "失败", err.Error())
		return
	}
	var data map[string]interface{}
	if err = json.Unmarshal(bytes.NewBuffer(resp.Payload).Bytes(), &data); err != nil {
		appG.Response(http.StatusInternalServerError, "失败", err.Error())
		return
	}
	if id, ok := data["account_id"].(string); ok {
		audit.Log(body.Operator, audit.ActionCreate, audit.ModuleUser, id, string(resp.TransactionID))
	}
	appG.Response(http.StatusOK, "成功", data)
}

// DeleteAccountV2 删除用户（只有管理员能删）
func DeleteAccountV2(c *gin.Context) {
	appG := app.Gin{C: c}
	body := new(model.DeleteAccountBody)

	// 参数解析
	if err := c.ShouldBind(body); err != nil {
		appG.Response(http.StatusBadRequest, "失败", "参数错误："+err.Error())
		return
	}
	if body.AccountId == "" || body.Operator == "" {
		appG.Response(http.StatusBadRequest, "失败", "用户ID 和 操作人不能为空")
		return
	}

	// 组装参数
	var bodyBytes [][]byte
	bodyBytes = append(bodyBytes, []byte(body.AccountId))
	bodyBytes = append(bodyBytes, []byte(body.Operator))

	resp, err := bc.ChannelExecute("deleteAccountV2", bodyBytes)
	if err != nil {
		appG.Response(http.StatusInternalServerError, "失败", err.Error())
		return
	}
	audit.Log(body.Operator, audit.ActionDelete, audit.ModuleUser, body.AccountId, string(resp.TransactionID))

	appG.Response(http.StatusOK, "删除用户成功", nil)
}