package intelligence

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/hermon/knowledge-one/internal/application/access"
	apierr "github.com/hermon/knowledge-one/internal/errors"
	"github.com/hermon/knowledge-one/internal/types"
	"gorm.io/gorm"
)

type Service struct{ db *gorm.DB }

func New(db *gorm.DB) *Service { return &Service{db: db} }

// Compare reads the complete selection in one SQL statement. Never consult
// a search cache or a caller-supplied tenant, value, quote or review state.
func (s *Service) Compare(ctx context.Context, kb *types.KnowledgeBase, req CompareRequest) (*Report, error) {
	if kb == nil || !access.HasKBGrant(ctx, kb.ID, kb.TenantID, types.OrgRoleViewer) {
		return nil, apierr.NewForbiddenError("Knowledge base read access required")
	}
	if key, ok := types.TenantAPIKeyScopeFromContext(ctx); ok && !key.FullAccess && !key.HasCapability(types.APIKeyCapabilityRetrieve) {
		return nil, apierr.NewForbiddenError("Retrieve capability required")
	}
	if err := req.validate(); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	var rows []chunk
	// Keep generated summaries, hidden documents, failed imports and orphaned
	// chunks out. Fetch one extra character to reject, rather than parse, a prefix.
	query := s.db.WithContext(ctx).Table("chunks AS c")
	if s.db.Dialector.Name() == "sqlite" {
		// SQLite text substr stops at embedded NUL. Bound by bytes instead
		// so the digest covers the entire chunk, including text after NUL.
		query = query.Select("c.id, c.knowledge_id, c.content_revision, SUBSTR(CAST(c.content AS BLOB),1,?) AS content", maxRunes*4+1)
	} else {
		query = query.Select("c.id, c.knowledge_id, c.content_revision, SUBSTR(c.content,1,?) AS content", maxRunes+1)
	}
	err := query.
		Joins(`JOIN knowledges AS k ON k.id=c.knowledge_id AND k.tenant_id=c.tenant_id
 AND k.knowledge_base_id=c.knowledge_base_id`).
		Where("c.tenant_id=? AND c.knowledge_base_id=? AND c.id IN ?", kb.TenantID, kb.ID, req.ChunkIDs).
		Where("c.deleted_at IS NULL AND k.deleted_at IS NULL AND c.is_enabled=?", true).
		Where("c.chunk_type=? AND c.index_status=?", types.ChunkTypeText, "ready").
		Where("k.enable_status=? AND k.parse_status=?", "enabled", types.ParseStatusCompleted).
		Scan(&rows).Error
	if err != nil {
		return nil, apierr.NewServiceUnavailableError("Evidence lookup unavailable")
	}
	if len(rows) != len(req.ChunkIDs) {
		return nil, apierr.NewNotFoundError("Evidence selection unavailable")
	}
	// Sort independently of the database collation for portable snapshots.
	slices.SortFunc(rows, func(a, b chunk) int { return strings.Compare(a.ID, b.ID) })
	return compare(kb.ID, req, rows)
}
