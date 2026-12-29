package felino

import (
	"fmt"
	"os"
	"sync"
)

type Config map[string]string

type ModuleStatus struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Version  string `json:"version"`
	Enabled  bool   `json:"enabled"`
	Required bool   `json:"required"`
	Status   string `json:"status"`
	Detail   string `json:"detail,omitempty"`
}

type Module interface {
	ID() string
	Name() string
	Version() string
	Required() bool
	Initialize(config Config) error
	Start() error
	Stop() error
	Status() ModuleStatus
}

type Registry struct {
	mu      sync.RWMutex
	modules map[string]Module
	order   []string
}

var (
	defaultRegistry *Registry
	registryOnce    sync.Once
)

func GetRegistry() *Registry {
	registryOnce.Do(func() {
		r := &Registry{
			modules: make(map[string]Module),
		}
		r.Register(&StorageModule{})
		r.Register(&OCRModule{})
		r.Register(&ParserModule{})
		r.Register(&AIModule{})
		_ = r.InitializeAll(Config{
			"FELINO_STORAGE_DIR": os.Getenv("FELINO_STORAGE_DIR"),
			"OPENROUTER_API_KEY": os.Getenv("OPENROUTER_API_KEY"),
			"OPENROUTER_MODEL":   os.Getenv("OPENROUTER_MODEL"),
		})
		defaultRegistry = r
	})
	return defaultRegistry
}

func (r *Registry) Register(m Module) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.modules[m.ID()]; !exists {
		r.order = append(r.order, m.ID())
	}
	r.modules[m.ID()] = m
}

func (r *Registry) InitializeAll(cfg Config) error {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, id := range r.order {
		m := r.modules[id]
		if err := m.Initialize(cfg); err != nil {
			if m.Required() {
				return fmt.Errorf("required module %s failed to initialize: %w", id, err)
			}
		}
	}
	return nil
}

func (r *Registry) HealthMap() map[string]interface{} {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make(map[string]interface{}, len(r.order))
	for _, id := range r.order {
		out[id] = r.modules[id].Status()
	}
	return out
}

func (r *Registry) Storage() *StorageModule {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if m, ok := r.modules["FELINO-STORAGE"].(*StorageModule); ok {
		return m
	}
	return &StorageModule{}
}

func (r *Registry) OCR() *OCRModule {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if m, ok := r.modules["FELINO-OCR"].(*OCRModule); ok {
		return m
	}
	return &OCRModule{}
}

func (r *Registry) Parser() *ParserModule {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if m, ok := r.modules["FELINO-PARSER"].(*ParserModule); ok {
		return m
	}
	return &ParserModule{}
}

func (r *Registry) AI() *AIModule {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if m, ok := r.modules["FELINO-AI"].(*AIModule); ok {
		return m
	}
	return &AIModule{}
}
