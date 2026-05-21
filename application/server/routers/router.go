package routers

import (
	v2 "application/api/v2"
	"github.com/gin-gonic/gin"
)

// InitRouter 初始化路由
func InitRouter() *gin.Engine {
	r := gin.Default()

	apiV2 := r.Group("/api/v2")
	{
		apiV2.GET("/hello", v2.Hello)
		apiV2.POST("/createAccountV2", v2.CreateAccountV2)
		apiV2.POST("/deleteAccountV2", v2.DeleteAccountV2)
		apiV2.POST("/queryAccountV2List", v2.QueryAccountV2List)
		apiV2.POST("/queryAuditLogs", v2.QueryAuditLogs)
		apiV2.POST("/queryAuditLogsForDevice", v2.QueryAuditLogsForDevice)
		apiV2.POST("/queryTransactionDetail", v2.QueryTransactionDetail)
		apiV2.POST("/createInspectionRecord", v2.CreateInspectionRecord)
		apiV2.POST("/queryInspectionRecord", v2.QueryInspectionRecordList)
		apiV2.POST("/updateInspectionRecord", v2.UpdateInspectionRecord)
		apiV2.POST("/deleteInspectionRecord", v2.DeleteInspectionRecord)
		apiV2.POST("/createInsuranceClaim", v2.CreateInsuranceClaim)
		apiV2.POST("/queryInsuranceClaimList", v2.QueryInsuranceClaimList)
		apiV2.POST("/updateInsuranceClaim", v2.UpdateInsuranceClaim)
		apiV2.POST("/deleteInsuranceClaim", v2.DeleteInsuranceClaim)
		apiV2.POST("/createMaintenanceOrder", v2.CreateMaintenanceOrder)
		apiV2.POST("/updateMaintenanceOrder", v2.UpdateMaintenanceOrder)
		apiV2.POST("/deleteMaintenanceOrder", v2.DeleteMaintenanceOrder)
		apiV2.POST("/queryMaintenanceOrderList", v2.QueryMaintenanceOrderList)
		apiV2.POST("/submitDeviceBaseInfo", v2.SubmitDeviceBaseInfo)
		apiV2.POST("/queryDeviceBaseInfoSubmissionList", v2.QueryDeviceBaseInfoSubmissionList)
		apiV2.POST("/queryMyDeviceBaseInfoSubmission", v2.QueryMyDeviceBaseInfoSubmission)
		apiV2.POST("/auditDeviceBaseInfoSubmission", v2.AuditDeviceBaseInfoSubmission)
		apiV2.POST("/queryDeviceBaseInfoOnChain", v2.QueryDeviceBaseInfoOnChain)
		apiV2.POST("/uploadDeviceBaseInfoAttachment", v2.UploadDeviceBaseInfoAttachment)
		apiV2.GET("/downloadAttachment", v2.DownloadAttachment)
		apiV2.POST("/insuranceClaimRAGQuery", v2.InsuranceClaimRAGQuery)
	}
	return r
}
