package main

import (
	"SuperBizAgent/internal/ai/agent/knowledge_index_pipeline"
	loader2 "SuperBizAgent/internal/ai/loader"
	"SuperBizAgent/utility/client"
	"SuperBizAgent/utility/common"
	"SuperBizAgent/utility/log_call_back"
	"context"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/cloudwego/eino/components/document"
	"github.com/cloudwego/eino/compose"
)

func main() {
	// 创建背景上下文
	ctx := context.Background()
	// 构建知识索引管道
	r, err := knowledge_index_pipeline.BuildKnowledgeIndexing(ctx)
	if err != nil {
		panic(err)
	}
	// 遍历docs目录下的所有文件
	err = filepath.WalkDir("./docs", func(path string, d fs.DirEntry, err error) error {
		// 检查遍历过程中是否有错误
		if err != nil {
			return fmt.Errorf("walk dir failed: %w", err)
		}
		// 如果是目录则跳过
		if d.IsDir() {
			return nil
		}

		// 检查文件是否为markdown格式，如果不是则跳过
		if !strings.HasSuffix(path, ".md") {
			fmt.Printf("[skip] not a markdown file: %s\n", path)
			return nil
		}

		// 开始处理markdown文件
		fmt.Printf("[start] indexing file: %s\n", path)
		// 删除biz数据metadata中_source相同的旧数据
		loader, err := loader2.NewFileLoader(ctx)
		if err != nil {
			return err
		}
		// 加载文档内容
		docs, err := loader.Load(ctx, document.Source{URI: path})
		if err != nil {
			return err
		}
		// 创建Milvus客户端连接数据库
		cli, err := client.NewMilvusClient(ctx)
		if err != nil {
			return err
		}
		// 查询所有metadata中_source相同的现有数据并准备删除
		expr := fmt.Sprintf(`metadata["_source"] == "%s"`, docs[0].MetaData["_source"])
		queryResult, err := cli.Query(ctx, common.MilvusCollectionName, []string{}, expr, []string{"id"})
		if err != nil {
			return err
		} else if len(queryResult) > 0 {
			// 从查询结果中提取所有需要删除的记录ID
			var idsToDelete []string
			for _, column := range queryResult {
				if column.Name() == "id" {
					for i := 0; i < column.Len(); i++ {
						id, err := column.GetAsString(i)
						if err == nil {
							idsToDelete = append(idsToDelete, id)
						}
					}
				}
			}
			// 执行删除操作
			if len(idsToDelete) > 0 {
				deleteExpr := fmt.Sprintf(`id in ["%s"]`, strings.Join(idsToDelete, `","`))
				err = cli.Delete(ctx, common.MilvusCollectionName, "", deleteExpr)
				if err != nil {
					fmt.Printf("[warn] delete existing data failed: %v\n", err)
				} else {
					fmt.Printf("[info] deleted %d existing records with _source: %s\n", len(idsToDelete), docs[0].MetaData["_source"])
				}
			}
		}
		// 使用管道重新构建文档索引
		ids, err := r.Invoke(ctx, document.Source{URI: path}, compose.WithCallbacks(log_call_back.LogCallback(nil)))
		if err != nil {
			return fmt.Errorf("invoke index graph failed: %w", err)
		}
		// 输出索引完成的信息，包括文件路径、分块数量和ID列表
		fmt.Printf("[done] indexing file: %s, len of parts: %d，%s\n", path, len(ids), ids)
		return nil
	})
}
