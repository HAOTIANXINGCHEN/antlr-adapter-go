package common

// CodeFileAnalyzerVO 结构体
type CodeFileAnalyzerVO struct {
	ClassName       string `json:"className"`
	MethodName      string `json:"methodName"`
	MethodStartLine int    `json:"methodStartLine"`
	MethodEndLine   int    `json:"methodEndLine"`
}
