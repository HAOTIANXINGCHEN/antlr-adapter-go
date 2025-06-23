// Code generated from CSharpPreprocessorParser.g4 by ANTLR 4.13.2. DO NOT EDIT.

package csharp // CSharpPreprocessorParser
import "github.com/antlr4-go/antlr/v4"

// CSharpPreprocessorParserListener is a complete listener for a parse tree produced by CSharpPreprocessorParser.
type CSharpPreprocessorParserListener interface {
	antlr.ParseTreeListener

	// EnterPreprocessorDeclaration is called when entering the preprocessorDeclaration production.
	EnterPreprocessorDeclaration(c *PreprocessorDeclarationContext)

	// EnterPreprocessorConditional is called when entering the preprocessorConditional production.
	EnterPreprocessorConditional(c *PreprocessorConditionalContext)

	// EnterPreprocessorLine is called when entering the preprocessorLine production.
	EnterPreprocessorLine(c *PreprocessorLineContext)

	// EnterPreprocessorDiagnostic is called when entering the preprocessorDiagnostic production.
	EnterPreprocessorDiagnostic(c *PreprocessorDiagnosticContext)

	// EnterPreprocessorRegion is called when entering the preprocessorRegion production.
	EnterPreprocessorRegion(c *PreprocessorRegionContext)

	// EnterPreprocessorPragma is called when entering the preprocessorPragma production.
	EnterPreprocessorPragma(c *PreprocessorPragmaContext)

	// EnterPreprocessorNullable is called when entering the preprocessorNullable production.
	EnterPreprocessorNullable(c *PreprocessorNullableContext)

	// EnterDirective_new_line_or_sharp is called when entering the directive_new_line_or_sharp production.
	EnterDirective_new_line_or_sharp(c *Directive_new_line_or_sharpContext)

	// EnterPreprocessor_expression is called when entering the preprocessor_expression production.
	EnterPreprocessor_expression(c *Preprocessor_expressionContext)

	// ExitPreprocessorDeclaration is called when exiting the preprocessorDeclaration production.
	ExitPreprocessorDeclaration(c *PreprocessorDeclarationContext)

	// ExitPreprocessorConditional is called when exiting the preprocessorConditional production.
	ExitPreprocessorConditional(c *PreprocessorConditionalContext)

	// ExitPreprocessorLine is called when exiting the preprocessorLine production.
	ExitPreprocessorLine(c *PreprocessorLineContext)

	// ExitPreprocessorDiagnostic is called when exiting the preprocessorDiagnostic production.
	ExitPreprocessorDiagnostic(c *PreprocessorDiagnosticContext)

	// ExitPreprocessorRegion is called when exiting the preprocessorRegion production.
	ExitPreprocessorRegion(c *PreprocessorRegionContext)

	// ExitPreprocessorPragma is called when exiting the preprocessorPragma production.
	ExitPreprocessorPragma(c *PreprocessorPragmaContext)

	// ExitPreprocessorNullable is called when exiting the preprocessorNullable production.
	ExitPreprocessorNullable(c *PreprocessorNullableContext)

	// ExitDirective_new_line_or_sharp is called when exiting the directive_new_line_or_sharp production.
	ExitDirective_new_line_or_sharp(c *Directive_new_line_or_sharpContext)

	// ExitPreprocessor_expression is called when exiting the preprocessor_expression production.
	ExitPreprocessor_expression(c *Preprocessor_expressionContext)
}
