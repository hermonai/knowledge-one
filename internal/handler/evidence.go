package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	apierr "github.com/hermon/knowledge-one/internal/errors"
	"github.com/hermon/knowledge-one/internal/intelligence"
	"github.com/hermon/knowledge-one/internal/logger"
)

type EvidenceHandler struct {
	kb      *KnowledgeBaseHandler
	service *intelligence.Service
}

func NewEvidenceHandler(kb *KnowledgeBaseHandler, service *intelligence.Service) *EvidenceHandler {
	return &EvidenceHandler{kb, service}
}

// Compare godoc
// @Summary Compare explicit field values across live documents or text chunks
// @Description Pass either knowledge_ids (1–8 documents, up to 128 enabled text chunks) or chunk_ids (1–32). Exact field labels and literal values. Differences are candidates for review. No automatic verification.
// @Tags Knowledge Intelligence
// @Accept json
// @Produce json
// @Param id path string true "Knowledge base ID"
// @Param request body intelligence.CompareRequest true "Selected sources and labels"
// @Success 200 {object} DataResponse{data=intelligence.Report}
// @Failure 400 {object} apierr.AppError "Invalid or excessive selection"
// @Failure 401 {object} apierr.AppError "Authentication required"
// @Failure 403 {object} apierr.AppError "Access denied"
// @Failure 404 {object} apierr.AppError "Unavailable evidence"
// @Failure 409 {object} apierr.AppError "Changed or oversized evidence"
// @Failure 503 {object} apierr.AppError "Storage unavailable"
// @Security Bearer
// @Security ApiKeyAuth
// @Router /knowledge-bases/{id}/evidence/compare [post]
func (h *EvidenceHandler) Compare(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	kb, _, _, _, err := h.kb.validateAndGetKnowledgeBase(c)
	if err != nil {
		_ = c.Error(err)
		return
	}
	var req intelligence.CompareRequest
	dec := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, 16<<10))
	dec.DisallowUnknownFields()
	if dec.Decode(&req) != nil || dec.Decode(new(any)) != io.EOF {
		_ = c.Error(apierr.NewBadRequestError("Expected one evidence comparison object"))
		return
	}
	ctx := c.Request.Context()
	start := time.Now()
	result, err := h.service.Compare(ctx, kb, req)
	logger.Infof(ctx, "evidence.compare chunks=%d documents=%d fields=%d elapsed_ms=%d success=%t", len(req.ChunkIDs), len(req.KnowledgeIDs), len(req.Fields), time.Since(start).Milliseconds(), err == nil)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": result})
}
