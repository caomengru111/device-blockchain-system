package v2

import (
	bc "application/blockchain"
	"application/db"
	"application/model"
	"application/pkg/app"
	"application/pkg/audit"
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"sort"
	"strings"

	"github.com/gin-gonic/gin"
)

var deviceBaseInfoStore = func() *db.DeviceBaseInfoStore {
	s, err := db.GetDeviceBaseInfoStore()
	if err != nil {
		return nil
	}
	return s
}()

func mustStore() (*db.DeviceBaseInfoStore, error) {
	if deviceBaseInfoStore == nil {
		s, err := db.GetDeviceBaseInfoStore()
		if err != nil {
			return nil, err
		}
		deviceBaseInfoStore = s
	}
	if deviceBaseInfoStore == nil {
		return nil, errors.New("device base info store 初始化失败")
	}
	return deviceBaseInfoStore, nil
}

// SubmitDeviceBaseInfo 设备端提交基础信息（暂存待审核）
func SubmitDeviceBaseInfo(c *gin.Context) {
	appG := app.Gin{C: c}
	body := new(model.SubmitDeviceBaseInfoRequestBody)
	if err := c.ShouldBind(body); err != nil {
		appG.Response(http.StatusBadRequest, "失败", "参数错误："+err.Error())
		return
	}
	if strings.TrimSpace(body.SubmitterAccountID) == "" {
		appG.Response(http.StatusBadRequest, "失败", "submitter_account_id 不能为空")
		return
	}

	// 先查链上，避免重复（链上唯一键改为设备账号ID）
	resp, err := bc.ChannelQuery("queryDeviceBaseInfo", [][]byte{[]byte(strings.TrimSpace(body.SubmitterAccountID))})
	if err == nil && len(resp.Payload) > 0 {
		var data []map[string]interface{}
		if json.Unmarshal(bytes.NewBuffer(resp.Payload).Bytes(), &data) == nil && len(data) > 0 {
			appG.Response(http.StatusBadRequest, "失败", "该设备账号ID已上链，不可重复")
			return
		}
	}

	sub := &db.DeviceBaseInfoSubmission{
		DeviceAccountID:    strings.TrimSpace(body.SubmitterAccountID),
		DeviceName:         strings.TrimSpace(body.DeviceName),
		DeviceType:         strings.TrimSpace(body.DeviceType),
		DeviceModel:        strings.TrimSpace(body.DeviceModel),
		Manufacturer:       strings.TrimSpace(body.Manufacturer),
		MfgAddress:         strings.TrimSpace(body.MfgAddress),
		MfgTime:            strings.TrimSpace(body.MfgTime),
		SN:                 strings.TrimSpace(body.SN),
		Specification:      strings.TrimSpace(body.Specification),
		UseLocation:        strings.TrimSpace(body.UseLocation),
		SubmitterAccountID: strings.TrimSpace(body.SubmitterAccountID),
		Attachments:        toDBAttachments(body.Attachments),
	}
	s, err := mustStore()
	if err != nil {
		appG.Response(http.StatusInternalServerError, "失败", err.Error())
		return
	}
	if err := s.UpsertPending(sub); err != nil {
		appG.Response(http.StatusBadRequest, "失败", err.Error())
		return
	}
	if err := s.Save(); err != nil {
		appG.Response(http.StatusInternalServerError, "失败", err.Error())
		return
	}
	appG.Response(http.StatusOK, "成功", sub)
}

// QueryDeviceBaseInfoSubmissionList 管理员查询提交记录列表（本地暂存）
func QueryDeviceBaseInfoSubmissionList(c *gin.Context) {
	appG := app.Gin{C: c}
	body := new(model.QueryDeviceBaseInfoSubmissionListRequestBody)
	_ = c.ShouldBind(body)

	s, err := mustStore()
	if err != nil {
		appG.Response(http.StatusInternalServerError, "失败", err.Error())
		return
	}
	list := s.ListAll()
	status := strings.TrimSpace(body.Status)
	if status != "" {
		out := make([]*db.DeviceBaseInfoSubmission, 0, len(list))
		for _, v := range list {
			if v != nil && string(v.Status) == status {
				out = append(out, v)
			}
		}
		list = out
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].SubmittedAt > list[j].SubmittedAt
	})
	appG.Response(http.StatusOK, "成功", list)
}

// QueryMyDeviceBaseInfoSubmission 设备端查询自己提交的基础信息及审核状态（本地暂存）
func QueryMyDeviceBaseInfoSubmission(c *gin.Context) {
	appG := app.Gin{C: c}
	var body struct {
		DeviceAccountID string `json:"device_account_id" binding:"required"`
	}
	if err := c.ShouldBind(&body); err != nil {
		appG.Response(http.StatusBadRequest, "失败", "参数错误："+err.Error())
		return
	}
	deviceAccountID := strings.TrimSpace(body.DeviceAccountID)
	if deviceAccountID == "" {
		appG.Response(http.StatusBadRequest, "失败", "device_account_id 不能为空")
		return
	}
	s, err := mustStore()
	if err != nil {
		appG.Response(http.StatusInternalServerError, "失败", err.Error())
		return
	}
	sub, ok := s.Get(deviceAccountID)
	if !ok {
		appG.Response(http.StatusOK, "成功", nil)
		return
	}
	appG.Response(http.StatusOK, "成功", sub)
}

