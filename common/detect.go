package common

import (
	"path/filepath"
	"strings"
)

func DetectLanguage(fileName string) string {
	ext := strings.ToLower(filepath.Ext(fileName))
	switch ext {
	case ".c":
		return "c"
	case ".cpp", ".cc", ".cxx", ".cp", ".h":
		return "cpp"
	case ".cs":
		return "csharp"
	case ".java":
		return "java"
	case ".go":
		return "go"
	default:
		return ""
	}
}
