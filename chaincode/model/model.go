package model

// Account 旧版账户结构（主流程未使用）
type Account struct {
	AccountId string  `json:"accountId"`
	UserName  string  `json:"userName"`
	Balance   float64 `json:"balance"`
}

// 复合键对象类型常量
const (
	AccountKey = "account-key"

	AccountV2Key        = "account-v2-key"
	InspectionRecordKey = "inspection-record-key"
	DeviceKey           = "device-key"
	DeviceBaseInfoKey   = "device-base-info-key"
	InsuranceClaimKey   = "insurance-claim-key"
	MaintenanceOrderKey = "maintenance-order-key"
	AuditLogKey         = "audit-log-key"
)

// AuditLog 审计日志（链上）
type AuditLog struct {
	ID        string `json:"id"`
	Operator  string `json:"operator"`
	Action    string `json:"action"`
	Module    string `json:"module"`
	ObjectID  string `json:"object_id"`
	Timestamp string `json:"timestamp"`
	TxID      string `json:"tx_id"`
	// RefTxID 业务交易ID（例如创建检测记录的交易ID），用于在审计页回溯业务正文
	RefTxID string `json:"ref_tx_id,omitempty"`
}

// AccountV2 登录与角色所用账户
type AccountV2 struct {
	AccountId   string `json:"account_id"`
	AccountName string `json:"account_name"`
}

// InspectionOrg 检测机构元数据（预留）
type InspectionOrg struct {
	ID         string      `json:"id"`
	Name       string      `json:"name"`
	Regulators []Regulator `json:"regulators"`
	Inspectors []Inspector `json:"inspectors"`
}

// Regulator 监管机构人员
type Regulator struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Inspector 检测员引用
type Inspector struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// InspectionRecord 检测记录
type InspectionRecord struct {
	ID               string       `json:"id"`
	Device           string       `json:"device"`
	InspectionResult string       `json:"inspection_result"`
	DeviceInfo       []DeviceInfo `json:"device_info"`
	Inspector        string       `json:"inspector"`
	InspectionOrg    string       `json:"inspection_org"`
	Created          string       `json:"created"`
	Remark           string       `json:"remark"`
}

// Device 设备档案
type Device struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Age    int    `json:"age"`
	Gender string `json:"gender"`
}

// DeviceInfo 保养/维修项目行
type DeviceInfo struct {
	DeviceName string `json:"device_name"`
	Quantity   string `json:"quantity"`
}

// DeviceBaseInfo 设备基础信息（管理员审核通过后上链）
// 注意：链上以设备账号ID（account_id）作为唯一键，避免引入额外编号导致混淆。
type DeviceBaseInfo struct {
	DeviceAccountID string `json:"device_account_id"` // 设备账号ID（唯一键）
	DeviceName    string `json:"device_name"`     // 设备名称
	DeviceType    string `json:"device_type"`     // 设备类型
	DeviceModel   string `json:"device_model"`    // 设备型号
	Manufacturer  string `json:"manufacturer"`    // 生产厂商
	MfgAddress    string `json:"mfg_address"`     // 生产地址
	MfgTime       string `json:"mfg_time"`        // 生产时间（字符串，前端传 YYYY-MM-DD）
	SN            string `json:"sn"`              // 出厂序列号（SN 码）
	Specification string `json:"specification"`   // 设备规格
	UseLocation   string `json:"use_location"`    // 使用地点
	Attachments   []AttachmentRef `json:"attachments,omitempty"` // 附件摘要（链上仅存hash+引用）
	ApprovedBy    string `json:"approved_by"`     // 审核通过人（管理员账户 ID）
	ApprovedAt    string `json:"approved_at"`     // 审核时间
}

type AttachmentRef struct {
	AttachmentID string `json:"attachment_id"`
	Sha256       string `json:"sha256"`
	OriginalName string `json:"original_name,omitempty"`
	Size         int64  `json:"size,omitempty"`
	ContentType  string `json:"content_type,omitempty"`
}

// MaintenanceOrder 维修/保养订单
type MaintenanceOrder struct {
	ID               string `json:"id"`
	DeviceName       string `json:"device_name"`
	Quantity         string `json:"quantity"`
	InspectionRecord string `json:"inspection_record"`
	Device           string `json:"device"`
	MaintenanceOrg   string `json:"maintenance_org"`
	Created          string `json:"created"`
	Remark           string `json:"remark"`
}

// MaintenanceOrg 维保机构
type MaintenanceOrg struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Insurance 保险机构
type Insurance struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// InsuranceClaim 保险理赔单
type InsuranceClaim struct {
	ID               string `json:"id"`
	InspectionRecord string `json:"inspection_record"`
	Device           string `json:"device"`
	Status           string `json:"status"`
	Created          string `json:"created"`
}

// InsuranceStatusConstant 英文状态键到中文展示文案
var InsuranceStatusConstant = func() map[string]string {
	return map[string]string{
		"processing": "处理中",
		"cancelled":  "已取消",
		"refused":    "已拒绝",
		"approved":   "已通过",
	}
}
