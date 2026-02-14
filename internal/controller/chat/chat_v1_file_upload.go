package chat

import (
	v1 "SuperBizAgent/api/chat/v1"
	"SuperBizAgent/internal/ai/agent/indexer_pipeline"
	loader2 "SuperBizAgent/internal/ai/loader"
	"SuperBizAgent/internal/pkg/parser"
	"SuperBizAgent/utility/client"
	"SuperBizAgent/utility/common"
	"SuperBizAgent/utility/log_call_back"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/cloudwego/eino/components/document"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gfile"
)

func (c *ControllerV1) FileUpload(ctx context.Context, req *v1.FileUploadReq) (res *v1.FileUploadRes, err error) {
	// 从请求中获取上传的文件
	r := g.RequestFromCtx(ctx)
	uploadFile := r.GetUploadFile("file")
	if uploadFile == nil {
		return nil, gerror.New("请上传文件")
	}

	// 确保保存目录存在
	if !gfile.Exists(common.FileDir) {
		if err := gfile.Mkdir(common.FileDir); err != nil {
			return nil, gerror.Wrapf(err, "创建目录失败: %s", common.FileDir)
		}
	}

	// 获取原始文件名
	newFileName := uploadFile.Filename
	ext := strings.ToLower(filepath.Ext(newFileName))
	if ext != ".md" && ext != ".markdown" && ext != ".txt" && ext != ".pdf" {
		return nil, gerror.New("只支持上传 TXT、Markdown 或 PDF 文件")
	}
	savePath := filepath.Join(common.FileDir, newFileName)

	// 保存文件
	if gfile.Exists(savePath) && gfile.IsDir(savePath) {
		if removeErr := gfile.Remove(savePath); removeErr != nil {
			return nil, gerror.Wrapf(removeErr, "移除同名目录失败: %s", savePath)
		}
	}
	_, err = uploadFile.Save(common.FileDir, false)
	if err != nil {
		return nil, gerror.Wrapf(err, "保存文件失败")
	}
	defer func() {
		if err != nil {
			_ = gfile.Remove(savePath)
		}
	}()
	if gfile.IsDir(savePath) {
		return nil, gerror.New("保存的文件路径是目录，请检查上传路径")
	}

	var docs []*schema.Document
	switch ext {
	case ".pdf":
		docs, err = parser.ParsePDF(ctx, savePath)
		if err != nil {
			return nil, gerror.Wrapf(err, "解析PDF失败")
		}
		fmt.Printf("[ParserPDF] Total pages: %d\n", len(docs))
	case ".md", ".markdown", ".txt":
		loader, loadErr := loader2.NewFileLoader(ctx)
		if loadErr != nil {
			return nil, gerror.Wrapf(loadErr, "初始化文件加载器失败")
		}
		docs, err = loader.Load(ctx, document.Source{URI: savePath})
		if err != nil {
			return nil, gerror.Wrapf(err, "解析Markdown失败")
		}
	}
	if len(docs) == 0 {
		return nil, gerror.New("解析结果为空")
	}
	normalizeDocsMeta(docs, savePath)

	// 获取文件信息
	fileInfo, err := os.Stat(savePath)
	if err != nil {
		return nil, gerror.Wrapf(err, "获取文件信息失败")
	}

	res = &v1.FileUploadRes{
		FileName: newFileName,
		FilePath: savePath,
		FileSize: fileInfo.Size(),
	}
	err = buildIntoIndex(ctx, docs)
	if err != nil {
		return nil, gerror.Wrapf(err, "构建知识库失败")
	}
	return res, nil
}

func buildIntoIndex(ctx context.Context, docs []*schema.Document) error {
	if len(docs) == 0 {
		return fmt.Errorf("empty documents")
	}
	r, err := indexer_pipeline.BuildIndexer(ctx)
	if err != nil {
		return err
	}
	cli, err := client.NewMilvusClient(ctx)
	if err != nil {
		return err
	}
	sourceKey, sourceValue := extractSource(docs[0].MetaData)
	if sourceKey != "" && sourceValue != "" {
		expr := fmt.Sprintf(`metadata["%s"] == "%s"`, sourceKey, sourceValue)
		queryResult, err := cli.Query(ctx, common.MilvusCollectionName, []string{}, expr, []string{"id"})
		if err != nil {
			return err
		} else if len(queryResult) > 0 {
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
			if len(idsToDelete) > 0 {
				deleteExpr := fmt.Sprintf(`id in ["%s"]`, strings.Join(idsToDelete, `","`))
				err = cli.Delete(ctx, common.MilvusCollectionName, "", deleteExpr)
				if err != nil {
					fmt.Printf("[warn] delete existing data failed: %v\n", err)
				} else {
					fmt.Printf("[info] deleted %d existing records with %s: %s\n", len(idsToDelete), sourceKey, sourceValue)
				}
			}
		}
	}
	ids, err := r.Invoke(ctx, docs, compose.WithCallbacks(log_call_back.LogCallback(nil)))
	if err != nil {
		return fmt.Errorf("invoke index graph failed: %w", err)
	}
	fmt.Printf("[done] indexing documents: %d\n", len(ids))
	return nil
}

func normalizeDocsMeta(docs []*schema.Document, path string) {
	for _, doc := range docs {
		if doc.MetaData == nil {
			doc.MetaData = map[string]any{}
		}
		if _, ok := doc.MetaData["source"]; !ok {
			doc.MetaData["source"] = path
		}
		if _, ok := doc.MetaData["file_path"]; !ok {
			doc.MetaData["file_path"] = path
		}
		if pageNumber, ok := doc.MetaData["page_number"]; ok {
			if _, ok = doc.MetaData["page"]; !ok {
				doc.MetaData["page"] = pageNumber
			}
		}
	}
}

func extractSource(meta map[string]any) (string, string) {
	if meta == nil {
		return "", ""
	}
	for _, key := range []string{"source", "file_path", "_source"} {
		if value, ok := meta[key]; ok {
			return key, fmt.Sprintf("%v", value)
		}
	}
	return "", ""
}
