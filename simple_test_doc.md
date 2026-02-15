# SuperBizAgent 测试文档

## 项目简介

SuperBizAgent是一个智能业务代理系统，具有以下核心功能：

- PDF文档上传和处理
- 自动转换为Markdown格式
- 构建向量知识库
- 智能问答检索

## 主要特性

1. **文件处理**: 支持PDF、TXT、Markdown格式
2. **AI集成**: 集成大语言模型进行智能问答
3. **向量检索**: 使用Milvus进行高效相似度搜索
4. **微服务架构**: 前后端分离，模块化设计

## 技术栈

- 前端: HTML5 + JavaScript + CSS
- 后端: Go + Gin框架
- AI服务: DeepSeek大模型
- 向量数据库: Milvus
- PDF处理: Marker服务
- 容器化: Docker + Docker Compose

## 使用场景

适用于企业知识管理、文档检索、智能客服等场景。