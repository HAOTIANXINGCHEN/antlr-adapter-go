package common

// CodeFileAnalyzerVO 结构体
type CodeFileAnalyzerVO struct {
	MethodName      string `json:"methodName"`
	MethodStartLine int    `json:"methodStartLine"`
	MethodEndLine   int    `json:"methodEndLine"`
}

type CodeFileRequest struct {
	FileName   string `json:"fileName"`
	FileSource string `json:"fileSource"`
}

// JsonResult 统一响应结构体
type JsonResult[T any] struct {
	Code string `json:"code"` // 状态码，"200" 表示成功，其他表示错误
	Msg  string `json:"msg"`  // 提示信息
	Data T      `json:"data"` // 数据主体
}
