package port

import "top1logic/chat/internal/app/view"

// ModelCatalog: danh mục model client được chọn. App chỉ biết model id.
type ModelCatalog interface {
	List() []view.Model
	Default() string
	Has(id string) bool
}
