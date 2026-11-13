// Package catalog: danh mục model đọc từ YAML (chat/config/models.yaml), implement port.ModelCatalog.
package catalog

import (
	"fmt"

	"gopkg.in/yaml.v3"

	"top1logic/chat/internal/app/port"
	"top1logic/chat/internal/app/view"
)

type Entry struct {
	ID    string `yaml:"id"`
	Label string `yaml:"label"`
	Model string `yaml:"model"` // tên model của nhà cung cấp
}

type Catalog struct {
	def     string
	entries []Entry
	byID    map[string]Entry
}

var _ port.ModelCatalog = (*Catalog)(nil)

func Parse(b []byte) (*Catalog, error) {
	var f struct {
		Default string  `yaml:"default"`
		Models  []Entry `yaml:"models"`
	}
	if err := yaml.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("models.yaml: %w", err)
	}
	c := &Catalog{def: f.Default, entries: f.Models, byID: map[string]Entry{}}
	for _, e := range f.Models {
		if e.ID == "" || e.Model == "" {
			return nil, fmt.Errorf("models.yaml: entry needs id and model: %+v", e)
		}
		c.byID[e.ID] = e
	}
	if _, ok := c.byID[c.def]; !ok {
		return nil, fmt.Errorf("models.yaml: default %q is not in models", c.def)
	}
	return c, nil
}

func (c *Catalog) List() []view.Model {
	out := make([]view.Model, len(c.entries))
	for i, e := range c.entries {
		out[i] = view.Model{ID: e.ID, Label: e.Label, Default: e.ID == c.def}
	}
	return out
}

func (c *Catalog) Default() string    { return c.def }
func (c *Catalog) Has(id string) bool { _, ok := c.byID[id]; return ok }

// ProviderModel: id → tên model gửi cho nhà cung cấp. Adapter llm dùng.
func (c *Catalog) ProviderModel(id string) (string, bool) {
	e, ok := c.byID[id]
	return e.Model, ok
}
