package db

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"math/rand"
	"mime/multipart"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// AttachmentMeta 链下附件元数据（文件本体落盘，元数据落 JSON）
// 注意：链上只存可验证摘要（sha256）与 attachment_id（引用）。
type AttachmentMeta struct {
	AttachmentID string `json:"attachment_id"`
	OwnerAccount string `json:"owner_account"` // 提交人账号（设备账号ID）

	OriginalName string `json:"original_name"`
	ContentType  string `json:"content_type"`
	Size         int64  `json:"size"`
	Sha256       string `json:"sha256"`

	StoredPath string `json:"stored_path"`
	CreatedAt  string `json:"created_at"`
}

type AttachmentStore struct {
	mu    sync.Mutex
	path  string
	dir   string
	items map[string]*AttachmentMeta // key: AttachmentID
}

func NewAttachmentStore() *AttachmentStore {
	return &AttachmentStore{
		path:  filepath.Join("db", "attachments.json"),
		dir:   filepath.Join("db", "attachments"),
		items: map[string]*AttachmentMeta{},
	}
}

func (s *AttachmentStore) Load() error {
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
	var arr []*AttachmentMeta
	if err := json.Unmarshal(b, &arr); err != nil {
		return err
	}
	s.items = map[string]*AttachmentMeta{}
	for _, it := range arr {
		if it == nil || it.AttachmentID == "" {
			continue
		}
		cp := *it
		s.items[it.AttachmentID] = &cp
	}
	return nil
}

func (s *AttachmentStore) Save() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return err
	}
	arr := make([]*AttachmentMeta, 0, len(s.items))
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

func (s *AttachmentStore) Get(id string) (*AttachmentMeta, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.items[id]
	if !ok || v == nil {
		return nil, false
	}
	cp := *v
	return &cp, true
}

func newAttachmentID() string {
	// 时间戳 + 随机数：足够区分本地 demo 场景；需要更强唯一性可换 uuid。
	return time.Now().Format("20060102150405") + "-" + randomDigits(8)
}

func randomDigits(n int) string {
	const digits = "0123456789"
	rand.Seed(time.Now().UnixNano()) //nolint:gosec // demo 随机即可
	out := make([]byte, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, digits[rand.Intn(len(digits))])
	}
	return string(out)
}

// SaveUploadedFile 将上传文件流落盘，并计算 sha256，返回元数据（未自动 Save()）
func (s *AttachmentStore) SaveUploadedFile(ownerAccount string, fileHeader *multipart.FileHeader) (*AttachmentMeta, error) {
	if stringsTrim(ownerAccount) == "" {
		return nil, errors.New("owner_account 不能为空")
	}
	if fileHeader == nil {
		return nil, errors.New("file 不能为空")
	}

	src, err := fileHeader.Open()
	if err != nil {
		return nil, err
	}
	defer src.Close()

	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return nil, err
	}
	id := newAttachmentID()
	dstPath := filepath.Join(s.dir, id)
	dst, err := os.Create(dstPath)
	if err != nil {
		return nil, err
	}
	defer dst.Close()

	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(dst, h), src)
	if err != nil {
		return nil, err
	}
	sum := hex.EncodeToString(h.Sum(nil))

	ct := fileHeader.Header.Get("Content-Type")
	meta := &AttachmentMeta{
		AttachmentID: id,
		OwnerAccount: ownerAccount,
		OriginalName: fileHeader.Filename,
		ContentType:  ct,
		Size:         n,
		Sha256:       sum,
		StoredPath:   dstPath,
		CreatedAt:    time.Now().Format("2006-01-02 15:04:05"),
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	cp := *meta
	s.items[id] = &cp
	return meta, nil
}

func stringsTrim(s string) string {
	i := 0
	j := len(s)
	for i < j && (s[i] == ' ' || s[i] == '\n' || s[i] == '\r' || s[i] == '\t') {
		i++
	}
	for j > i && (s[j-1] == ' ' || s[j-1] == '\n' || s[j-1] == '\r' || s[j-1] == '\t') {
		j--
	}
	return s[i:j]
}

// ---------------------- 全局单例（与其他 store 风格一致） ----------------------

var (
	attachmentStoreOnce sync.Once
	attachmentStoreInst *AttachmentStore
	attachmentStoreErr  error
)

func GetAttachmentStore() (*AttachmentStore, error) {
	attachmentStoreOnce.Do(func() {
		s := NewAttachmentStore()
		attachmentStoreErr = s.Load()
		attachmentStoreInst = s
	})
	return attachmentStoreInst, attachmentStoreErr
}

