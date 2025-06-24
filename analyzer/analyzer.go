package analyzer

import (
	"antlr-adapter-go/analyzers/antlr4/c"
	"antlr-adapter-go/analyzers/antlr4/cpp"
	"antlr-adapter-go/analyzers/antlr4/csharp"
	"antlr-adapter-go/analyzers/antlr4/golang"
	"antlr-adapter-go/analyzers/antlr4/java"
	"antlr-adapter-go/common"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// 自动根据语言推断，从代码字符串分析
func AnalyzeCodeFromString(code string, fileName string) ([]common.CodeFileAnalyzerVO, error) {
	lang := common.DetectLanguage(fileName)
	if lang == "" {
		return nil, fmt.Errorf("无法识别语言，文件名: %s", fileName)
	}
	switch strings.ToLower(lang) {
	case "c":
		return c.AnalyzeFromString(code), nil
	case "cpp":
		return cpp.AnalyzeFromString(code), nil
	case "csharp":
		return csharp.AnalyzeFromString(code), nil
	case "java":
		return java.AnalyzeFromString(code), nil
	case "go":
		return golang.AnalyzeFromString(code), nil
	default:
		return nil, fmt.Errorf("不支持的语言类型: %s", lang)
	}
}

// 自动根据文件扩展名推断语言，读取文件内容后分析
func AnalyzeCodeFromFile(filePath string) ([]common.CodeFileAnalyzerVO, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}
	fileName := filepath.Base(filePath)
	return AnalyzeCodeFromString(string(content), fileName)
}
