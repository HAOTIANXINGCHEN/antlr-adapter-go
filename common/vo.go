package common

// CodeFileAnalyzerVO 结构体
type CodeFileAnalyzerVO struct {
	ClassName       string `json:"className"`
	MethodName      string `json:"methodName"`
	MethodStartLine string `json:"methodStartLine"`
	MethodEndLine   string `json:"methodEndLine"`
}

// CodeFileVO 结构体
type CodeFileVO struct {
	FileName   string `json:"fileName"`
	FileSource string `json:"fileSource"`
}
