//go:build mage

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/magefile/mage/mg"
	"github.com/magefile/mage/sh"
)

const (
	binaryName = "ancient-texts-server"
	mainPkg    = "./cmd/server"
)

var Default = Build

// Build 编译项目
func Build() error {
	fmt.Println("🔨 正在构建古典文献数字化标注平台...")

	os.Setenv("CGO_ENABLED", "1")

	output := getBinaryPath()
	args := []string{
		"build",
		"-ldflags", "-s -w",
		"-o", output,
		mainPkg,
	}

	if err := sh.Run("go", args...); err != nil {
		return fmt.Errorf("构建失败: %w", err)
	}

	fmt.Printf("✅ 构建成功! 二进制文件: %s\n", output)
	return nil
}

// Run 编译并运行服务器
func Run() error {
	mg.Deps(Build)
	fmt.Println("🚀 启动服务器...")
	return sh.Run(getBinaryPath())
}

// Dev 开发模式运行（使用go run）
func Dev() error {
	fmt.Println("🔧 开发模式启动...")
	return sh.Run("go", "run", mainPkg)
}

// Test 运行所有测试
func Test() error {
	fmt.Println("🧪 运行测试...")
	return sh.Run("go", "test", "-v", "./...")
}

// TestCover 运行测试并生成覆盖率报告
func TestCover() error {
	fmt.Println("📊 生成测试覆盖率报告...")
	if err := sh.Run("go", "test", "-coverprofile=coverage.txt", "./..."); err != nil {
		return err
	}
	return sh.Run("go", "tool", "cover", "-html=coverage.txt", "-o=coverage.html")
}

// Lint 运行代码检查
func Lint() error {
	fmt.Println("🔍 运行代码检查...")
	if err := sh.Run("go", "vet", "./..."); err != nil {
		return err
	}
	fmt.Println("✅ go vet 检查通过")

	if _, err := sh.Output("which", "golint"); err == nil {
		return sh.Run("golint", "./...")
	}
	fmt.Println("ℹ️  未安装 golint，跳过")
	return nil
}

// Clean 清理构建产物
func Clean() error {
	fmt.Println("🧹 清理构建产物...")

	filesToRemove := []string{
		getBinaryPath(),
		"coverage.txt",
		"coverage.html",
		"mage_output_file.go",
	}

	for _, f := range filesToRemove {
		if err := os.RemoveAll(f); err != nil {
			fmt.Printf("⚠️  删除失败: %s\n", f)
		}
	}

	fmt.Println("✅ 清理完成")
	return nil
}

// Migrate 执行数据库迁移
func Migrate() error {
	fmt.Println("🗄️  执行数据库迁移...")

	migrationsDir := "./migrations"
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://postgres:postgres@localhost:5432/ancient_texts?sslmode=disable"
	}

	fmt.Printf("使用数据库: %s\n", dsn)

	files, err := filepath.Glob(filepath.Join(migrationsDir, "*.sql"))
	if err != nil {
		return fmt.Errorf("读取迁移文件失败: %w", err)
	}

	for _, file := range files {
		fmt.Printf("执行迁移: %s\n", filepath.Base(file))
		if err := sh.Run("psql", dsn, "-f", file); err != nil {
			return fmt.Errorf("执行迁移失败 %s: %w", file, err)
		}
	}

	fmt.Println("✅ 数据库迁移完成")
	return nil
}

// Deps 安装项目依赖
func Deps() error {
	fmt.Println("📦 下载项目依赖...")
	if err := sh.Run("go", "mod", "download"); err != nil {
		return fmt.Errorf("下载依赖失败: %w", err)
	}

	fmt.Println("🔧 整理依赖...")
	if err := sh.Run("go", "mod", "tidy"); err != nil {
		return fmt.Errorf("整理依赖失败: %w", err)
	}

	fmt.Println("✅ 依赖安装完成")
	return nil
}

// InstallTools 安装开发工具
func InstallTools() error {
	fmt.Println("🛠️  安装开发工具...")

	tools := []string{
		"github.com/magefile/mage@latest",
		"github.com/swaggo/swag/cmd/swag@latest",
	}

	for _, tool := range tools {
		fmt.Printf("安装: %s\n", tool)
		if err := sh.Run("go", "install", tool); err != nil {
			fmt.Printf("⚠️  安装失败: %s\n", tool)
		}
	}

	fmt.Println("✅ 工具安装完成")
	return nil
}

// Release 生成发布版本
func Release() error {
	mg.Deps(Clean, Lint, Test)

	fmt.Println("📦 构建发布版本...")

	platforms := []struct {
		os   string
		arch string
	}{
		{"linux", "amd64"},
		{"linux", "arm64"},
		{"darwin", "amd64"},
		{"darwin", "arm64"},
		{"windows", "amd64"},
	}

	for _, p := range platforms {
		fmt.Printf("构建 %s/%s...\n", p.os, p.arch)

		os.Setenv("GOOS", p.os)
		os.Setenv("GOARCH", p.arch)

		ext := ""
		if p.os == "windows" {
			ext = ".exe"
		}

		output := fmt.Sprintf("dist/%s-%s-%s%s", binaryName, p.os, p.arch, ext)

		args := []string{
			"build",
			"-ldflags", "-s -w",
			"-o", output,
			mainPkg,
		}

		if err := sh.Run("go", args...); err != nil {
			return fmt.Errorf("构建 %s/%s 失败: %w", p.os, p.arch, err)
		}
	}

	fmt.Println("✅ 发布版本构建完成，输出目录: dist/")
	return nil
}

// Doc 生成API文档
func Doc() error {
	fmt.Println("📝 生成API文档...")
	if _, err := sh.Output("which", "swag"); err != nil {
		fmt.Println("⚠️  swag 未安装，请先运行: mage installTools")
		return err
	}
	return sh.Run("swag", "init", "-g", "cmd/server/main.go", "-o", "docs")
}

// Help 显示帮助信息
func Help() {
	fmt.Println(`
📚 古典文献数字化标注平台 - 构建命令

常用命令:
  mage build        - 编译项目
  mage run          - 编译并运行服务器
  mage dev          - 开发模式运行
  mage test         - 运行测试
  mage testCover    - 运行测试并生成覆盖率报告
  mage lint         - 运行代码检查
  mage clean        - 清理构建产物
  mage migrate      - 执行数据库迁移
  mage deps         - 安装项目依赖
  mage installTools - 安装开发工具
  mage release      - 生成跨平台发布版本
  mage doc          - 生成API文档
  mage help         - 显示帮助信息

环境变量:
  DATABASE_URL      - PostgreSQL连接字符串 (默认: postgres://postgres:postgres@localhost:5432/ancient_texts?sslmode=disable)
  SERVER_PORT       - 服务器端口 (默认: 8080)
`)
}

func getBinaryPath() string {
	ext := ""
	if runtime.GOOS == "windows" {
		ext = ".exe"
	}
	return binaryName + ext
}
