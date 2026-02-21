# 安全配置指南

## 🛡️ Git 安全配置

本项目已更新 `.gitignore` 文件以防止敏感数据泄露：

### 已保护的敏感文件类型

1. **配置文件**
   - `config.yaml` (包含 API 密钥、数据库连接等)
   - `*.local.yaml`, `*.dev.yaml`
   - `.env`, `.env.*`

2. **认证凭据**
   - 数据库连接字符串
   - API 密钥和令牌
   - SSH 密钥和证书文件

3. **大数据文件**
   - Milvus 向量数据库卷
   - Etcd 数据存储
   - Minio 对象存储数据

4. **临时和缓存文件**
   - 编译产物和二进制文件
   - 日志文件
   - Python 虚拟环境

### 🔧 配置文件使用说明

#### 生产环境配置
```bash
# 复制模板文件
cp manifest/config/example.config.yaml manifest/config/config.yaml

# 编辑配置文件，填入实际值
vim manifest/config/config.yaml
```

#### 开发环境配置
```bash
# 复制开发模板
cp hack/example.config.yaml hack/config.yaml

# 编辑开发配置
vim hack/config.yaml
```

### ⚠️ 重要提醒

1. **永远不要提交真实的密钥和密码**
2. **使用模板文件作为参考**
3. **定期检查 `.gitignore` 规则是否完整**
4. **团队成员应统一安全配置标准**

### 📋 敏感信息清单

以下信息绝对不能提交到版本控制：

- [ ] API 密钥和访问令牌
- [ ] 数据库用户名和密码
- [ ] 私钥和证书文件
- [ ] 内部服务地址和端口
- [ ] 用户个人信息
- [ ] 生产环境配置

### 🔍 安全检查命令

```bash
# 检查是否有敏感文件被跟踪
git ls-files | grep -E "(config\.yaml|\.env)"

# 查找可能包含敏感信息的文件
find . -name "*.yaml" -exec grep -l "api_key\|password\|secret" {} \;

# 检查大文件
git ls-files | xargs ls -la | sort -k5 -hr | head -10
```

如发现任何敏感信息已提交，请立即联系项目维护者处理。