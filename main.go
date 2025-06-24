package main

import (
	"antlr-adapter-go/web"
	"github.com/gin-gonic/gin"
	"os"
)

func main() {
	r := gin.Default()

	api := r.Group("/analyze")
	{
		api.POST("/analyzeCode", web.AnalyzeCode)
		api.POST("/analyzeFile", web.AnalyzeFile)
	}

	// 从环境变量 PORT 获取端口号，默认8989
	port := os.Getenv("PORT")
	if port == "" {
		port = "8989"
	}

	r.Run(":" + port) // 启动监听
}