// AuditDeviceBaseInfoSubmission 管理员审核（通过则上链）
func AuditDeviceBaseInfoSubmission(c *gin.Context) {
	appG := app.Gin{C: c}
	body := new(model.AuditDeviceBaseInfoSubmissionRequestBody)
	if err := c.ShouldBind(body); err != nil {
		appG.Response(http.StatusBadRequest, "失败", "参数错误："+err.Error())
		return
	}
	deviceAccountID := strings.TrimSpace(body.DeviceAccountID)
	reviewer := strings.TrimSpace(body.Reviewer)
	action := strings.TrimSpace(body.Action)
	if deviceAccountID == "" || reviewer == "" || (action != "approve" && action != "reject") {
		appG.Response(http.StatusBadRequest, "失败", "device_account_id/reviewer/action 参数错误")
		return
	}

	s, err := mustStore()
	if err != nil {
		appG.Response(http.StatusInternalServerError, "失败", err.Error())
		return
	}
	sub, ok := s.Get(deviceAccountID)
	if !ok {
		appG.Response(http.StatusBadRequest, "失败", "记录不存在")
		return
	}
	if sub.Status != db.DeviceBaseInfoPending {
		appG.Response(http.StatusBadRequest, "失败", "仅 pending 状态允许审核")
		return
	}

	if action == "reject" {
		updated, err := s.Review(deviceAccountID, db.DeviceBaseInfoRejected, reviewer, body.Note, "")
		if err != nil {
			appG.Response(http.StatusBadRequest, "失败", err.Error())
			return
		}
		if err := s.Save(); err != nil {
			appG.Response(http.StatusInternalServerError, "失败", err.Error())
			return
		}
		audit.Log(reviewer, audit.ActionUpdate, "device_base_info", deviceAccountID, "")
		appG.Response(http.StatusOK, "成功", updated)
		return
	}

	// approve: 写入链上（设备账号ID 唯一键），并记录审计
	var bodyBytes [][]byte
	bodyBytes = append(bodyBytes, []byte(sub.DeviceAccountID))
	bodyBytes = append(bodyBytes, []byte(sub.DeviceName))
	bodyBytes = append(bodyBytes, []byte(sub.DeviceType))
	bodyBytes = append(bodyBytes, []byte(sub.DeviceModel))
	bodyBytes = append(bodyBytes, []byte(sub.Manufacturer))
	bodyBytes = append(bodyBytes, []byte(sub.MfgAddress))
	bodyBytes = append(bodyBytes, []byte(sub.MfgTime))
	bodyBytes = append(bodyBytes, []byte(sub.SN))
	bodyBytes = append(bodyBytes, []byte(sub.Specification))
	bodyBytes = append(bodyBytes, []byte(sub.UseLocation))
	bodyBytes = append(bodyBytes, []byte(reviewer))

	attJSON, _ := json.Marshal(sub.Attachments)
	bodyBytes = append(bodyBytes, attJSON)

	resp, err := bc.ChannelExecute("createDeviceBaseInfo", bodyBytes)
	if err != nil {
		appG.Response(http.StatusInternalServerError, "失败", err.Error())
		return
	}
	updated, err := s.Review(deviceAccountID, db.DeviceBaseInfoApproved, reviewer, body.Note, string(resp.TransactionID))
	if err != nil {
		appG.Response(http.StatusInternalServerError, "失败", err.Error())
		return
	}
	if err := s.Save(); err != nil {
		appG.Response(http.StatusInternalServerError, "失败", err.Error())
		return
	}
	audit.Log(reviewer, audit.ActionCreate, "device_base_info", deviceAccountID, string(resp.TransactionID))
	appG.Response(http.StatusOK, "成功", updated)
}

// QueryDeviceBaseInfoOnChain 查询链上设备基础信息（按 device_account_id，可为空查全部）
func QueryDeviceBaseInfoOnChain(c *gin.Context) {
	appG := app.Gin{C: c}
	var body struct {
		DeviceAccountID string `json:"device_account_id"`
	}
	_ = c.ShouldBind(&body)

	var args [][]byte
	if strings.TrimSpace(body.DeviceAccountID) != "" {
		args = append(args, []byte(strings.TrimSpace(body.DeviceAccountID)))
	}
	resp, err := bc.ChannelQuery("queryDeviceBaseInfo", args)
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

func toDBAttachments(in []model.AttachmentRef) []db.AttachmentRef {
	if len(in) == 0 {
		return []db.AttachmentRef{}
	}
	out := make([]db.AttachmentRef, 0, len(in))
	for _, v := range in {
		id := strings.TrimSpace(v.AttachmentID)
		sum := strings.TrimSpace(v.Sha256)
		if id == "" || sum == "" {
			continue
		}
		out = append(out, db.AttachmentRef{
			AttachmentID: id,
			Sha256:       sum,
			OriginalName: strings.TrimSpace(v.OriginalName),
			Size:         v.Size,
			ContentType:  strings.TrimSpace(v.ContentType),
		})
	}
	return out
}

