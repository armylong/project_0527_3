package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func main() {
	fmt.Println("=========================================")
	fmt.Println("投放预算节奏建议服务 - 初始化脚本")
	fmt.Println("=========================================")

	fmt.Println("\n1. 检查 Go 环境...")
	cmd := exec.Command("go", "version")
	cmd.Stdout = os.Stdout
	cmd.Run()

	fmt.Println("\n2. 安装依赖...")
	cmd = exec.Command("go", "mod", "tidy")
	cmd.Dir = getProjectRoot()
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Printf("错误: go mod tidy 失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("依赖安装完成!")

	fmt.Println("\n3. 创建数据目录...")
	os.MkdirAll("./data", 0755)
	os.MkdirAll("./test_data", 0755)

	fmt.Println("\n4. 初始化数据库...")
	cmd = exec.Command("go", "run", "./src/seed/main.go")
	cmd.Dir = getProjectRoot()
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Printf("警告: 初始化种子数据失败: %v\n", err)
		fmt.Println("这可能是因为数据库表尚未创建。请先运行服务器一次。")
	}

	fmt.Println("\n=========================================")
	fmt.Println("初始化完成!")
	fmt.Println("=========================================")
	fmt.Println("\n启动服务器:")
	fmt.Println("  go run ./src/main.go")
	fmt.Println("\n重置数据库:")
	fmt.Println("  go run ./src/seed/main.go reset")
	fmt.Println("\n运行测试:")
	fmt.Println("  go test ./tests/... -v")
	fmt.Println("\n测试 curl 示例:")
	fmt.Println("  bash scripts/test_curl.sh")
}

func getProjectRoot() string {
	dir, _ := os.Getwd()
	return dir
}
