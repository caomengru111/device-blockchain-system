package v2

import (
	bc "application/blockchain"
	"application/model"
	"application/pkg/app"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// QueryAuditLogs 查询全部审计日志（建议仅管理员使用前端路由）
func QueryAuditLogs(c *gin.Context) {
	appG := app.Gin{C: c}
	body := new(model.AuditLogQueryBody)
	if err := c.ShouldBind(body); err != nil {
		appG.Response(http.StatusBadRequest, "失败", fmt.Sprintf("参数出错%s", err.Error()))
		return
	}
	resp, err := bc.ChannelQuery("queryAuditLogs", [][]byte{})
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
	appG.Response(http.StatusOK, "成功", data)
}

type auditLogsForDeviceBody struct {
	DeviceID string `json:"device_id" binding:"required"`
}

// QueryAuditLogsForDevice 仅查询与指定设备相关的审计日志（设备用户使用）
func QueryAuditLogsForDevice(c *gin.Context) {
	appG := app.Gin{C: c}
	body := new(auditLogsForDeviceBody)
	if err := c.ShouldBind(body); err != nil {
		appG.Response(http.StatusBadRequest, "失败", fmt.Sprintf("参数出错%s", err.Error()))
		return
	}
	deviceID := strings.TrimSpace(body.DeviceID)
	if deviceID == "" {
		appG.Response(http.StatusBadRequest, "失败", "device_id 不能为空")
		return
	}

	resp, err := bc.ChannelQuery("queryAuditLogs", [][]byte{})
	if err != nil {
		appG.Response(http.StatusInternalServerError, "失败", err.Error())
		return
	}
	var logs []map[string]interface{}
	if err = json.Unmarshal(bytes.NewBuffer(resp.Payload).Bytes(), &logs); err != nil {
		appG.Response(http.StatusInternalServerError, "失败", err.Error())
		return
	}
	if logs == nil {
		logs = []map[string]interface{}{}
	}

	out := make([]map[string]interface{}, 0, len(logs))
	for _, row := range logs {
		if row == nil {
			continue
		}
		if isAuditLogRelatedToDevice(row, deviceID) {
			out = append(out, row)
		}
	}
	appG.Response(http.StatusOK, "成功", out)
}

