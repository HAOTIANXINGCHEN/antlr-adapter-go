// Code generated from CSharpPreprocessorParser.g4 by ANTLR 4.13.2. DO NOT EDIT.

package csharp // CSharpPreprocessorParser
import "github.com/antlr4-go/antlr/v4"

// BaseCSharpPreprocessorParserListener is a complete listener for a parse tree produced by CSharpPreprocessorParser.
type BaseCSharpPreprocessorParserListener struct{}

var _ CSharpPreprocessorParserListener = &BaseCSharpPreprocessorParserListener{}

// VisitTerminal is called when a terminal node is visited.
func (s *BaseCSharpPreprocessorParserListener) VisitTerminal(node antlr.TerminalNode) {}

// VisitErrorNode is called when an error node is visited.
func (s *BaseCSharpPreprocessorParserListener) VisitErrorNode(node antlr.ErrorNode) {}

// EnterEveryRule is called when any rule is entered.
func (s *BaseCSharpPreprocessorParserListener) EnterEveryRule(ctx antlr.ParserRuleContext) {}

// ExitEveryRule is called when any rule is exited.
func (s *BaseCSharpPreprocessorParserListener) ExitEveryRule(ctx antlr.ParserRuleContext) {}

// EnterPreprocessorDeclaration is called when production preprocessorDeclaration is entered.
func (s *BaseCSharpPreprocessorParserListener) EnterPreprocessorDeclaration(ctx *PreprocessorDeclarationContext) {
}

// ExitPreprocessorDeclaration is called when production preprocessorDeclaration is exited.
func (s *BaseCSharpPreprocessorParserListener) ExitPreprocessorDeclaration(ctx *PreprocessorDeclarationContext) {
}

// EnterPreprocessorConditional is called when production preprocessorConditional is entered.
func (s *BaseCSharpPreprocessorParserListener) EnterPreprocessorConditional(ctx *PreprocessorConditionalContext) {
}

// ExitPreprocessorConditional is called when production preprocessorConditional is exited.
func (s *BaseCSharpPreprocessorParserListener) ExitPreprocessorConditional(ctx *PreprocessorConditionalContext) {
}

// EnterPreprocessorLine is called when production preprocessorLine is entered.
func (s *BaseCSharpPreprocessorParserListener) EnterPreprocessorLine(ctx *PreprocessorLineContext) {}

// ExitPreprocessorLine is called when production preprocessorLine is exited.
func (s *BaseCSharpPreprocessorParserListener) ExitPreprocessorLine(ctx *PreprocessorLineContext) {}

// EnterPreprocessorDiagnostic is called when production preprocessorDiagnostic is entered.
func (s *BaseCSharpPreprocessorParserListener) EnterPreprocessorDiagnostic(ctx *PreprocessorDiagnosticContext) {
}

// ExitPreprocessorDiagnostic is called when production preprocessorDiagnostic is exited.
func (s *BaseCSharpPreprocessorParserListener) ExitPreprocessorDiagnostic(ctx *PreprocessorDiagnosticContext) {
}

// EnterPreprocessorRegion is called when production preprocessorRegion is entered.
func (s *BaseCSharpPreprocessorParserListener) EnterPreprocessorRegion(ctx *PreprocessorRegionContext) {
}

// ExitPreprocessorRegion is called when production preprocessorRegion is exited.
func (s *BaseCSharpPreprocessorParserListener) ExitPreprocessorRegion(ctx *PreprocessorRegionContext) {
}

// EnterPreprocessorPragma is called when production preprocessorPragma is entered.
func (s *BaseCSharpPreprocessorParserListener) EnterPreprocessorPragma(ctx *PreprocessorPragmaContext) {
}

// ExitPreprocessorPragma is called when production preprocessorPragma is exited.
func (s *BaseCSharpPreprocessorParserListener) ExitPreprocessorPragma(ctx *PreprocessorPragmaContext) {
}

// EnterPreprocessorNullable is called when production preprocessorNullable is entered.
func (s *BaseCSharpPreprocessorParserListener) EnterPreprocessorNullable(ctx *PreprocessorNullableContext) {
}

// ExitPreprocessorNullable is called when production preprocessorNullable is exited.
func (s *BaseCSharpPreprocessorParserListener) ExitPreprocessorNullable(ctx *PreprocessorNullableContext) {
}

// EnterDirective_new_line_or_sharp is called when production directive_new_line_or_sharp is entered.
func (s *BaseCSharpPreprocessorParserListener) EnterDirective_new_line_or_sharp(ctx *Directive_new_line_or_sharpContext) {
}

// ExitDirective_new_line_or_sharp is called when production directive_new_line_or_sharp is exited.
func (s *BaseCSharpPreprocessorParserListener) ExitDirective_new_line_or_sharp(ctx *Directive_new_line_or_sharpContext) {
}

// EnterPreprocessor_expression is called when production preprocessor_expression is entered.
func (s *BaseCSharpPreprocessorParserListener) EnterPreprocessor_expression(ctx *Preprocessor_expressionContext) {
}

// ExitPreprocessor_expression is called when production preprocessor_expression is exited.
func (s *BaseCSharpPreprocessorParserListener) ExitPreprocessor_expression(ctx *Preprocessor_expressionContext) {
}
