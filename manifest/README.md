# SuperBizAgent 项目

这是一个企业级AI代理平台，包含PDF文档转换和向量数据库服务。

## 项目结构

```
SuperBizAgent/
├── manifest/                  # 部署配置目录
│   ├── marker-service/       # PDF转换服务配置
│   │   ├── Dockerfile
│   │   ├── docker-compose.yml
│   │   ├── main.py
│   │   ├── requirements.txt
│   │   ├── start.sh
│   │   └── README.md
│   ├── milvus/              # 向量数据库配置
│   │   ├── Dockerfile
│   │   ├── docker-compose.yml
│   │   ├── docker.sh
│   │   ├── volumes/
│   │   └── README.md
│   └── manage.sh            # 统一服务管理脚本
├── SuperBizAgentFrontend/   # 前端界面
├── api/                     # API接口
├── internal/                # 核心业务逻辑
├── utility/                 # 工具类
└── docs/                    # 文档
```

## 快速开始

### 1. 启动所有服务

```bash
cd manifest
./manage.sh start-all
```

### 2. 分别启动服务

```bash
# 启动向量数据库
./manage.sh start-milvus

# 启动PDF转换服务
./manage.sh start-marker
```

### 3. 查看服务状态

```bash
./manage.sh status
```

## 服务访问地址

| 服务 | 地址 | 端口 | 说明 |
|------|------|------|------|
| Marker PDF转换 | http://localhost:8002 | 8002 | PDF转Markdown服务 |
| Milvus API | http://localhost:19530 | 19530 | 向量数据库API |
| Attu管理界面 | http://localhost:8000 | 8000 | Milvus Web管理界面 |
| MinIO控制台 | http://localhost:9001 | 9001 | 对象存储管理 |

## 服务管理命令

```bash
# 启动服务
./manage.sh start-marker    # 启动PDF转换服务
./manage.sh start-milvus    # 启动向量数据库
./manage.sh start-all       # 启动所有服务

# 停止服务
./manage.sh stop-marker     # 停止PDF转换服务
./manage.sh stop-milvus     # 停止向量数据库
./manage.sh stop-all        # 停止所有服务

# 查看状态和日志
./manage.sh status          # 查看服务状态
./manage.sh logs-marker     # 查看PDF服务日志
./manage.sh logs-milvus     # 查看向量数据库日志
```

## 数据持久化

- **PDF转换结果**: `manifest/marker-service/pdf_trans_markdown/`
- **向量数据**: `manifest/milvus/volumes/`

## 系统要求

- Docker >= 20.10
- Docker Compose >= 1.29
- 至少 8GB 内存
- 至少 10GB 可用磁盘空间

## 故障排除

### 服务无法启动
1. 检查Docker是否正常运行
2. 查看具体错误日志: `./manage.sh logs-[service]`
3. 确认端口未被占用

### 内存不足
- 调整Docker资源限制
- 考虑分开启动服务而不是同时启动

### 权限问题
- 确保有足够的权限运行Docker命令
- 在Linux上可能需要sudo权限