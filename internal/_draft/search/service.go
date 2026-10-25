// Package search provides semantic search functionality with PostgreSQL FTS and pgvector
package search

import (
	"context"

	"gorm.io/gorm"

	"nexforum--git/internal/modules/auth"
)

// SearchResult represents a single search result
type SearchResult struct {
	ID        string
	Title     TranslationMap
	Snippet   string
	Score     float64
	Source    string // "keyword" or "vector"
	TopicID   string
	PostIndex int
}

// SearchService handles search operations
type SearchService struct {
	db         *gorm.DB
	embeddings EmbeddingProvider
	maxResults int
}

// NewSearchService creates new search service
func NewSearchService(db *gorm.DB, embeddings EmbeddingProvider) *SearchService {
	return &SearchService{
		db:         db,
		embeddings: embeddings,
		maxResults: 20,
	}
}

// Query performs hybrid keyword + vector search
func (s *SearchService) Query(ctx context.Context, query string, userID string, filters *SearchFilters) ([]SearchResult, error) {
	tenantID := auth.GetTenantID(ctx)

	// Step 1: Keyword search (PostgreSQL FTS)
	keywordResults, err := s.keywordSearch(ctx, query, tenantID)
	if err != nil {
		return nil, err
	}

	// Step 2: Vector search (pgvector)
	vectorEmbedding, err := s.embeddings.Generate(ctx, query)
	if err != nil {
		return nil, err
	}

	vectorResults, err := s.vectorSearch(ctx, vectorEmbedding, tenantID)
	if err != nil {
		return nil, err
	}

	// Step 3: Merge and rerank
	merged := s.mergeAndRerank(keywordResults, vectorResults)

	// Step 4: Apply permissions filter
	filtered := s.applyPermissions(merged, userID, tenantID)

	return filtered[:min(s.maxResults, len(filtered))], nil
}

// keywordSearch implements full-text search
func (s *SearchService) keywordSearch(ctx context.Context, query, tenantID string) ([]SearchResult, error) {
	var results []SearchResult

	err := s.db.WithContext(ctx).
		Raw(`
			SELECT 
				id,
				title,
				to_tsquery($1) || to_tsvector('simple', content) as search_vector,
				ts_rank_cd(to_tsvector('simple', content), to_tsquery($1)) as rank
			FROM biz_topics
			WHERE status = 'published'
			AND deleted_at IS NULL
			AND tenant_id = $2
			ORDER BY search_vector @@ to_tsquery('simple', $1) DESC
			LIMIT $3
		`, query, tenantID, 50).
		Scan(&results).Error

	return results, err
}

// vectorSearch implements vector similarity search
func (s *SearchService) vectorSearch(ctx context.Context, embedding []float32, tenantID string) ([]SearchResult, error) {
	var results []SearchResult

	// Convert embedding to pgvector format
	embeddingStr := convertToVectorString(embedding)

	err := s.db.WithContext(ctx).
		Raw(`
			SELECT 
				t.id,
				t.title,
				COELESCE(NULLIF(t.content, ''), t.title) as snippet,
				1 - (t.embedding <=> ?::vector) as distance
			FROM biz_topics t
			JOIN biz_topics_embeddings e ON e.topic_id = t.id
			WHERE t.tenant_id = ?
			AND t.status = 'published'
			ORDER BY distance DESC
			LIMIT 50
		`, embeddingStr, tenantID).
		Scan(&results).Error

	return results, err
}

// mergeAndRerank combines and sorts results from both sources
func (s *SearchService) mergeAndRerank(keyword, vector []SearchResult) []SearchResult {
	scoreMap := make(map[string]float64)
	resultMap := make(map[string]SearchResult)

	for _, r := range keyword {
		key := r.ID
		scoreMap[key] = scoreMap[key]*0.4 + r.Score*0.6
		resultMap[key] = r
	}

	for _, r := range vector {
		key := r.ID
		scoreMap[key] = scoreMap[key]*0.6 + r.Score*0.4
		resultMap[key] = r
	}

	// Sort by combined score
	results := make([]SearchResult, 0, len(scoreMap))
	for key, score := range scoreMap {
		result := resultMap[key]
		result.Score = score
		results = append(results, result)
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	return results
}

// applyPermissions filters out results user doesn't have access to
func (s *SearchService) applyPermissions(results []SearchResult, userID, tenantID string) []SearchResult {
	filtered := make([]SearchResult, 0)

	for _, result := range results {
		hasPermission, err := s.checkAccess(result.TopicID, userID, tenantID)
		if err != nil || !hasPermission {
			continue
		}
		filtered = append(filtered, result)
	}

	return filtered
}
