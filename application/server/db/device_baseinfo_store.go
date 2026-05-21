package db

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type DeviceBaseInfoStatus string

const (
	DeviceBaseInfoPending  DeviceBaseInfoStatus = "pending"
	DeviceBaseInfoApproved DeviceBaseInfoStatus = "approved"
	DeviceBaseInfoRejected DeviceBaseInfoStatus = "rejected"
)

type DeviceBaseInfoSubmission struct {
	DeviceAccountID string `json:"device_account_id"` // 设备账号ID（唯一键）
	DeviceName    string `json:"device_name"`
	DeviceType    string `json:"device_type"`
	DeviceModel   string `json:"device_model"`
	Manufacturer  string `json:"manufacturer"`
	MfgAddress    string `json:"mfg_address"`
	MfgTime       string `json:"mfg_time"`
	SN            string `json:"sn"`
	Specification string `json:"specification"`
	UseLocation   string `json:"use_location"`

	Attachments []AttachmentRef `json:"attachments"`

	SubmitterAccountID string               `json:"submitter_account_id"`
	Status             DeviceBaseInfoStatus `json:"status"`
	SubmittedAt        string               `json:"submitted_at"`

	ReviewedBy string `json:"reviewed_by"`
	ReviewedAt string `json:"reviewed_at"`
	ReviewNote string `json:"review_note"`

	ChainTxID string `json:"chain_tx_id"`
}

type AttachmentRef struct {
	AttachmentID string `json:"attachment_id"`
	Sha256       string `json:"sha256"`
	OriginalName string `json:"original_name"`
	Size         int64  `json:"size"`
	ContentType  string `json:"content_type"`
}

type DeviceBaseInfoStore struct {
	mu    sync.Mutex
	path  string
	items map[string]*DeviceBaseInfoSubmission // key: DeviceAccountID
}

func NewDeviceBaseInfoStore() *DeviceBaseInfoStore {
	return &DeviceBaseInfoStore{
		path:  filepath.Join("db", "device_baseinfo_submissions.json"),
		items: map[string]*DeviceBaseInfoSubmission{},
	}
}

func (s *DeviceBaseInfoStore) Load() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	b, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	if len(b) == 0 {
		return nil
	}
	var arr []*DeviceBaseInfoSubmission
	if err := json.Unmarshal(b, &arr); err != nil {
		return err
	}
	s.items = map[string]*DeviceBaseInfoSubmission{}
	for _, it := range arr {
		if it == nil || it.DeviceAccountID == "" {
			continue
		}
		cp := *it
		s.items[it.DeviceAccountID] = &cp
	}
	return nil
}

func (s *DeviceBaseInfoStore) Save() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	arr := make([]*DeviceBaseInfoSubmission, 0, len(s.items))
	for _, v := range s.items {
		cp := *v
		arr = append(arr, &cp)
	}
	b, err := json.MarshalIndent(arr, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, b, 0o644)
}

func (s *DeviceBaseInfoStore) UpsertPending(sub *DeviceBaseInfoSubmission) error {
	if sub == nil || sub.DeviceAccountID == "" || sub.SubmitterAccountID == "" {
		return errors.New("device_account_id 或 submitter_account_id 为空")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	exist, ok := s.items[sub.DeviceAccountID]
	if ok && exist != nil && exist.Status == DeviceBaseInfoApproved {
		return errors.New("该设备账号ID已审核通过，不允许再次提交")
	}

	now := time.Now().Format("2006-01-02 15:04:05")
	sub.Status = DeviceBaseInfoPending
	sub.SubmittedAt = now
	sub.ReviewedAt = ""
	sub.ReviewedBy = ""
	sub.ReviewNote = ""
	sub.ChainTxID = ""

	cp := *sub
	s.items[sub.DeviceAccountID] = &cp
	return nil
}

func (s *DeviceBaseInfoStore) ListAll() []*DeviceBaseInfoSubmission {
	s.mu.Lock()
	defer s.mu.Unlock()

	out := make([]*DeviceBaseInfoSubmission, 0, len(s.items))
	for _, v := range s.items {
		cp := *v
		out = append(out, &cp)
	}
	return out
}

func (s *DeviceBaseInfoStore) Get(deviceAccountID string) (*DeviceBaseInfoSubmission, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	v, ok := s.items[deviceAccountID]
	if !ok || v == nil {
		return nil, false
	}
	cp := *v
	return &cp, true
}

func (s *DeviceBaseInfoStore) Review(deviceAccountID string, status DeviceBaseInfoStatus, reviewer string, note string, chainTxID string) (*DeviceBaseInfoSubmission, error) {
	if deviceAccountID == "" || reviewer == "" {
		return nil, errors.New("device_account_id 或 reviewer 为空")
	}
	if status != DeviceBaseInfoApproved && status != DeviceBaseInfoRejected {
		return nil, errors.New("status 只能为 approved 或 rejected")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	v, ok := s.items[deviceAccountID]
	if !ok || v == nil {
		return nil, errors.New("记录不存在")
	}
	if v.Status != DeviceBaseInfoPending {
		return nil, errors.New("仅 pending 状态允许审核")
	}

	v.Status = status
	v.ReviewedBy = reviewer
	v.ReviewedAt = time.Now().Format("2006-01-02 15:04:05")
	v.ReviewNote = note
	if status == DeviceBaseInfoApproved {
		v.ChainTxID = chainTxID
	}

	cp := *v
	return &cp, nil
}

// ---------------------- 便捷封装：初始化加载 + 操作即落盘 ----------------------

var (
	deviceBaseInfoStoreOnce sync.Once
	deviceBaseInfoStoreInst *DeviceBaseInfoStore
	deviceBaseInfoStoreErr  error
)

// GetDeviceBaseInfoStore 返回全局单例 store（启动后首次调用会从文件加载）
func GetDeviceBaseInfoStore() (*DeviceBaseInfoStore, error) {
	deviceBaseInfoStoreOnce.Do(func() {
		s := NewDeviceBaseInfoStore()
		deviceBaseInfoStoreErr = s.Load()
		deviceBaseInfoStoreInst = s
	})
	return deviceBaseInfoStoreInst, deviceBaseInfoStoreErr
}

