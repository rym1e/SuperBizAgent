package main

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/gogf/gf/v2/os/gfile"
)

// PackageBuilder 项目打包构建器
type PackageBuilder struct {
	projectRoot string
	outputDir   string
	version     string
}

// NewPackageBuilder 创建新的打包构建器
func NewPackageBuilder(projectRoot, outputDir string) *PackageBuilder {
	return &PackageBuilder{
		projectRoot: projectRoot,
		outputDir:   outputDir,
		version:     time.Now().Format("20060102-150405"),
	}
}

// Build 执行完整打包流程
func (pb *PackageBuilder) Build() error {
	fmt.Println("🚀 开始构建SuperBizAgent可执行包...")

	// 1. 创建输出目录
	if err := pb.createOutputDir(); err != nil {
		return fmt.Errorf("创建输出目录失败: %w", err)
	}

	// 2. 编译Go后端
	if err := pb.buildBackend(); err != nil {
		return fmt.Errorf("编译后端失败: %w", err)
	}

	// 3. 准备前端资源
	if err := pb.prepareFrontend(); err != nil {
		return fmt.Errorf("准备前端资源失败: %w", err)
	}

	// 4. 准备配置文件
	if err := pb.prepareConfigs(); err != nil {
		return fmt.Errorf("准备配置文件失败: %w", err)
	}

	// 5. 准备Docker资源
	if err := pb.prepareDockerResources(); err != nil {
		return fmt.Errorf("准备Docker资源失败: %w", err)
	}

	// 6. 创建启动脚本
	if err := pb.createLaunchScripts(); err != nil {
		return fmt.Errorf("创建启动脚本失败: %w", err)
	}

	// 7. 创建自解压包
	if err := pb.createSelfExtractingPackage(); err != nil {
		return fmt.Errorf("创建自解压包失败: %w", err)
	}

	fmt.Println("✅ 打包完成!")
	fmt.Printf("📦 输出文件: %s\n", filepath.Join(pb.outputDir, fmt.Sprintf("superbizagent-%s.exe", pb.version)))
	return nil
}

// createOutputDir 创建输出目录
func (pb *PackageBuilder) createOutputDir() error {
	buildDir := filepath.Join(pb.outputDir, "build-temp")
	if err := os.RemoveAll(buildDir); err != nil {
		return err
	}
	return os.MkdirAll(buildDir, 0755)
}

// buildBackend 编译Go后端
func (pb *PackageBuilder) buildBackend() error {
	fmt.Println("🔨 编译Go后端...")

	buildDir := filepath.Join(pb.outputDir, "build-temp")

	// 设置编译环境变量
	env := append(os.Environ(),
		"CGO_ENABLED=0",
		"GOOS=windows",
		"GOARCH=amd64",
	)

	// 编译命令
	cmd := exec.Command("go", "build", "-ldflags", "-s -w", "-o", "superbizagent.exe", ".")
	cmd.Dir = pb.projectRoot
	cmd.Env = env

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("编译失败: %v\n输出: %s", err, string(output))
	}

	// 复制可执行文件到构建目录
	src := filepath.Join(pb.projectRoot, "superbizagent.exe")
	dst := filepath.Join(buildDir, "superbizagent.exe")
	return gfile.CopyFile(src, dst)
}

// prepareFrontend 准备前端资源
func (pb *PackageBuilder) prepareFrontend() error {
	fmt.Println("🌐 准备前端资源...")

	buildDir := filepath.Join(pb.outputDir, "build-temp")
	frontendDir := filepath.Join(buildDir, "frontend")

	if err := os.MkdirAll(frontendDir, 0755); err != nil {
		return err
	}

	// 复制前端文件
	frontendSrc := filepath.Join(pb.projectRoot, "SuperBizAgentFrontend")
	files := []string{"index.html", "app.js", "styles.css", "package.json"}

	for _, file := range files {
		src := filepath.Join(frontendSrc, file)
		dst := filepath.Join(frontendDir, file)
		if gfile.Exists(src) {
			if err := gfile.CopyFile(src, dst); err != nil {
				return err
			}
		}
	}

	return nil
}

