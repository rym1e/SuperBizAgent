# SuperBizAgent 项目启动指南

## 📋 项目概述

SuperBizAgent 是一个智能业务代理系统，支持PDF文档的RAG（检索增强生成）功能。系统包含以下核心组件：

- **前端服务**: 基于HTML/JavaScript的用户界面
- **后端服务**: Go语言实现的API服务
- **Marker服务**: PDF到Markdown转换服务
- **Milvus服务**: 向量数据库用于知识存储和检索

## 🚀 启动步骤

### 1. 环境准备

确保系统已安装以下依赖：
- Docker & Docker Compose
- Go 1.24+
- Python 3.9+
- Node.js (可选，用于前端开发)

### 2. 服务启动顺序

#### 2.1 启动基础设施服务

```bash
# 进入项目目录
cd /Users/ryme/GolandProjects/SuperBizAgent

# 启动Milvus向量数据库集群
cd manifest/docker
docker-compose up -d

# 等待服务启动完成（约1-2分钟）
docker ps | grep milvus
```

#### 2.2 启动Marker PDF转换服务

```bash
# 返回项目根目录
cd ../..

# 启动Marker服务
cd manifest/marker-service
docker-compose up -d

# 检查服务健康状态
curl -X GET http://localhost:8002/health
```

#### 2.3 启动后端服务

```bash
# 返回项目根目录
cd ../..

# 启动Go后端服务
go run main.go

# 服务将在端口6872启动
```

#### 2.4 启动前端服务

```bash
# 在新终端窗口中启动前端
cd SuperBizAgentFrontend
./start.sh

# 前端将在端口8080启动
# 访问地址: http://localhost:8080
```

### 3. 服务验证

#### 3.1 检查服务状态

```bash
# 检查所有Docker服务
docker ps | grep -E "(marker|milvus)"

# 检查端口占用
lsof -i :8080  # 前端
lsof -i :6872  # 后端
lsof -i :8002  # Marker服务
lsof -i :19530 # Milvus
```

#### 3.2 功能测试

```bash
# 测试Marker服务
curl -X POST http://localhost:8002/convert/document \
  -F "file=@test_document.pdf" \
  -F "output_format=markdown"

# 测试后端API
curl -X POST http://localhost:6872/api/chat \
  -H "Content-Type: application/json" \
  -d '{"Id": "test_001", "Question": "你好"}'

# 测试Milvus连接
curl -X GET http://localhost:9091/healthz
```

### 4. 常见问题解决

#### 4.1 端口冲突
```bash
# 查找并终止占用端口的进程
lsof -i :8080 | grep LISTEN
kill -9 <PID>
```

#### 4.2 Docker服务启动失败
```bash
# 清理Docker资源
docker system prune -f
docker volume prune -f

# 重新启动服务
docker-compose down
docker-compose up -d
```

#### 4.3 Marker服务无响应
```bash
# 重启Marker容器
docker restart marker-pdf-converter

# 查看日志
docker logs marker-pdf-converter --tail 50
```

### 5. 项目目录结构

```
SuperBizAgent/
├── SuperBizAgentFrontend/     # 前端代码
├── api/                      # API定义
├── internal/                 # 后端核心代码
│   ├── ai/                   # AI相关组件
│   ├── controller/           # 控制器
│   └── logic/                # 业务逻辑
├── manifest/                 # 部署配置
│   ├── config/               # 配置文件
│   ├── docker/               # Milvus Docker配置
│   ├── marker-service/       # Marker服务配置
│   └── manage.sh             # 统一管理脚本
├── docs/                     # 文档
└── go.mod                    # Go模块文件
```

### 6. 配置文件说明

#### 6.1 主配置文件 (manifest/config/config.yaml)
```yaml
server:
  address: ":8000"
  
ds_think_chat_model:
  api_key: "your-api-key"
  base_url: "https://ark.cn-beijing.volces.com/api/v3"
  model: "deepseek-v3-1-terminus"

marker_service:
  endpoint: "http://localhost:8002"

file_dir: "/Users/ryme/GolandProjects/SuperBizAgent/internal/ai/cmd/knowledge_cmd/docs"
```

### 7. 停止服务

```bash
# 停止所有服务
cd manifest
./manage.sh stop-all

# 或者分别停止
docker-compose -f docker/docker-compose.yml down
docker-compose -f marker-service/docker-compose.yml down
```

### 8. 开发建议

1. **分支管理**: 使用feature分支进行开发，定期合并到dev-steady
2. **服务隔离**: 开发时可单独重启某个服务而不影响其他服务
3. **日志监控**: 定期检查各服务日志，及时发现问题
4. **配置同步**: 确保各环境配置文件一致性

## 📞 技术支持

如有问题，请检查：
1. Docker服务是否正常运行
2. 端口是否被正确占用
3. 配置文件路径是否正确
4. 网络连接是否正常