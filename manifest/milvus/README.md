# Milvus 向量数据库服务

Milvus 是一个开源的向量数据库，用于相似性搜索和 AI 应用。

## 组件说明

该配置包含以下服务：

- **etcd**: 分布式键值存储，用于元数据管理
- **minio**: 对象存储服务，用于数据持久化
- **standalone**: Milvus 主服务（单机模式）
- **attu**: Milvus 的 Web 管理界面

## 目录结构

```
milvus/
├── Dockerfile              # Milvus 服务镜像构建文件
├── docker-compose.yml      # Docker Compose 配置
├── docker.sh               # 构建前执行的脚本
├── volumes/                # 数据持久化目录
│   ├── etcd/              # etcd 数据
│   ├── minio/             # minio 数据
│   └── milvus/            # milvus 数据
└── README.md              # 本说明文件
```

## 快速开始

```bash
# 启动所有服务
docker-compose up -d

# 查看服务状态
docker-compose ps

# 查看日志
docker-compose logs -f
```

## 访问地址

- **Milvus API**: http://localhost:19530
- **Attu 管理界面**: http://localhost:8000
- **MinIO 控制台**: http://localhost:9001
  - 用户名: minioadmin
  - 密码: minioadmin

## 端口映射

| 服务 | 容器端口 | 主机端口 | 说明 |
|------|----------|----------|------|
| Milvus | 19530 | 19530 | API 端口 |
| Attu | 3000 | 8000 | 管理界面 |
| MinIO API | 9000 | 9000 | 对象存储 API |
| MinIO Console | 9001 | 9001 | 管理控制台 |

## 数据持久化

所有数据都会持久化到 `volumes/` 目录中，即使容器重启也不会丢失数据。

## 注意事项

1. 首次启动可能需要较长时间初始化
2. 建议分配至少 4GB 内存给 Docker
3. 生产环境建议使用集群模式而非单机模式