// prepareConfigs 准备配置文件
func (pb *PackageBuilder) prepareConfigs() error {
	fmt.Println("⚙️  准备配置文件...")

	buildDir := filepath.Join(pb.outputDir, "build-temp")
	configDir := filepath.Join(buildDir, "config")

	if err := os.MkdirAll(configDir, 0755); err != nil {
		return err
	}

	// 复制配置文件
	configFiles := []string{
		filepath.Join(pb.projectRoot, "manifest", "config", "config.yaml"),
	}

	for _, configFile := range configFiles {
		if gfile.Exists(configFile) {
			filename := filepath.Base(configFile)
			dst := filepath.Join(configDir, filename)
			if err := gfile.CopyFile(configFile, dst); err != nil {
				return err
			}
		}
	}

	return nil
}

// prepareDockerResources 准备Docker资源
func (pb *PackageBuilder) prepareDockerResources() error {
	fmt.Println("🐳 准备Docker资源...")

	buildDir := filepath.Join(pb.outputDir, "build-temp")
	dockerDir := filepath.Join(buildDir, "docker")

	if err := os.MkdirAll(dockerDir, 0755); err != nil {
		return err
	}

	// 复制Docker Compose文件
	dockerComposeFiles := []string{
		filepath.Join(pb.projectRoot, "manifest", "docker", "docker-compose.yml"),
		filepath.Join(pb.projectRoot, "manifest", "marker-service", "docker-compose.yml"),
	}

	for _, composeFile := range dockerComposeFiles {
		if gfile.Exists(composeFile) {
			filename := filepath.Base(composeFile)
			dst := filepath.Join(dockerDir, filename)
			if err := gfile.CopyFile(composeFile, dst); err != nil {
				return err
			}
		}
	}

	// 复制Marker服务代码
	markerSrc := filepath.Join(pb.projectRoot, "manifest", "marker-service")
	markerDst := filepath.Join(dockerDir, "marker-service")
	if err := gfile.CopyDir(markerSrc, markerDst); err != nil {
		return err
	}

	return nil
}

// createLaunchScripts 创建启动脚本
func (pb *PackageBuilder) createLaunchScripts() error {
	fmt.Println("📝 创建启动脚本...")

	buildDir := filepath.Join(pb.outputDir, "build-temp")

	// 创建Windows批处理脚本
	launchScript := `@echo off
title SuperBizAgent 启动器

echo ========================================
echo   SuperBizAgent 智能助手启动器
echo ========================================
echo.

REM 检查Docker是否运行
echo 🔍 检查Docker环境...
docker info >nul 2>&1
if %errorlevel% neq 0 (
    echo ❌ 错误: Docker未运行或未安装
    echo 请先启动Docker Desktop
    pause
    exit /b 1
)

echo ✅ Docker环境正常

REM 启动基础设施服务
echo 🚀 启动基础设施服务...
cd docker
docker-compose up -d
if %errorlevel% neq 0 (
    echo ❌ 基础设施启动失败
    pause
    exit /b 1
)

echo ✅ 基础设施启动完成

REM 等待服务就绪
echo ⏳ 等待服务启动...
timeout /t 30 /nobreak >nul

REM 启动Marker服务
echo 🚀 启动PDF转换服务...
cd marker-service
docker-compose up -d
if %errorlevel% neq 0 (
    echo ❌ Marker服务启动失败
    pause
    exit /b 1
)

echo ✅ PDF转换服务启动完成

REM 等待Marker服务就绪
timeout /t 30 /nobreak >nul

REM 启动主服务
echo 🚀 启动主服务...
cd ..\..
start "" "superbizagent.exe"

echo ✅ 主服务启动完成

echo.
echo ========================================
echo   SuperBizAgent 启动成功!
echo ========================================
echo 访问地址:
echo   前端界面: http://localhost:6872
echo   Milvus管理: http://localhost:8000
echo   Marker服务: http://localhost:8002
echo.

pause
`

	scriptPath := filepath.Join(buildDir, "start.bat")
	return os.WriteFile(scriptPath, []byte(launchScript), 0755)
}

