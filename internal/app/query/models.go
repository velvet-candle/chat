package query

import (
	"top1logic/chat/internal/app/port"
	"top1logic/chat/internal/app/view"
)

type ListModelsHandler struct{ catalog port.ModelCatalog }

func NewListModelsHandler(c port.ModelCatalog) ListModelsHandler {
	return ListModelsHandler{catalog: c}
}

func (h ListModelsHandler) Handle() []view.Model { return h.catalog.List() }
