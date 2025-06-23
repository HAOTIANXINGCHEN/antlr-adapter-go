package common

import (
	"strings"
)

type LanguageType struct {
	Language string
	Prefixes []string
}

var LanguageTypes = []LanguageType{
	{Language: "Java", Prefixes: []string{".java"}},
	{Language: "C++", Prefixes: []string{".cpp", ".cc", ".cxx", ".cp", ".h"}},
	{Language: "C#", Prefixes: []string{".cs"}},
	{Language: "C", Prefixes: []string{".c"}},
}

// 根据文件名获取对应 LanguageType，找不到返回 nil
func GetLanguageType(fileName string) *LanguageType {
	if fileName == "" || !strings.Contains(fileName, ".") {
		return nil
	}
	dotIndex := strings.LastIndex(fileName, ".")
	ext := strings.ToLower(fileName[dotIndex:])

	for _, lang := range LanguageTypes {
		for _, prefix := range lang.Prefixes {
			if prefix == ext {
				return &lang
			}
		}
	}
	return nil
}
