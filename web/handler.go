package web

import (
	"antlr-adapter-go/analyzer"
	"antlr-adapter-go/common"
	"github.com/gin-gonic/gin"
	"io/ioutil"
	"net/http"
)

// AnalyzeCode 基于文件内容的代码分析
func AnalyzeCode(c *gin.Context) {
	var req common.CodeFileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, common.JsonResult[any]{
			Code: "400",
			Msg:  "请求参数错误: " + err.Error(),
			Data: nil,
		})
		return
	}

	if req.FileName == "" || req.FileSource == "" {
		c.JSON(http.StatusBadRequest, common.JsonResult[any]{
			Code: "400",
			Msg:  "fileName 或 fileSource 不能为空",
			Data: nil,
		})
		return
	}

	result, err := analyzer.AnalyzeCodeFromString(req.FileSource, req.FileName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, common.JsonResult[any]{
			Code: "500",
			Msg:  "分析失败: " + err.Error(),
			Data: nil,
		})
		return
	}

	c.JSON(http.StatusOK, common.JsonResult[[]common.CodeFileAnalyzerVO]{
		Code: "200",
		Msg:  "success",
		Data: result,
	})
}

// AnalyzeFile 基于上传文件的代码分析
func AnalyzeFile(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, common.JsonResult[any]{
			Code: "400",
			Msg:  "上传文件不能为空: " + err.Error(),
			Data: nil,
		})
		return
	}

	src, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, common.JsonResult[any]{
			Code: "500",
			Msg:  "文件打开失败: " + err.Error(),
			Data: nil,
		})
		return
	}
	defer src.Close()

	content, err := ioutil.ReadAll(src)
	if err != nil {
		c.JSON(http.StatusInternalServerError, common.JsonResult[any]{
			Code: "500",
			Msg:  "文件读取失败: " + err.Error(),
			Data: nil,
		})
		return
	}

	result, err := analyzer.AnalyzeCodeFromString(string(content), file.Filename)
	if err != nil {
		c.JSON(http.StatusInternalServerError, common.JsonResult[any]{
			Code: "500",
			Msg:  "分析失败: " + err.Error(),
			Data: nil,
		})
		return
	}

	c.JSON(http.StatusOK, common.JsonResult[[]common.CodeFileAnalyzerVO]{
		Code: "200",
		Msg:  "success",
		Data: result,
	})
}
