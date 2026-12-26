package intelligence

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/hermon/knowledge-one/internal/application/access"
	apierr "github.com/hermon/knowledge-one/internal/errors"
	"github.com/hermon/knowledge-one/internal/types"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestLiveComparison(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sqlDB.Close()) })
	require.NoError(t, db.AutoMigrate(&types.Chunk{}, &types.Knowledge{}))
	kb := &types.KnowledgeBase{ID: "kb", TenantID: 7}
	ctx := (&access.KBAccess{Caller: types.Caller{TenantID: 3, UserID: "viewer", Role: types.TenantRoleViewer},
		KnowledgeBase: kb, EffectiveTenantID: 7, Permission: types.OrgRoleViewer}).WithGrant(context.Background())
	service := New(db)
	req := CompareRequest{ChunkIDs: []string{"b", "a"}, Fields: []string{"Owner", "Limit"}}
	check := func(ctx context.Context, req CompareRequest, code int) {
		t.Helper()
		result, err := service.Compare(ctx, kb, req)
		require.Nil(t, result)
		var app *apierr.AppError
		require.ErrorAs(t, err, &app)
		require.Equal(t, code, app.HTTPCode)
		require.NotContains(t, err.Error(), "private")
	}
	check(context.Background(), req, 403)
	for _, key := range []types.TenantAPIKeyScope{
		{Capabilities: types.StringArray{"chat"}},
		{Capabilities: types.StringArray{"retrieve"}, KnowledgeBaseIDs: types.StringArray{"elsewhere"}},
	} {
		check(types.WithTenantAPIKeyScope(ctx, key), req, 403)
	}

	for _, id := range []string{"a", "b", "foreign", "other", "wrong-parent", "hidden", "pending", "deleted", "disabled", "summary", "removed", "reindex"} {
		k := types.Knowledge{ID: id, TenantID: 7, KnowledgeBaseID: "kb", EnableStatus: "enabled", ParseStatus: types.ParseStatusCompleted}
		c := types.Chunk{ID: id, KnowledgeID: id, TenantID: 7, KnowledgeBaseID: "kb", Content: "Owner: private", ChunkType: "text", IsEnabled: true, IndexStatus: "ready"}
		deleted := gorm.DeletedAt{Time: time.Now().UTC(), Valid: true}
		switch id {
		case "a":
			c.Content = "Owner: Anna\nNote: a\x00b\nLimit: 20"
		case "b":
			c.KnowledgeID = "a"
			c.Content = "Owner: Anna"
		case "foreign":
			c.TenantID = 8
			k.TenantID = 8
		case "other":
			c.KnowledgeBaseID = "elsewhere"
			k.KnowledgeBaseID = "elsewhere"
		case "wrong-parent":
			k.TenantID = 8
		case "hidden":
			k.EnableStatus = "disabled"
		case "pending":
			k.ParseStatus = "processing"
		case "deleted":
			k.DeletedAt = deleted
		case "removed":
			c.DeletedAt = deleted
		case "summary":
			c.ChunkType = "summary"
		case "reindex":
			c.IndexStatus = "processing"
		}
		require.NoError(t, db.Create(&k).Error)
		require.NoError(t, db.Create(&c).Error)
	}
	require.NoError(t, db.Model(&types.Chunk{}).Where("id=?", "disabled").UpdateColumn("is_enabled", false).Error)
	for _, id := range []string{"absent", "foreign", "other", "wrong-parent", "hidden", "pending", "deleted", "disabled", "summary", "removed", "reindex"} {
		r := req
		r.ChunkIDs = []string{"a", id}
		check(ctx, r, 404)
		check(ctx, CompareRequest{KnowledgeIDs: r.ChunkIDs, Fields: r.Fields}, 404)
	}
	ctx = types.WithTenantAPIKeyScope(ctx, types.TenantAPIKeyScope{Capabilities: types.StringArray{"retrieve"}, KnowledgeBaseIDs: types.StringArray{"kb"}})
	first, err := service.Compare(ctx, kb, req)
	require.NoError(t, err)
	require.Equal(t, 1, first.Findings[0].Observations[0].DocumentCount)
	require.Equal(t, []string{"b"}, first.Findings[1].UnmatchedChunkIDs)
	docs := CompareRequest{KnowledgeIDs: []string{"a"}, Fields: req.Fields}
	full, err := service.Compare(ctx, kb, docs)
	require.NoError(t, err)
	require.Equal(t, first.Sources, full.Sources)
	require.Equal(t, first.Findings, full.Findings)
	require.NotEqual(t, first.Snapshot, full.Snapshot)
	docs.ExpectedSnapshot = full.Snapshot
	extra := types.Chunk{ID: "new", KnowledgeID: "a", TenantID: 7, KnowledgeBaseID: "kb", Content: "Other: silent", ChunkType: "text", IsEnabled: true, IndexStatus: "pending"}
	require.NoError(t, db.Create(&extra).Error)
	check(ctx, docs, 404)
	require.NoError(t, db.Model(&extra).UpdateColumn("index_status", "ready").Error)
	check(ctx, docs, 409)
	// Explicit chunk selection still covers only the specified rows.
	req.ExpectedSnapshot = first.Snapshot
	req.ChunkIDs = []string{"a", "b"}
	replay, err := service.Compare(ctx, kb, req)
	require.NoError(t, err)
	require.Equal(t, first, replay)
	require.NoError(t, db.Model(&types.Chunk{}).Where("id=?", "b").UpdateColumn("content_revision", 1).Error)
	check(ctx, req, 409)
	req.ExpectedSnapshot = ""
	revised, err := service.Compare(ctx, kb, req)
	require.NoError(t, err)
	req.ExpectedSnapshot = revised.Snapshot
	require.NoError(t, db.Model(&types.Chunk{}).Where("id=?", "b").UpdateColumn("content", "Limit: 50").Error)
	check(ctx, req, 409)
	require.NoError(t, db.Model(&types.Chunk{}).Where("id=?", "b").UpdateColumn("is_enabled", false).Error)
	check(ctx, req, 404)
	docs.ExpectedSnapshot = ""
	var more []types.Chunk
	for i := 2; i < maxDocumentChunks; i++ {
		more = append(more, types.Chunk{ID: fmt.Sprint(i), KnowledgeID: "a", TenantID: 7, KnowledgeBaseID: "kb",
			Content: "silent", ChunkType: "text", IsEnabled: true, IndexStatus: "ready"})
	}
	require.NoError(t, db.CreateInBatches(more, 10).Error)
	full, err = service.Compare(ctx, kb, docs)
	require.NoError(t, err)
	require.Len(t, full.Sources, maxDocumentChunks)
	require.NoError(t, db.Model(&types.Chunk{}).Where("id=?", "b").UpdateColumn("is_enabled", true).Error)
	check(ctx, docs, 400)
}
