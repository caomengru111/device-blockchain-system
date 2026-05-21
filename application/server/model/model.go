package model

// ---------------------- 账户 ----------------------

type AccountIdBody struct {
	AccountId string `json:"account_id"`
}

type AccountRequestBody struct {
	Args []AccountIdBody `json:"args"`
}

type CreateAccountBody struct {
	AccountName string `json:"account_name"`
	Operator    string `json:"operator"`
}

// DeleteAccountBody 删除链上用户（链码校验管理员）
type DeleteAccountBody struct {
	AccountId string `json:"account_id"` // 要删除的用户 ID
	Operator  string `json:"operator"`   // 操作人（当前管理员账户 ID）
}

// ---------------------- 检测记录 ----------------------

type InspectionRecordRequestBody struct {
	Inspector        string `json:"inspector"`         // 检测员账户 ID
	Device           string `json:"device"`            // 设备账户 ID
	InspectionResult string `json:"inspection_result"` // 检测结果
	DeviceName       string `json:"device_name"`       // 保养/维修项目名称（可逗号分隔）
	Quantity         string `json:"quantity"`          // 数量（可逗号分隔，与名称对齐）
	InspectionOrg    string `json:"inspection_org"`    // 检测机构账户 ID
	Remark           string `json:"remark"`            // 备注
}

type UpdateInspectionRecordRequestBody struct {
	Device           string `json:"device"`            // 设备账户 ID（与链上复合键一致，必须）
	ID               string `json:"id"`               // 记录ID（必须）
	InspectionResult string `json:"inspection_result"` // 新结果
	Remark           string `json:"remark"`            // 新备注
	Operator         string `json:"operator"`          // 当前登录用户账户 ID（链码权限校验 + 审计）
}

type DeleteInspectionRecordRequestBody struct {
	Device   string `json:"device"`   // 设备账户 ID（必须）
	ID       string `json:"id"`       // 记录ID
	Operator string `json:"operator"` // 当前登录用户账户 ID（审计）
}

type InspectionRecordQueryRequestBody struct {
	Device string `json:"device"` // 设备账户 ID，空则查全部
}

// ---------------------- 维修订单 ----------------------

type MaintenanceOrderRequestBody struct {
	DeviceName       string `json:"device_name"`
	Quantity         string `json:"quantity"`
	InspectionRecord string `json:"inspection_record"` // 检测记录 ID
	Device           string `json:"device"`
	MaintenanceOrg   string `json:"maintenance_org"`
}
// 修改维修订单请求体（device + maintenance_org + id 与链上复合键一致）
type UpdateMaintenanceOrderRequestBody struct {
	Device         string `json:"device"`
	MaintenanceOrg string `json:"maintenance_org"`
	ID             string `json:"id"`
	DeviceName     string `json:"device_name"`
	Quantity       string `json:"quantity"`
	Remark         string `json:"remark"`
}

// 删除维修订单请求体
type DeleteMaintenanceOrderRequestBody struct {
	Device         string `json:"device"`
	MaintenanceOrg string `json:"maintenance_org"`
	ID             string `json:"id"`
}

type MaintenanceOrderQueryRequestBody struct {
	Device         string `json:"device"`
	MaintenanceOrg string `json:"maintenance_org"`
}

// ---------------------- 保险理赔 ----------------------

type InsuranceClaimRequestBody struct {
	InspectionRecord string `json:"inspection_record"`
	Device           string `json:"device"`
	Status           string `json:"status"`
}

type InsuranceClaimQueryRequestBody struct {
	Device         string `json:"device"`
	InsuranceClaim string `json:"insurance_claim"`
}

type UpdateInsuranceClaimRequestBody struct {
	InsuranceClaim string `json:"insurance_claim"`
	Device         string `json:"device"`
	InsuranceID    string `json:"insurance_id"`
	Status         string `json:"status"`
	Operator       string `json:"operator"` // 当前登录用户账户 ID（审计）
}

// ---------------------- 设备基础信息补充（审核后上链） ----------------------

type AttachmentRef struct {
	AttachmentID string `json:"attachment_id"`
	Sha256       string `json:"sha256"`
	OriginalName string `json:"original_name"`
	Size         int64  `json:"size"`
	ContentType  string `json:"content_type"`
}

// SubmitDeviceBaseInfoRequestBody 设备端提交基础信息（暂存，待管理员审核）
type SubmitDeviceBaseInfoRequestBody struct {
	DeviceName    string `json:"device_name"`
	DeviceType    string `json:"device_type"`
	DeviceModel   string `json:"device_model"`
	Manufacturer  string `json:"manufacturer"`
	MfgAddress    string `json:"mfg_address"`
	MfgTime       string `json:"mfg_time"`
	SN            string `json:"sn"`
	Specification string `json:"specification"`
	UseLocation   string `json:"use_location"`

	SubmitterAccountID string `json:"submitter_account_id"` // 当前登录设备账户 ID（仍用于既有业务字段）

	Attachments []AttachmentRef `json:"attachments"`
}

// QueryDeviceBaseInfoSubmissionListRequestBody 管理员查询提交记录（可按状态过滤）
type QueryDeviceBaseInfoSubmissionListRequestBody struct {
	Status string `json:"status"` // pending/approved/rejected/空(全部)
}

// AuditDeviceBaseInfoSubmissionRequestBody 管理员审核
type AuditDeviceBaseInfoSubmissionRequestBody struct {
	DeviceAccountID string `json:"device_account_id"` // 设备账号ID（唯一键）
	Action   string `json:"action"`   // approve / reject
	Reviewer string `json:"reviewer"` // 管理员账户 ID
	Note     string `json:"note"`
}
