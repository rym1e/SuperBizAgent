# Marker PDF 转换服务

这是一个基于 Marker 的 PDF 到 Markdown 转换服务。

## 功能特性

- 支持 PDF 文件转换为 Markdown 格式
- 提供 RESTful API 接口
- 支持批量文件处理
- 自动保存转换结果到指定目录

## 目录结构

```
marker-service/
├── Dockerfile              # Docker 镜像构建文件
├── docker-compose.yml      # Docker Compose 配置
├── main.py                # 主应用程序
├── requirements.txt       # Python 依赖包
├── start.sh               # 启动脚本
└── README.md              # 本说明文件
```

## 快速开始

### 使用 Docker Compose (推荐)

```bash
# 构建并启动服务
docker-compose up -d

# 查看服务状态
docker-compose ps

# 查看日志
docker-compose logs -f
```

### 手动部署

```bash
# 安装依赖
pip install -r requirements.txt

# 启动服务
./start.sh
```

## API 接口

### 健康检查
```
GET /
```

### 单文件转换
```
POST /convert/document
```

### 批量转换
```
POST /convert/batch
```

### 健康状态检查
```
GET /health
```

## 环境变量

- `TORCH_DEVICE`: 指定计算设备 (cpu/cuda)
- `PYTHONPATH`: Python 路径设置

## 数据持久化

转换后的 Markdown 文件会保存在 `./pdf_trans_markdown` 目录中。