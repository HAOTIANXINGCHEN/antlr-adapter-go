package csharp

import (
	"github.com/antlr4-go/antlr/v4"
)

// CSharpLexerBase 自定义基础Lexer，继承自antlr.BaseLexer
type CSharpLexerBase struct {
	*antlr.BaseLexer

	interpolatedStringLevel int
	interpolatedVerbatiums  []bool // 模拟Stack<bool>
	curlyLevels             []int  // 模拟Stack<int>
	verbatium               bool
}

// 构造函数，创建CSharpLexerBase实例
func NewCSharpLexerBase(input antlr.CharStream) *CSharpLexerBase {
	base := antlr.NewBaseLexer(input)
	return &CSharpLexerBase{
		BaseLexer:               base,
		interpolatedStringLevel: 0,
		interpolatedVerbatiums:  make([]bool, 0),
		curlyLevels:             make([]int, 0),
		verbatium:               false,
	}
}

// 入栈辅助：bool
func (l *CSharpLexerBase) pushVerbatium(v bool) {
	l.interpolatedVerbatiums = append(l.interpolatedVerbatiums, v)
}

// 出栈辅助：bool
func (l *CSharpLexerBase) popVerbatium() bool {
	if len(l.interpolatedVerbatiums) == 0 {
		return false
	}
	v := l.interpolatedVerbatiums[len(l.interpolatedVerbatiums)-1]
	l.interpolatedVerbatiums = l.interpolatedVerbatiums[:len(l.interpolatedVerbatiums)-1]
	return v
}

// 查看栈顶辅助：bool
func (l *CSharpLexerBase) peekVerbatium() bool {
	if len(l.interpolatedVerbatiums) == 0 {
		return false
	}
	return l.interpolatedVerbatiums[len(l.interpolatedVerbatiums)-1]
}

// 入栈辅助：int
func (l *CSharpLexerBase) pushCurlyLevel(v int) {
	l.curlyLevels = append(l.curlyLevels, v)
}

// 出栈辅助：int
func (l *CSharpLexerBase) popCurlyLevel() int {
	if len(l.curlyLevels) == 0 {
		return 0
	}
	v := l.curlyLevels[len(l.curlyLevels)-1]
	l.curlyLevels = l.curlyLevels[:len(l.curlyLevels)-1]
	return v
}

// 查看栈顶辅助：int
func (l *CSharpLexerBase) peekCurlyLevel() int {
	if len(l.curlyLevels) == 0 {
		return 0
	}
	return l.curlyLevels[len(l.curlyLevels)-1]
}

// 开始普通插值字符串
func (l *CSharpLexerBase) OnInterpolatedRegularStringStart() {
	l.interpolatedStringLevel++
	l.pushVerbatium(false)
	l.verbatium = false
}

// 开始文字插值字符串（verbatium）
func (l *CSharpLexerBase) OnInterpolatedVerbatiumStringStart() {
	l.interpolatedStringLevel++
	l.pushVerbatium(true)
	l.verbatium = true
}

// 遇到 '{' 括号
func (l *CSharpLexerBase) OnOpenBrace() {
	if l.interpolatedStringLevel > 0 {
		level := l.popCurlyLevel()
		l.pushCurlyLevel(level + 1)
	}
}

// 遇到 '}' 括号
func (l *CSharpLexerBase) OnCloseBrace() {
	if l.interpolatedStringLevel > 0 {
		level := l.popCurlyLevel()
		l.pushCurlyLevel(level - 1)
		if l.peekCurlyLevel() == 0 {
			l.popCurlyLevel()
			l.Skip()
			l.PopMode()
		}
	}
}

// 遇到 ':'
func (l *CSharpLexerBase) OnColon() {
	if l.interpolatedStringLevel > 0 {
		ind := 1
		switchToFormatString := true
		for {
			la := l.InputStream().LA(ind)
			if la == '}' {
				break
			}
			if la == ':' || la == ')' {
				switchToFormatString = false
				break
			}
			ind++
		}
		if switchToFormatString {
			l.SetMode(CSharpLexerINTERPOLATION_FORMAT) // 需要你定义CSharpLexerINTERPOLATION_FORMAT常量
		}
	}
}

// '{' 括号里面
func (l *CSharpLexerBase) OpenBraceInside() {
	l.pushCurlyLevel(1)
}

// 双引号里面关闭
func (l *CSharpLexerBase) OnDoubleQuoteInside() {
	l.interpolatedStringLevel--
	l.popVerbatium()
	l.verbatium = l.peekVerbatium()
}

// '}' 括号里面关闭
func (l *CSharpLexerBase) OnCloseBraceInside() {
	l.popCurlyLevel()
}

// 判断是否普通字符
func (l *CSharpLexerBase) IsRegularCharInside() bool {
	return !l.verbatium
}

// 判断是否文字双引号
func (l *CSharpLexerBase) IsVerbatiumDoubleQuoteInside() bool {
	return l.verbatium
}

func (l *CSharpLexerBase) InputStream() antlr.CharStream {
	return l.BaseLexer.GetInputStream()
}
