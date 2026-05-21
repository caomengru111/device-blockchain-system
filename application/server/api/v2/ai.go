package v2

import (
	"application/blockchain"
	"application/pkg/app"
	"bytes"
	"encoding/json"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
)

// InsuranceRAGRequest 前端请求
type InsuranceRAGRequest struct {
	InspectionRecordID string `json:"inspection_record_id"`
}

// PythonAIResponse Python 返回
type PythonAIResponse struct {
	Answer string `json:"answer"`
}

// InsuranceClaimRAGQuery RAG 保险报销智能查询（Gin → 链上检索 → Python AI）
func InsuranceClaimRAGQuery(c *gin.Context) {
	appG := app.Gin{C: c}
	var req InsuranceRAGRequest

	if err := c.ShouldBindJSON(&req); err != nil || req.InspectionRecordID == "" {
		appG.Response(http.StatusBadRequest, "参数错误", "请输入检测记录ID")
		return
	}

	// 拉取全部检测记录后在应用层按 ID 匹配（链码侧为复合键 device+id，无单独按 id 查询）
	resp, err := blockchain.ChannelQuery("queryInspectionRecord", [][]byte{})
	if err != nil {
		appG.Response(http.StatusInternalServerError, "失败", err.Error())
		return
	}
	var list []map[string]interface{}
	if err := json.Unmarshal(bytes.NewBuffer(resp.Payload).Bytes(), &list); err != nil {
		appG.Response(http.StatusInternalServerError, "解析数据失败", err.Error())
		return
	}

	var record map[string]interface{}
	for _, item := range list {
		if id, ok := item["id"].(string); ok && id == req.InspectionRecordID {
			record = item
			break
		}
	}
	if record == nil {
		appG.Response(http.StatusNotFound, "失败", "未找到该检测记录")
		return
	}

	body, err := json.Marshal(map[string]interface{}{
		"record": record,
	})
	if err != nil {
		appG.Response(http.StatusInternalServerError, "失败", err.Error())
		return
	}

	pythonURL := "http://localhost:5001/ai/insurance_rag"
	pythonResp, err := http.Post(pythonURL, "application/json", bytes.NewBuffer(body))
	if err != nil {
		appG.Response(http.StatusServiceUnavailable, "AI服务调用失败", err.Error())
		return
	}
	defer pythonResp.Body.Close()

	result, err := io.ReadAll(pythonResp.Body)
	if err != nil {
		appG.Response(http.StatusInternalServerError, "读取AI响应失败", err.Error())
		return
	}
	if pythonResp.StatusCode != http.StatusOK {
		appG.Response(http.StatusServiceUnavailable, "AI服务返回异常", string(result))
		return
	}

	var aiResult PythonAIResponse
	if err := json.Unmarshal(result, &aiResult); err != nil {
		appG.Response(http.StatusInternalServerError, "解析AI结果失败", err.Error())
		return
	}

	appG.Response(http.StatusOK, "成功", gin.H{
		"answer": aiResult.Answer,
		"record": record,
	})
}
