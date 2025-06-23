// Code generated from CSharpPreprocessorParser.g4 by ANTLR 4.13.2. DO NOT EDIT.

package csharp // CSharpPreprocessorParser
import "github.com/antlr4-go/antlr/v4"

// A complete Visitor for a parse tree produced by CSharpPreprocessorParser.
type CSharpPreprocessorParserVisitor interface {
	antlr.ParseTreeVisitor

	// Visit a parse tree produced by CSharpPreprocessorParser#preprocessorDeclaration.
	VisitPreprocessorDeclaration(ctx *PreprocessorDeclarationContext) interface{}

	// Visit a parse tree produced by CSharpPreprocessorParser#preprocessorConditional.
	VisitPreprocessorConditional(ctx *PreprocessorConditionalContext) interface{}

	// Visit a parse tree produced by CSharpPreprocessorParser#preprocessorLine.
	VisitPreprocessorLine(ctx *PreprocessorLineContext) interface{}

	// Visit a parse tree produced by CSharpPreprocessorParser#preprocessorDiagnostic.
	VisitPreprocessorDiagnostic(ctx *PreprocessorDiagnosticContext) interface{}

	// Visit a parse tree produced by CSharpPreprocessorParser#preprocessorRegion.
	VisitPreprocessorRegion(ctx *PreprocessorRegionContext) interface{}

	// Visit a parse tree produced by CSharpPreprocessorParser#preprocessorPragma.
	VisitPreprocessorPragma(ctx *PreprocessorPragmaContext) interface{}

	// Visit a parse tree produced by CSharpPreprocessorParser#preprocessorNullable.
	VisitPreprocessorNullable(ctx *PreprocessorNullableContext) interface{}

	// Visit a parse tree produced by CSharpPreprocessorParser#directive_new_line_or_sharp.
	VisitDirective_new_line_or_sharp(ctx *Directive_new_line_or_sharpContext) interface{}

	// Visit a parse tree produced by CSharpPreprocessorParser#preprocessor_expression.
	VisitPreprocessor_expression(ctx *Preprocessor_expressionContext) interface{}
}
