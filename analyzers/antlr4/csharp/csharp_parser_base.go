package csharp

import (
	"github.com/antlr4-go/antlr/v4"
)

// CSharpParserBase 自定义解析器基类，扩展antlr.BaseParser
type CSharpParserBase struct {
	*antlr.BaseParser
}

// 构造函数
func NewCSharpParserBase(input antlr.TokenStream) *CSharpParserBase {
	return &CSharpParserBase{BaseParser: antlr.NewBaseParser(input)}
}

// 另一个构造函数，带输出和错误输出（如果需要，antlr-go可能没有完全对应接口，这里简化）
func NewCSharpParserBaseWithOutput(input antlr.TokenStream /*, output io.Writer, errorOutput io.Writer */) *CSharpParserBase {
	// ANTLR Go的BaseParser构造函数没有接收输出流参数，简化实现
	return &CSharpParserBase{BaseParser: antlr.NewBaseParser(input)}
}

// 判断当前上下文是否为局部变量声明（示例，需根据实际语法树结构调整）
func (p *CSharpParserBase) IsLocalVariableDeclaration() bool {
	// 获取当前解析上下文
	ctx := p.GetParserRuleContext()

	// 假设 Local_variable_declarationContext 在 csharp 包里有对应结构体，类型断言示例
	localVarDeclCtx, ok := ctx.(*Local_variable_declarationContext)
	if !ok {
		return true // 不是局部变量声明上下文时返回 true
	}

	localVarTypeCtx := localVarDeclCtx.Local_variable_type()
	if localVarTypeCtx == nil {
		return true
	}

	// 判断类型文本是否是 "var"
	if localVarTypeCtx.GetText() == "var" {
		return false
	}
	return true
}

// --- 你需要在 csharp 包中定义 Local_variable_declarationContext 和 Local_variable_typeContext 等解析器上下文结构体，
// 或者用接口方式匹配对应的 ANTLR 自动生成代码结构。
