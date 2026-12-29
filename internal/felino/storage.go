package felino

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type StorageModule struct {
	baseDir string
}

func (m *StorageModule) ID() string      { return "FELINO-STORAGE" }
func (m *StorageModule) Name() string    { return "felino-storage" }
func (m *StorageModule) Version() string { return "1.0.0" }
func (m *StorageModule) Required() bool  { return false }
func (m *StorageModule) Start() error    { return nil }
func (m *StorageModule) Stop() error     { return nil }

func (m *StorageModule) Initialize(cfg Config) error {
	dir := strings.TrimSpace(cfg["FELINO_STORAGE_DIR"])
	if dir == "" {
		dir = filepath.Join(os.TempDir(), "felino-pos-uploads")
	}
	m.baseDir = dir
	return os.MkdirAll(m.baseDir, 0755)
}

func (m *StorageModule) Status() ModuleStatus {
	return ModuleStatus{
		ID:       m.ID(),
		Name:     m.Name(),
		Version:  m.Version(),
		Enabled:  true,
		Required: m.Required(),
		Status:   "ok",
		Detail:   "local storage adapter",
	}
}

func (m *StorageModule) Save(receiptID int, fileName string, data []byte) (string, error) {
	if m.baseDir == "" {
		m.baseDir = filepath.Join(os.TempDir(), "felino-pos-uploads")
		_ = os.MkdirAll(m.baseDir, 0755)
	}
	safeName := filepath.Base(strings.ReplaceAll(fileName, " ", "_"))
	if safeName == "" || safeName == "." {
		safeName = "document.bin"
	}
	relPath := fmt.Sprintf("gr_%d_%d_%s", receiptID, time.Now().UnixNano(), safeName)
	fullPath := filepath.Join(m.baseDir, relPath)
	if err := os.WriteFile(fullPath, data, 0644); err != nil {
		return "", err
	}
	return fullPath, nil
}
