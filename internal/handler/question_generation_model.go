package handler

import (
	"context"

	"github.com/hermonai/knowledge-one/internal/application/service"
	"github.com/hermonai/knowledge-one/internal/types"
)

func (h *InitializationHandler) resolveQuestionGenerationModel(
	ctx context.Context, requested *string, previous *types.QuestionGenerationConfig,
) (string, error) {
	// Old clients omit this field when saving unrelated knowledge-base settings.
	if requested == nil {
		if previous != nil {
			return previous.ModelID, nil
		}
		return "", nil
	}
	return service.ValidateQuestionGenerationModel(ctx, h.modelService, *requested)
}
