package main

import (
	"antlr-adapter-go/web"
	"flag"
	"fmt"
	"github.com/gin-gonic/gin"
	"os"
)

func main() {
	// 1. 命令行参数（默认值 8989）
	portFlag := flag.String("port", "8989", "port to run the server on")
	flag.Parse()

	// 2. 环境变量优先级更高
	port := os.Getenv("PORT")
	if port == "" {
		port = *portFlag
	}

	// 3. 启动服务
	fmt.Printf("服务器启动，监听端口: %s\n", port)

	r := gin.Default()
	api := r.Group("/analyze")
	{
		api.POST("/analyzeCode", web.AnalyzeCode)
		api.POST("/analyzeFile", web.AnalyzeFile)
	}

	r.Run(":" + port)
}