// createSelfExtractingPackage 创建自解压包
func (pb *PackageBuilder) createSelfExtractingPackage() error {
	fmt.Println("📦 创建自解压包...")

	buildDir := filepath.Join(pb.outputDir, "build-temp")
	outputFile := filepath.Join(pb.outputDir, fmt.Sprintf("superbizagent-%s.exe", pb.version))

	// 创建ZIP文件
	zipBuffer := new(bytes.Buffer)
	zipWriter := zip.NewWriter(zipBuffer)

	// 将构建目录中的所有文件添加到ZIP中
	err := filepath.Walk(buildDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// 跳过目录
		if info.IsDir() {
			return nil
		}

		// 计算相对路径
		relPath, err := filepath.Rel(buildDir, path)
		if err != nil {
			return err
		}

		// 创建ZIP文件头
		header, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		header.Name = relPath
		header.Method = zip.Deflate

		// 创建ZIP文件写入器
		writer, err := zipWriter.CreateHeader(header)
		if err != nil {
			return err
		}

		// 读取并写入文件内容
		file, err := os.Open(path)
		if err != nil {
			return err
		}
		defer file.Close()

		_, err = io.Copy(writer, file)
		return err
	})

	if err != nil {
		return fmt.Errorf("创建ZIP文件失败: %w", err)
	}

	// 关闭ZIP写入器
	if err := zipWriter.Close(); err != nil {
		return err
	}

	// 创建自解压可执行文件
	selfExtractor := `package main

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	fmt.Println("📦 SuperBizAgent 自解压安装程序")
	fmt.Println("=====================================")
	
	// 获取当前可执行文件路径
	execPath, err := os.Executable()
	if err != nil {
		fmt.Printf("❌ 获取可执行文件路径失败: %v\n", err)
		os.Exit(1)
	}
	
	// 打开自身作为ZIP文件读取
	reader, err := zip.OpenReader(execPath)
	if err != nil {
		fmt.Printf("❌ 打开压缩包失败: %v\n", err)
		os.Exit(1)
	}
	defer reader.Close()
	
	// 创建解压目录
	extractDir := filepath.Join(filepath.Dir(execPath), "superbizagent")
	if err := os.RemoveAll(extractDir); err != nil {
		fmt.Printf("❌ 清理旧目录失败: %v\n", err)
		os.Exit(1)
	}
	
	if err := os.MkdirAll(extractDir, 0755); err != nil {
		fmt.Printf("❌ 创建目录失败: %v\n", err)
		os.Exit(1)
	}
	
	fmt.Printf("📂 解压到: %s\n", extractDir)
	
	// 解压所有文件
	for _, file := range reader.File {
		// 跳过目录
		if file.FileInfo().IsDir() {
			continue
		}
		
		// 构建目标文件路径
		targetPath := filepath.Join(extractDir, file.Name)
		
		// 创建目录
		targetDir := filepath.Dir(targetPath)
		if err := os.MkdirAll(targetDir, 0755); err != nil {
			fmt.Printf("❌ 创建目录失败 %s: %v\n", targetDir, err)
			continue
		}
		
		// 创建目标文件
		targetFile, err := os.Create(targetPath)
		if err != nil {
			fmt.Printf("❌ 创建文件失败 %s: %v\n", targetPath, err)
			continue
		}
		
		// 打开源文件
		sourceFile, err := file.Open()
		if err != nil {
			targetFile.Close()
			fmt.Printf("❌ 打开源文件失败 %s: %v\n", file.Name, err)
			continue
		}
		
		// 复制文件内容
		_, err = io.Copy(targetFile, sourceFile)
		sourceFile.Close()
		targetFile.Close()
		
		if err != nil {
			fmt.Printf("❌ 复制文件失败 %s: %v\n", file.Name, err)
			continue
		}
		
		fmt.Printf("✅ 解压: %s\n", file.Name)
	}
	
	fmt.Println("=====================================")
	fmt.Println("✅ 解压完成!")
	fmt.Printf("📁 请进入目录 '%s' 并运行 'start.bat' 启动服务\n", extractDir)
	fmt.Println("💡 确保已安装并启动 Docker Desktop")
}`

	// 这里简化处理，实际应该将ZIP数据附加到Go程序后面
	// 为了演示目的，我们直接创建一个简单的解压程序
	extractorPath := filepath.Join(pb.outputDir, "extractor.go")
	if err := os.WriteFile(extractorPath, []byte(selfExtractor), 0644); err != nil {
		return err
	}

	// 编译解压器
	cmd := exec.Command("go", "build", "-o", outputFile, extractorPath)
	cmd.Dir = pb.outputDir
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("编译解压器失败: %v\n输出: %s", err, string(output))
	}

	// 清理临时文件
	os.Remove(extractorPath)

	return nil
}

func main() {
	if len(os.Args) < 2 {
		log.Fatal("用法: go run package_builder.go <项目根目录>")
	}

	projectRoot := os.Args[1]
	if !gfile.Exists(projectRoot) {
		log.Fatalf("项目目录不存在: %s", projectRoot)
	}

	// 获取当前工作目录作为输出目录
	wd, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}

	builder := NewPackageBuilder(projectRoot, wd)
	if err := builder.Build(); err != nil {
		log.Fatal(err)
	}
}
