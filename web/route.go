package web

import (
	"github.com/gin-gonic/gin"
)

func StartServer() {
	r := gin.Default()

	//api := r.Group("/analyze")
	//{
	//	//api.POST("/analyzeCode", analyzer.AnalyzeCode)
	//	//api.POST("/analyzeFile", analyzer.AnalyzeFile)
	//}

	_ = r.Run(":8080")
}
