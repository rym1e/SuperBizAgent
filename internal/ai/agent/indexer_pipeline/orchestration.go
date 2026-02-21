package indexer_pipeline

import (
	"context"
	"fmt"
	"strings"

	indexer2 "SuperBizAgent/internal/ai/indexer"

	"github.com/cloudwego/eino/components/document"
	"github.com/cloudwego/eino/components/indexer"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

func BuildIndexer(ctx context.Context) (r compose.Runnable[[]*schema.Document, []string], err error) {
	const (
		SplitterNode = "Splitter"
		IndexerNode  = "MilvusIndexer"
	)
	g := compose.NewGraph[[]*schema.Document, []string]()
	splitter := newRecursiveSplitter(500, 50)
	_ = g.AddDocumentTransformerNode(SplitterNode, splitter)
	indexerKey, err := newIndexer(ctx)
	if err != nil {
		return nil, err
	}
	_ = g.AddIndexerNode(IndexerNode, indexerKey)
	_ = g.AddEdge(compose.START, SplitterNode)
	_ = g.AddEdge(SplitterNode, IndexerNode)
	_ = g.AddEdge(IndexerNode, compose.END)
	r, err = g.Compile(ctx, compose.WithGraphName("IndexerPipeline"), compose.WithNodeTriggerMode(compose.AnyPredecessor))
	if err != nil {
		return nil, err
	}
	return r, err
}

func newIndexer(ctx context.Context) (idr indexer.Indexer, err error) {
	return indexer2.NewMilvusIndexer(ctx)
}

type recursiveSplitter struct {
	chunkSize    int
	chunkOverlap int
}

func newRecursiveSplitter(chunkSize, chunkOverlap int) document.Transformer {
	return &recursiveSplitter{
		chunkSize:    chunkSize,
		chunkOverlap: chunkOverlap,
	}
}

func (s *recursiveSplitter) Transform(ctx context.Context, src []*schema.Document, opts ...document.TransformerOption) ([]*schema.Document, error) {
	if s.chunkSize <= 0 {
		return nil, fmt.Errorf("invalid chunk size")
	}
	if s.chunkOverlap < 0 {
		return nil, fmt.Errorf("invalid chunk overlap")
	}
	step := s.chunkSize - s.chunkOverlap
	if step <= 0 {
		return nil, fmt.Errorf("invalid chunk overlap")
	}
	var out []*schema.Document
	for _, doc := range src {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}
		meta := copyMeta(doc.MetaData)
		if strings.TrimSpace(doc.Content) == "" {
			out = append(out, &schema.Document{
				Content:  doc.Content,
				MetaData: meta,
			})
			continue
		}
		runes := []rune(doc.Content)
		for start := 0; start < len(runes); start += step {
			end := start + s.chunkSize
			if end > len(runes) {
				end = len(runes)
			}
			chunk := strings.TrimSpace(string(runes[start:end]))
			if chunk != "" {
				out = append(out, &schema.Document{
					Content:  chunk,
					MetaData: copyMeta(meta),
				})
			}
			if end == len(runes) {
				break
			}
		}
	}
	return out, nil
}

func copyMeta(meta map[string]any) map[string]any {
	if meta == nil {
		return map[string]any{}
	}
	out := make(map[string]any, len(meta))
	for k, v := range meta {
		out[k] = v
	}
	return out
}
