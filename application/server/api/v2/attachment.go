package v2

import (
	"application/db"
	"application/pkg/app"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
)

const maxAttachmentSize = 10 << 20 // 10MB

// UploadDeviceBaseInfoAttachment 设备端上传附件（链下落盘+元数据落库）
// form-data:
// - file: 上传文件
// - owner_account: 设备账号ID（用于关联）
func UploadDeviceBaseInfoAttachment(c *gin.Context) {
	appG := app.Gin{C: c}

	owner := strings.TrimSpace(c.PostForm("owner_account"))
	if owner == "" {
		appG.Response(http.StatusBadRequest, "失败", "owner_account 不能为空")
		return
	}

	fh, err := c.FormFile("file")
	if err != nil {
		appG.Response(http.StatusBadRequest, "失败", "file 不能为空")
		return
	}
	if fh.Size > maxAttachmentSize {
		appG.Response(http.StatusBadRequest, "失败", "附件过大（最大 10MB）")
		return
	}

	s, err := db.GetAttachmentStore()
	if err != nil || s == nil {
		appG.Response(http.StatusInternalServerError, "失败", "附件存储初始化失败")
		return
	}

	meta, err := s.SaveUploadedFile(owner, fh)
	if err != nil {
		appG.Response(http.StatusBadRequest, "失败", err.Error())
		return
	}
	if err := s.Save(); err != nil {
		appG.Response(http.StatusInternalServerError, "失败", err.Error())
		return
	}
	appG.Response(http.StatusOK, "成功", meta)
}

// DownloadAttachment 下载附件（直接返回文件流）
// query:
// - attachment_id
func DownloadAttachment(c *gin.Context) {
	id := strings.TrimSpace(c.Query("attachment_id"))
	if id == "" {
		(&app.Gin{C: c}).Response(http.StatusBadRequest, "失败", "attachment_id 不能为空")
		return
	}

	s, err := db.GetAttachmentStore()
	if err != nil || s == nil {
		(&app.Gin{C: c}).Response(http.StatusInternalServerError, "失败", "附件存储初始化失败")
		return
	}
	meta, ok := s.Get(id)
	if !ok || meta == nil {
		(&app.Gin{C: c}).Response(http.StatusBadRequest, "失败", "附件不存在")
		return
	}
	if meta.StoredPath == "" {
		(&app.Gin{C: c}).Response(http.StatusBadRequest, "失败", "附件路径缺失")
		return
	}
	if _, err := os.Stat(meta.StoredPath); err != nil {
		(&app.Gin{C: c}).Response(http.StatusBadRequest, "失败", "附件文件不存在")
		return
	}
	name := meta.OriginalName
	if strings.TrimSpace(name) == "" {
		name = id
	}
	c.FileAttachment(meta.StoredPath, name)
}

