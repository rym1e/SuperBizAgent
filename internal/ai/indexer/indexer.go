package indexer

import (
	embedder2 "SuperBizAgent/internal/ai/embedder"
	"SuperBizAgent/utility/client"
	"SuperBizAgent/utility/common"
	"context"

	"github.com/cloudwego/eino-ext/components/indexer/milvus"
	"github.com/milvus-io/milvus-sdk-go/v2/entity"
)

// NewMilvusIndexer 创建一个新的 Milvus 索引器实例
// 该函数初始化 Milvus 客户端和嵌入器，然后配置索引器
func NewMilvusIndexer(ctx context.Context) (*milvus.Indexer, error) {
	// 创建 Milvus 客户端
	cli, err := client.NewMilvusClient(ctx)
	if err != nil {
		return nil, err
	}

	// 初始化 Doubao 嵌入器
	eb, err := embedder2.DoubaoEmbedding(ctx)
	if err != nil {
		return nil, err
	}

	// 配置索引器参数
	config := &milvus.IndexerConfig{
		Client:     cli,                         // Milvus 客户端实例
		Collection: common.MilvusCollectionName, // 集合名称
		Fields:     fields,                      // 字段定义
		Embedding:  eb,                          // 嵌入器实例
	}

	// 创建索引器实例
	indexer, err := milvus.NewIndexer(ctx, config)
	if err != nil {
		return nil, err
	}

	return indexer, nil
}

// fields 定义了 Milvus 集合中的字段结构
// 包括 id、向量、内容和元数据字段
var fields = []*entity.Field{
	{
		Name:     "id",                    // 字段名称：ID
		DataType: entity.FieldTypeVarChar, // 数据类型：可变长度字符串
		TypeParams: map[string]string{
			"max_length": "255", // 最大长度为 255 字符
		},
		PrimaryKey: true, // 设置为主键
	},
	{
		Name:     "vector",                     // 字段名称：向量
		DataType: entity.FieldTypeBinaryVector, // 数据类型：二进制向量
		TypeParams: map[string]string{
			"dim": "65536", // 向量维度为 65536
		},
	},
	{
		Name:     "content",               // 字段名称：内容
		DataType: entity.FieldTypeVarChar, // 数据类型：可变长度字符串
		TypeParams: map[string]string{
			"max_length": "8192", // 最大长度为 8192 字符
		},
	},
	{
		Name:     "metadata",           // 字段名称：元数据
		DataType: entity.FieldTypeJSON, // 数据类型：JSON 格式
	},
}
