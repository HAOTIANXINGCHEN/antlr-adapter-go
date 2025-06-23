package analyzer

//
//import (
//	"antlr-adapter-go/common"
//	//"antlr-adapter-go/service"
//	"github.com/gin-gonic/gin"
//	"net/http"
//)
//
//func AnalyzeCode(c *gin.Context) {
//	var req common.CodeFileRequest
//	if err := c.ShouldBindJSON(&req); err != nil {
//		c.JSON(http.StatusBadRequest, common.Failure("请求参数错误"))
//		return
//	}
//
//	if req.FileName == "" || req.FileSource == "" {
//		c.JSON(http.StatusBadRequest, common.Failure("fileName 或 fileSource 不能为空"))
//		return
//	}
//
//	result := service.DispatchByCode(req)
//	c.JSON(http.StatusOK, common.Success(result))
//}
//
//func AnalyzeFile(c *gin.Context) {
//	file, err := c.FormFile("file")
//	if err != nil {
//		c.JSON(http.StatusBadRequest, common.Failure("请上传文件"))
//		return
//	}
//
//	tempDir, filePath, err := common.SaveTempFile(file)
//	if err != nil {
//		c.JSON(http.StatusInternalServerError, common.Failure("保存失败: "+err.Error()))
//		return
//	}
//	defer common.CleanupTempFiles(tempDir, filePath)
//
//	result, err := service.DispatchByFile(filePath)
//	if err != nil {
//		c.JSON(http.StatusInternalServerError, common.Failure("分析失败: "+err.Error()))
//		return
//	}
//
//	c.JSON(http.StatusOK, common.Success(result))
//}
