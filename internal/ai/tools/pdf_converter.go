package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

// MarkerServiceConfig Marker服务配置
type MarkerServiceConfig struct {
	Endpoint string `json:"endpoint"`
	Timeout  int    `json:"timeout"` // 超时时间(秒)
}

// ConversionResponse 转换响应结构
type ConversionResponse struct {
	Success         bool              `json:"success"`
	Message         string            `json:"message"`
	Content         string            `json:"content"`
	Metadata        map[string]string `json:"metadata"`
	ImagesExtracted []string          `json:"images_extracted"`
	SavedFilePath   string            `json:"saved_file_path"`
}

// PDFConverter PDF转换器
type PDFConverter struct {
	config MarkerServiceConfig
	client *http.Client
}

// NewPDFConverter 创建新的PDF转换器实例
func NewPDFConverter(ctx context.Context) (*PDFConverter, error) {
	// 从配置文件读取Marker服务配置
	endpoint, err := g.Cfg().Get(ctx, "marker_service.endpoint")
	if err != nil {
		return nil, fmt.Errorf("failed to get marker service endpoint: %w", err)
	}

	converter := &PDFConverter{
		config: MarkerServiceConfig{
			Endpoint: endpoint.String(),
			Timeout:  300, // 5分钟超时
		},
		client: &http.Client{
			Timeout: 300 * time.Second,
		},
	}

	return converter, nil
}

// ConvertPDFToMarkdown 将PDF文件转换为Markdown格式
func (pc *PDFConverter) ConvertPDFToMarkdown(ctx context.Context, pdfData []byte, filename string) (*ConversionResponse, error) {
	// 创建multipart表单
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	// 添加文件字段
	fileWriter, err := writer.CreateFormFile("file", filename)
	if err != nil {
		return nil, fmt.Errorf("failed to create form file: %w", err)
	}

	_, err = fileWriter.Write(pdfData)
	if err != nil {
		return nil, fmt.Errorf("failed to write file data: %w", err)
	}

	// 添加输出格式字段
	err = writer.WriteField("output_format", "markdown")
	if err != nil {
		return nil, fmt.Errorf("failed to write output format: %w", err)
	}

	// 关闭writer
	err = writer.Close()
	if err != nil {
		return nil, fmt.Errorf("failed to close writer: %w", err)
	}

	// 构造请求URL
	url := pc.config.Endpoint + "/convert/document"

	// 创建HTTP请求
	req, err := http.NewRequestWithContext(ctx, "POST", url, &buf)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// 设置请求头
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// 发送请求
	resp, err := pc.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// 检查HTTP状态码
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("marker service returned status %d: %s", resp.StatusCode, string(body))
	}

	// 解析响应
	var result ConversionResponse
	err = json.Unmarshal(body, &result)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if !result.Success {
		return nil, fmt.Errorf("conversion failed: %s", result.Message)
	}

	return &result, nil
}

// HealthCheck 检查Marker服务健康状态
func (pc *PDFConverter) HealthCheck(ctx context.Context) error {
	url := pc.config.Endpoint + "/health"

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create health check request: %w", err)
	}

	resp, err := pc.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to connect to marker service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("marker service health check failed with status: %d", resp.StatusCode)
	}

	return nil
}
