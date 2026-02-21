package chat

import (
	"SuperBizAgent/api/chat/v1"
	"SuperBizAgent/internal/ai/agent/knowledge_index_pipeline"
	"SuperBizAgent/internal/ai/loader"
	"SuperBizAgent/internal/ai/tools"
	"SuperBizAgent/utility/client"
	"SuperBizAgent/utility/common"
	"SuperBizAgent/utility/log_call_back"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/cloudwego/eino/components/document"
	"github.com/cloudwego/eino/compose"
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
	originalFileName := uploadFile.Filename
	fileExt := strings.ToLower(filepath.Ext(originalFileName))

	// 读取文件内容
	fileData, err := uploadFile.Open()
	if err != nil {
		return nil, gerror.Wrapf(err, "打开文件失败")
	}
	defer fileData.Close()

	fileBytes, err := io.ReadAll(fileData)
	if err != nil {
		return nil, gerror.Wrapf(err, "读取文件失败")
	}

	var finalFilePath string
	var finalFileName string

	// 根据文件类型处理
	switch fileExt {
	case ".pdf":
		// PDF文件处理流程
		finalFileName, finalFilePath, err = processPDFFile(ctx, originalFileName, fileBytes)
		if err != nil {
			return nil, gerror.Wrapf(err, "PDF文件处理失败")
		}
	case ".md", ".txt":
		// 直接保存文本文件
		finalFileName = originalFileName
		finalFilePath = filepath.Join(common.FileDir, originalFileName)

		// 保存文件 - 传入目录路径和文件名
		_, err = uploadFile.Save(common.FileDir, false)
		if err != nil {
			return nil, gerror.Wrapf(err, "保存文件失败")
		}
	default:
		return nil, gerror.New("只支持PDF、TXT或Markdown(.md)格式的文件")
	}

	// 获取文件信息
	fileInfo, err := os.Stat(finalFilePath)
	if err != nil {
		return nil, gerror.Wrapf(err, "获取文件信息失败")
	}

	res = &v1.FileUploadRes{
		FileName: finalFileName,
		FilePath: finalFilePath,
		FileSize: fileInfo.Size(),
	}

	// 构建知识库索引
	err = buildIntoIndex(ctx, finalFilePath)
	if err != nil {
		return nil, gerror.Wrapf(err, "构建知识库失败")
	}

	return res, nil
}

// processPDFFile 处理PDF文件，转换为Markdown格式并保存
func processPDFFile(ctx context.Context, originalFileName string, pdfData []byte) (fileName, filePath string, err error) {
	// 创建PDF转换器
	converter, err := tools.NewPDFConverter(ctx)
	if err != nil {
		return "", "", fmt.Errorf("创建PDF转换器失败: %w", err)
	}

	// 检查Marker服务健康状态
	if err := converter.HealthCheck(ctx); err != nil {
		return "", "", fmt.Errorf("Marker服务不可用: %w", err)
	}

	// 转换PDF为Markdown
	conversionResult, err := converter.ConvertPDFToMarkdown(ctx, pdfData, originalFileName)
	if err != nil {
		return "", "", fmt.Errorf("PDF转换失败: %w", err)
	}

	// 生成新的文件名（.pdf -> .md）
	baseName := strings.TrimSuffix(originalFileName, filepath.Ext(originalFileName))
	newFileName := baseName + ".md"
	newFilePath := filepath.Join(common.FileDir, newFileName)

	// 保存转换后的Markdown内容
	if err := os.WriteFile(newFilePath, []byte(conversionResult.Content), 0644); err != nil {
		return "", "", fmt.Errorf("保存转换文件失败: %w", err)
	}

	fmt.Printf("[info] PDF文件 %s 已转换为Markdown并保存到: %s\n", originalFileName, newFilePath)

	return newFileName, newFilePath, nil
}

/*
buildIntoIndex
代码关键语句解析
函数入口
r, err := knowledge_index_pipeline.BuildKnowledgeIndexing(ctx) - 初始化知识索引构建管道
loader, err := loader2.NewFileLoader(ctx) - 创建文件加载器
文档加载
docs, err := loader.Load(ctx, document.Source{URI: path}) - 加载指定路径的文档内容
连接向量数据库
cli, err := client.NewMilvusClient(ctx) - 创建 Milvus 向量数据库客户端
查找重复数据
expr := fmt.Sprintf(...) - 构建查询表达式，查找 metadata 中 _source 相同的数据
queryResult, err := cli.Query(...) - 执行查询，获取已存在的记录
数据清理
for _, column := range queryResult - 遍历查询结果提取要删除的ID
deleteExpr := fmt.Sprintf(...) - 构建删除表达式
err = cli.Delete(...) - 删除已存在的相同源数据
重建索引
ids, err := r.Invoke(...) - 执行知识索引构建流程，处理文档
fmt.Printf(...) - 输出索引完成的日志信息
return nil - 返回成功状态
*/
func buildIntoIndex(ctx context.Context, path string) error {
	r, err := knowledge_index_pipeline.BuildKnowledgeIndexing(ctx)
	// 删除biz数据metadata中_source一样的数据
	loader, err := loader.NewFileLoader(ctx)
	if err != nil {
		return err
	}
	docs, err := loader.Load(ctx, document.Source{URI: path})
	if err != nil {
		return err
	}
	cli, err := client.NewMilvusClient(ctx)
	if err != nil {
		return err
	}
	// 查询所有metadata中_source一样的数据并删除
	expr := fmt.Sprintf(`metadata["_source"] == "%s"`, docs[0].MetaData["_source"])
	queryResult, err := cli.Query(ctx, common.MilvusCollectionName, []string{}, expr, []string{"id"})
	if err != nil {
		return err
	} else if len(queryResult) > 0 {
		// 提取所有需要删除的id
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
		// 删除这些数据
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
	// 重新构建
	ids, err := r.Invoke(ctx, document.Source{URI: path}, compose.WithCallbacks(log_call_back.LogCallback(nil)))
	if err != nil {
		return fmt.Errorf("invoke index graph failed: %w", err)
	}
	fmt.Printf("[done] indexing file: %s, len of parts: %d\n", path, len(ids))
	return nil
}
