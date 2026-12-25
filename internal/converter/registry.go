package converter

import (
	"context"
	"fmt"
	"sort"
	"sync"
)

// OptionChoice represents an enumerated option value for UI/CLI discovery.
type OptionChoice struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// OptionSchema describes a configurable option supported by a converter.
type OptionSchema struct {
	Key         string         `json:"key"`
	Label       string         `json:"label"`
	Type        string         `json:"type"` // "select", "boolean", "string"
	Default     any            `json:"default"`
	Description string         `json:"description,omitempty"`
	Choices     []OptionChoice `json:"choices,omitempty"`
}

// ConverterInfo describes a registered converter's metadata.
type ConverterInfo struct {
	ID            string         `json:"id"`
	Name          string         `json:"name"`
	Description   string         `json:"description"`
	SourceFormat  string         `json:"sourceFormat"`
	TargetFormat  string         `json:"targetFormat"`
	SourceExts    []string       `json:"sourceExts"`
	TargetExt     string         `json:"targetExt"`
	OptionsSchema []OptionSchema `json:"optionsSchema"`
}

// ConvertRequest carries input content and converter-specific options.
type ConvertRequest struct {
	Input    string         `json:"input"`
	Filename string         `json:"filename,omitempty"`
	Options  map[string]any `json:"options,omitempty"`
}

// ConvertStats summarizes conversion metrics.
type ConvertStats struct {
	InputChars  int   `json:"inputChars"`
	InputLines  int   `json:"inputLines"`
	InputWords  int   `json:"inputWords"`
	OutputChars int   `json:"outputChars"`
	DurationMs  int64 `json:"durationMs"`
}

// ConvertResult holds the converted output and metadata.
type ConvertResult struct {
	Output   string       `json:"output"`
	Title    string       `json:"title,omitempty"`
	MimeType string       `json:"mimeType"`
	FileExt  string       `json:"fileExt"`
	Stats    ConvertStats `json:"stats"`
}

// Converter defines the interface for any text format converter.
type Converter interface {
	Info() ConverterInfo
	Convert(ctx context.Context, req ConvertRequest) (ConvertResult, error)
}

// Registry stores and resolves text format converters.
type Registry struct {
	mu         sync.RWMutex
	converters map[string]Converter
}

// NewRegistry creates an empty converter registry.
func NewRegistry() *Registry {
	return &Registry{
		converters: make(map[string]Converter),
	}
}

// Register adds a converter to the registry.
func (r *Registry) Register(c Converter) error {
	if c == nil {
		return fmt.Errorf("cannot register nil converter")
	}
	info := c.Info()
	if info.ID == "" {
		return fmt.Errorf("converter ID cannot be empty")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.converters[info.ID] = c
	return nil
}

// Get retrieves a converter by ID.
func (r *Registry) Get(id string) (Converter, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	c, ok := r.converters[id]
	return c, ok
}

// List returns metadata for all registered converters sorted by ID.
func (r *Registry) List() []ConverterInfo {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]ConverterInfo, 0, len(r.converters))
	for _, c := range r.converters {
		list = append(list, c.Info())
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].ID < list[j].ID
	})
	return list
}
