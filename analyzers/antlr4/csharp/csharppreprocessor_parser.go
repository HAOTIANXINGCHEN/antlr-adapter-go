// Code generated from CSharpPreprocessorParser.g4 by ANTLR 4.13.2. DO NOT EDIT.

package csharp // CSharpPreprocessorParser
import (
	"fmt"
	"strconv"
	"sync"

	"github.com/antlr4-go/antlr/v4"
)

// Suppress unused import errors
var _ = fmt.Printf
var _ = strconv.Itoa
var _ = sync.Once{}

type CSharpPreprocessorParser struct {
	CSharpPreprocessorParserBase
}

var CSharpPreprocessorParserParserStaticData struct {
	once                   sync.Once
	serializedATN          []int32
	LiteralNames           []string
	SymbolicNames          []string
	RuleNames              []string
	PredictionContextCache *antlr.PredictionContextCache
	atn                    *antlr.ATN
	decisionToDFA          []*antlr.DFA
}

func csharppreprocessorparserParserInit() {
	staticData := &CSharpPreprocessorParserParserStaticData
	staticData.LiteralNames = []string{
		"", "'\\u00EF\\u00BB\\u00BF'", "", "'/***/'", "", "", "", "", "'#'",
		"'abstract'", "'add'", "'alias'", "'__arglist'", "'as'", "'ascending'",
		"'async'", "'await'", "'base'", "'bool'", "'break'", "'by'", "'byte'",
		"'case'", "'catch'", "'char'", "'checked'", "'class'", "'const'", "'continue'",
		"'decimal'", "'default'", "'delegate'", "'descending'", "'do'", "'double'",
		"'dynamic'", "'else'", "'enum'", "'equals'", "'event'", "'explicit'",
		"'extern'", "'false'", "'finally'", "'fixed'", "'float'", "'for'", "'foreach'",
		"'from'", "'get'", "'goto'", "'group'", "'if'", "'implicit'", "'in'",
		"'int'", "'interface'", "'internal'", "'into'", "'is'", "'join'", "'let'",
		"'lock'", "'long'", "'nameof'", "'namespace'", "'new'", "'null'", "'object'",
		"'on'", "'operator'", "'orderby'", "'out'", "'override'", "'params'",
		"'partial'", "'private'", "'protected'", "'public'", "'readonly'", "'ref'",
		"'remove'", "'return'", "'sbyte'", "'sealed'", "'select'", "'set'",
		"'short'", "'sizeof'", "'stackalloc'", "'static'", "'string'", "'struct'",
		"'switch'", "'this'", "'throw'", "'true'", "'try'", "'typeof'", "'uint'",
		"'ulong'", "'unchecked'", "'unmanaged'", "'unsafe'", "'ushort'", "'using'",
		"'var'", "'virtual'", "'void'", "'volatile'", "'when'", "'where'", "'while'",
		"'yield'", "", "", "", "", "", "", "", "", "", "", "", "'{'", "'}'",
		"'['", "']'", "'('", "')'", "'.'", "','", "':'", "';'", "'+'", "'-'",
		"'*'", "'/'", "'%'", "'&'", "'|'", "'^'", "'!'", "'~'", "'='", "'<'",
		"'>'", "'?'", "'::'", "'??'", "'++'", "'--'", "'&&'", "'||'", "'->'",
		"'=='", "'!='", "'<='", "'>='", "'+='", "'-='", "'*='", "'/='", "'%='",
		"'&='", "'|='", "'^='", "'<<'", "'<<='", "'??='", "'..'", "'{{'", "",
		"", "", "", "", "", "", "", "", "", "'define'", "'undef'", "'elif'",
		"'endif'", "'line'", "", "", "", "", "", "", "'hidden'", "", "", "",
		"'}}'",
	}
	staticData.SymbolicNames = []string{
		"", "BYTE_ORDER_MARK", "SINGLE_LINE_DOC_COMMENT", "EMPTY_DELIMITED_DOC_COMMENT",
		"DELIMITED_DOC_COMMENT", "SINGLE_LINE_COMMENT", "DELIMITED_COMMENT",
		"WHITESPACES", "SHARP", "ABSTRACT", "ADD", "ALIAS", "ARGLIST", "AS",
		"ASCENDING", "ASYNC", "AWAIT", "BASE", "BOOL", "BREAK", "BY", "BYTE",
		"CASE", "CATCH", "CHAR", "CHECKED", "CLASS", "CONST", "CONTINUE", "DECIMAL",
		"DEFAULT", "DELEGATE", "DESCENDING", "DO", "DOUBLE", "DYNAMIC", "ELSE",
		"ENUM", "EQUALS", "EVENT", "EXPLICIT", "EXTERN", "FALSE", "FINALLY",
		"FIXED", "FLOAT", "FOR", "FOREACH", "FROM", "GET", "GOTO", "GROUP",
		"IF", "IMPLICIT", "IN", "INT", "INTERFACE", "INTERNAL", "INTO", "IS",
		"JOIN", "LET", "LOCK", "LONG", "NAMEOF", "NAMESPACE", "NEW", "NULL_",
		"OBJECT", "ON", "OPERATOR", "ORDERBY", "OUT", "OVERRIDE", "PARAMS",
		"PARTIAL", "PRIVATE", "PROTECTED", "PUBLIC", "READONLY", "REF", "REMOVE",
		"RETURN", "SBYTE", "SEALED", "SELECT", "SET", "SHORT", "SIZEOF", "STACKALLOC",
		"STATIC", "STRING", "STRUCT", "SWITCH", "THIS", "THROW", "TRUE", "TRY",
		"TYPEOF", "UINT", "ULONG", "UNCHECKED", "UNMANAGED", "UNSAFE", "USHORT",
		"USING", "VAR", "VIRTUAL", "VOID", "VOLATILE", "WHEN", "WHERE", "WHILE",
		"YIELD", "IDENTIFIER", "LITERAL_ACCESS", "INTEGER_LITERAL", "HEX_INTEGER_LITERAL",
		"BIN_INTEGER_LITERAL", "REAL_LITERAL", "CHARACTER_LITERAL", "REGULAR_STRING",
		"VERBATIUM_STRING", "INTERPOLATED_REGULAR_STRING_START", "INTERPOLATED_VERBATIUM_STRING_START",
		"OPEN_BRACE", "CLOSE_BRACE", "OPEN_BRACKET", "CLOSE_BRACKET", "OPEN_PARENS",
		"CLOSE_PARENS", "DOT", "COMMA", "COLON", "SEMICOLON", "PLUS", "MINUS",
		"STAR", "DIV", "PERCENT", "AMP", "BITWISE_OR", "CARET", "BANG", "TILDE",
		"ASSIGNMENT", "LT", "GT", "INTERR", "DOUBLE_COLON", "OP_COALESCING",
		"OP_INC", "OP_DEC", "OP_AND", "OP_OR", "OP_PTR", "OP_EQ", "OP_NE", "OP_LE",
		"OP_GE", "OP_ADD_ASSIGNMENT", "OP_SUB_ASSIGNMENT", "OP_MULT_ASSIGNMENT",
		"OP_DIV_ASSIGNMENT", "OP_MOD_ASSIGNMENT", "OP_AND_ASSIGNMENT", "OP_OR_ASSIGNMENT",
		"OP_XOR_ASSIGNMENT", "OP_LEFT_SHIFT", "OP_LEFT_SHIFT_ASSIGNMENT", "OP_COALESCING_ASSIGNMENT",
		"OP_RANGE", "DOUBLE_CURLY_INSIDE", "OPEN_BRACE_INSIDE", "REGULAR_CHAR_INSIDE",
		"VERBATIUM_DOUBLE_QUOTE_INSIDE", "DOUBLE_QUOTE_INSIDE", "REGULAR_STRING_INSIDE",
		"VERBATIUM_INSIDE_STRING", "CLOSE_BRACE_INSIDE", "FORMAT_STRING", "DIRECTIVE_WHITESPACES",
		"DIGITS", "DEFINE", "UNDEF", "ELIF", "ENDIF", "LINE", "ERROR", "WARNING",
		"REGION", "ENDREGION", "PRAGMA", "NULLABLE", "DIRECTIVE_HIDDEN", "CONDITIONAL_SYMBOL",
		"DIRECTIVE_NEW_LINE", "TEXT", "DOUBLE_CURLY_CLOSE_INSIDE",
	}
	staticData.RuleNames = []string{
		"preprocessor_directive", "directive_new_line_or_sharp", "preprocessor_expression",
	}
	staticData.PredictionContextCache = antlr.NewPredictionContextCache()
	staticData.serializedATN = []int32{
		4, 1, 198, 128, 2, 0, 7, 0, 2, 1, 7, 1, 2, 2, 7, 2, 1, 0, 1, 0, 1, 0, 1,
		0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1,
		0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1,
		0, 1, 0, 1, 0, 1, 0, 3, 0, 38, 8, 0, 1, 0, 1, 0, 3, 0, 42, 8, 0, 1, 0,
		1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0,
		1, 0, 1, 0, 3, 0, 59, 8, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 3, 0, 66, 8,
		0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1,
		0, 1, 0, 3, 0, 81, 8, 0, 1, 1, 1, 1, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2,
		1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 3, 2, 101,
		8, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2,
		1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 5, 2, 123, 8, 2,
		10, 2, 12, 2, 126, 9, 2, 1, 2, 0, 1, 4, 3, 0, 2, 4, 0, 1, 1, 1, 196, 196,
		149, 0, 80, 1, 0, 0, 0, 2, 82, 1, 0, 0, 0, 4, 100, 1, 0, 0, 0, 6, 7, 5,
		183, 0, 0, 7, 8, 5, 195, 0, 0, 8, 9, 3, 2, 1, 0, 9, 10, 6, 0, -1, 0, 10,
		81, 1, 0, 0, 0, 11, 12, 5, 184, 0, 0, 12, 13, 5, 195, 0, 0, 13, 14, 3,
		2, 1, 0, 14, 15, 6, 0, -1, 0, 15, 81, 1, 0, 0, 0, 16, 17, 5, 52, 0, 0,
		17, 18, 3, 4, 2, 0, 18, 19, 3, 2, 1, 0, 19, 20, 6, 0, -1, 0, 20, 81, 1,
		0, 0, 0, 21, 22, 5, 185, 0, 0, 22, 23, 3, 4, 2, 0, 23, 24, 3, 2, 1, 0,
		24, 25, 6, 0, -1, 0, 25, 81, 1, 0, 0, 0, 26, 27, 5, 36, 0, 0, 27, 28, 3,
		2, 1, 0, 28, 29, 6, 0, -1, 0, 29, 81, 1, 0, 0, 0, 30, 31, 5, 186, 0, 0,
		31, 32, 3, 2, 1, 0, 32, 33, 6, 0, -1, 0, 33, 81, 1, 0, 0, 0, 34, 41, 5,
		187, 0, 0, 35, 37, 5, 182, 0, 0, 36, 38, 5, 91, 0, 0, 37, 36, 1, 0, 0,
		0, 37, 38, 1, 0, 0, 0, 38, 42, 1, 0, 0, 0, 39, 42, 5, 30, 0, 0, 40, 42,
		5, 194, 0, 0, 41, 35, 1, 0, 0, 0, 41, 39, 1, 0, 0, 0, 41, 40, 1, 0, 0,
		0, 42, 43, 1, 0, 0, 0, 43, 44, 3, 2, 1, 0, 44, 45, 6, 0, -1, 0, 45, 81,
		1, 0, 0, 0, 46, 47, 5, 188, 0, 0, 47, 48, 5, 197, 0, 0, 48, 49, 3, 2, 1,
		0, 49, 50, 6, 0, -1, 0, 50, 81, 1, 0, 0, 0, 51, 52, 5, 189, 0, 0, 52, 53,
		5, 197, 0, 0, 53, 54, 3, 2, 1, 0, 54, 55, 6, 0, -1, 0, 55, 81, 1, 0, 0,
		0, 56, 58, 5, 190, 0, 0, 57, 59, 5, 197, 0, 0, 58, 57, 1, 0, 0, 0, 58,
		59, 1, 0, 0, 0, 59, 60, 1, 0, 0, 0, 60, 61, 3, 2, 1, 0, 61, 62, 6, 0, -1,
		0, 62, 81, 1, 0, 0, 0, 63, 65, 5, 191, 0, 0, 64, 66, 5, 197, 0, 0, 65,
		64, 1, 0, 0, 0, 65, 66, 1, 0, 0, 0, 66, 67, 1, 0, 0, 0, 67, 68, 3, 2, 1,
		0, 68, 69, 6, 0, -1, 0, 69, 81, 1, 0, 0, 0, 70, 71, 5, 192, 0, 0, 71, 72,
		5, 197, 0, 0, 72, 73, 3, 2, 1, 0, 73, 74, 6, 0, -1, 0, 74, 81, 1, 0, 0,
		0, 75, 76, 5, 193, 0, 0, 76, 77, 5, 197, 0, 0, 77, 78, 3, 2, 1, 0, 78,
		79, 6, 0, -1, 0, 79, 81, 1, 0, 0, 0, 80, 6, 1, 0, 0, 0, 80, 11, 1, 0, 0,
		0, 80, 16, 1, 0, 0, 0, 80, 21, 1, 0, 0, 0, 80, 26, 1, 0, 0, 0, 80, 30,
		1, 0, 0, 0, 80, 34, 1, 0, 0, 0, 80, 46, 1, 0, 0, 0, 80, 51, 1, 0, 0, 0,
		80, 56, 1, 0, 0, 0, 80, 63, 1, 0, 0, 0, 80, 70, 1, 0, 0, 0, 80, 75, 1,
		0, 0, 0, 81, 1, 1, 0, 0, 0, 82, 83, 7, 0, 0, 0, 83, 3, 1, 0, 0, 0, 84,
		85, 6, 2, -1, 0, 85, 86, 5, 96, 0, 0, 86, 101, 6, 2, -1, 0, 87, 88, 5,
		42, 0, 0, 88, 101, 6, 2, -1, 0, 89, 90, 5, 195, 0, 0, 90, 101, 6, 2, -1,
		0, 91, 92, 5, 129, 0, 0, 92, 93, 3, 4, 2, 0, 93, 94, 5, 130, 0, 0, 94,
		95, 6, 2, -1, 0, 95, 101, 1, 0, 0, 0, 96, 97, 5, 143, 0, 0, 97, 98, 3,
		4, 2, 5, 98, 99, 6, 2, -1, 0, 99, 101, 1, 0, 0, 0, 100, 84, 1, 0, 0, 0,
		100, 87, 1, 0, 0, 0, 100, 89, 1, 0, 0, 0, 100, 91, 1, 0, 0, 0, 100, 96,
		1, 0, 0, 0, 101, 124, 1, 0, 0, 0, 102, 103, 10, 4, 0, 0, 103, 104, 5, 156,
		0, 0, 104, 105, 3, 4, 2, 5, 105, 106, 6, 2, -1, 0, 106, 123, 1, 0, 0, 0,
		107, 108, 10, 3, 0, 0, 108, 109, 5, 157, 0, 0, 109, 110, 3, 4, 2, 4, 110,
		111, 6, 2, -1, 0, 111, 123, 1, 0, 0, 0, 112, 113, 10, 2, 0, 0, 113, 114,
		5, 153, 0, 0, 114, 115, 3, 4, 2, 3, 115, 116, 6, 2, -1, 0, 116, 123, 1,
		0, 0, 0, 117, 118, 10, 1, 0, 0, 118, 119, 5, 154, 0, 0, 119, 120, 3, 4,
		2, 2, 120, 121, 6, 2, -1, 0, 121, 123, 1, 0, 0, 0, 122, 102, 1, 0, 0, 0,
		122, 107, 1, 0, 0, 0, 122, 112, 1, 0, 0, 0, 122, 117, 1, 0, 0, 0, 123,
		126, 1, 0, 0, 0, 124, 122, 1, 0, 0, 0, 124, 125, 1, 0, 0, 0, 125, 5, 1,
		0, 0, 0, 126, 124, 1, 0, 0, 0, 8, 37, 41, 58, 65, 80, 100, 122, 124,
	}
	deserializer := antlr.NewATNDeserializer(nil)
	staticData.atn = deserializer.Deserialize(staticData.serializedATN)
	atn := staticData.atn
	staticData.decisionToDFA = make([]*antlr.DFA, len(atn.DecisionToState))
	decisionToDFA := staticData.decisionToDFA
	for index, state := range atn.DecisionToState {
		decisionToDFA[index] = antlr.NewDFA(state, index)
	}
}

// CSharpPreprocessorParserInit initializes any static state used to implement CSharpPreprocessorParser. By default the
// static state used to implement the parser is lazily initialized during the first call to
// NewCSharpPreprocessorParser(). You can call this function if you wish to initialize the static state ahead
// of time.
func CSharpPreprocessorParserInit() {
	staticData := &CSharpPreprocessorParserParserStaticData
	staticData.once.Do(csharppreprocessorparserParserInit)
}

// NewCSharpPreprocessorParser produces a new parser instance for the optional input antlr.TokenStream.
func NewCSharpPreprocessorParser(input antlr.TokenStream) *CSharpPreprocessorParser {
	CSharpPreprocessorParserInit()
	this := new(CSharpPreprocessorParser)
	this.BaseParser = antlr.NewBaseParser(input)
	staticData := &CSharpPreprocessorParserParserStaticData
	this.Interpreter = antlr.NewParserATNSimulator(this, staticData.atn, staticData.decisionToDFA, staticData.PredictionContextCache)
	this.RuleNames = staticData.RuleNames
	this.LiteralNames = staticData.LiteralNames
	this.SymbolicNames = staticData.SymbolicNames
	this.GrammarFileName = "CSharpPreprocessorParser.g4"

	return this
}

// CSharpPreprocessorParser tokens.
const (
	CSharpPreprocessorParserEOF                                 = antlr.TokenEOF
	CSharpPreprocessorParserBYTE_ORDER_MARK                     = 1
	CSharpPreprocessorParserSINGLE_LINE_DOC_COMMENT             = 2
	CSharpPreprocessorParserEMPTY_DELIMITED_DOC_COMMENT         = 3
	CSharpPreprocessorParserDELIMITED_DOC_COMMENT               = 4
	CSharpPreprocessorParserSINGLE_LINE_COMMENT                 = 5
	CSharpPreprocessorParserDELIMITED_COMMENT                   = 6
	CSharpPreprocessorParserWHITESPACES                         = 7
	CSharpPreprocessorParserSHARP                               = 8
	CSharpPreprocessorParserABSTRACT                            = 9
	CSharpPreprocessorParserADD                                 = 10
	CSharpPreprocessorParserALIAS                               = 11
	CSharpPreprocessorParserARGLIST                             = 12
	CSharpPreprocessorParserAS                                  = 13
	CSharpPreprocessorParserASCENDING                           = 14
	CSharpPreprocessorParserASYNC                               = 15
	CSharpPreprocessorParserAWAIT                               = 16
	CSharpPreprocessorParserBASE                                = 17
	CSharpPreprocessorParserBOOL                                = 18
	CSharpPreprocessorParserBREAK                               = 19
	CSharpPreprocessorParserBY                                  = 20
	CSharpPreprocessorParserBYTE                                = 21
	CSharpPreprocessorParserCASE                                = 22
	CSharpPreprocessorParserCATCH                               = 23
	CSharpPreprocessorParserCHAR                                = 24
	CSharpPreprocessorParserCHECKED                             = 25
	CSharpPreprocessorParserCLASS                               = 26
	CSharpPreprocessorParserCONST                               = 27
	CSharpPreprocessorParserCONTINUE                            = 28
	CSharpPreprocessorParserDECIMAL                             = 29
	CSharpPreprocessorParserDEFAULT                             = 30
	CSharpPreprocessorParserDELEGATE                            = 31
	CSharpPreprocessorParserDESCENDING                          = 32
	CSharpPreprocessorParserDO                                  = 33
	CSharpPreprocessorParserDOUBLE                              = 34
	CSharpPreprocessorParserDYNAMIC                             = 35
	CSharpPreprocessorParserELSE                                = 36
	CSharpPreprocessorParserENUM                                = 37
	CSharpPreprocessorParserEQUALS                              = 38
	CSharpPreprocessorParserEVENT                               = 39
	CSharpPreprocessorParserEXPLICIT                            = 40
	CSharpPreprocessorParserEXTERN                              = 41
	CSharpPreprocessorParserFALSE                               = 42
	CSharpPreprocessorParserFINALLY                             = 43
	CSharpPreprocessorParserFIXED                               = 44
	CSharpPreprocessorParserFLOAT                               = 45
	CSharpPreprocessorParserFOR                                 = 46
	CSharpPreprocessorParserFOREACH                             = 47
	CSharpPreprocessorParserFROM                                = 48
	CSharpPreprocessorParserGET                                 = 49
	CSharpPreprocessorParserGOTO                                = 50
	CSharpPreprocessorParserGROUP                               = 51
	CSharpPreprocessorParserIF                                  = 52
	CSharpPreprocessorParserIMPLICIT                            = 53
	CSharpPreprocessorParserIN                                  = 54
	CSharpPreprocessorParserINT                                 = 55
	CSharpPreprocessorParserINTERFACE                           = 56
	CSharpPreprocessorParserINTERNAL                            = 57
	CSharpPreprocessorParserINTO                                = 58
	CSharpPreprocessorParserIS                                  = 59
	CSharpPreprocessorParserJOIN                                = 60
	CSharpPreprocessorParserLET                                 = 61
	CSharpPreprocessorParserLOCK                                = 62
	CSharpPreprocessorParserLONG                                = 63
	CSharpPreprocessorParserNAMEOF                              = 64
	CSharpPreprocessorParserNAMESPACE                           = 65
	CSharpPreprocessorParserNEW                                 = 66
	CSharpPreprocessorParserNULL_                               = 67
	CSharpPreprocessorParserOBJECT                              = 68
	CSharpPreprocessorParserON                                  = 69
	CSharpPreprocessorParserOPERATOR                            = 70
	CSharpPreprocessorParserORDERBY                             = 71
	CSharpPreprocessorParserOUT                                 = 72
	CSharpPreprocessorParserOVERRIDE                            = 73
	CSharpPreprocessorParserPARAMS                              = 74
	CSharpPreprocessorParserPARTIAL                             = 75
	CSharpPreprocessorParserPRIVATE                             = 76
	CSharpPreprocessorParserPROTECTED                           = 77
	CSharpPreprocessorParserPUBLIC                              = 78
	CSharpPreprocessorParserREADONLY                            = 79
	CSharpPreprocessorParserREF                                 = 80
	CSharpPreprocessorParserREMOVE                              = 81
	CSharpPreprocessorParserRETURN                              = 82
	CSharpPreprocessorParserSBYTE                               = 83
	CSharpPreprocessorParserSEALED                              = 84
	CSharpPreprocessorParserSELECT                              = 85
	CSharpPreprocessorParserSET                                 = 86
	CSharpPreprocessorParserSHORT                               = 87
	CSharpPreprocessorParserSIZEOF                              = 88
	CSharpPreprocessorParserSTACKALLOC                          = 89
	CSharpPreprocessorParserSTATIC                              = 90
	CSharpPreprocessorParserSTRING                              = 91
	CSharpPreprocessorParserSTRUCT                              = 92
	CSharpPreprocessorParserSWITCH                              = 93
	CSharpPreprocessorParserTHIS                                = 94
	CSharpPreprocessorParserTHROW                               = 95
	CSharpPreprocessorParserTRUE                                = 96
	CSharpPreprocessorParserTRY                                 = 97
	CSharpPreprocessorParserTYPEOF                              = 98
	CSharpPreprocessorParserUINT                                = 99
	CSharpPreprocessorParserULONG                               = 100
	CSharpPreprocessorParserUNCHECKED                           = 101
	CSharpPreprocessorParserUNMANAGED                           = 102
	CSharpPreprocessorParserUNSAFE                              = 103
	CSharpPreprocessorParserUSHORT                              = 104
	CSharpPreprocessorParserUSING                               = 105
	CSharpPreprocessorParserVAR                                 = 106
	CSharpPreprocessorParserVIRTUAL                             = 107
	CSharpPreprocessorParserVOID                                = 108
	CSharpPreprocessorParserVOLATILE                            = 109
	CSharpPreprocessorParserWHEN                                = 110
	CSharpPreprocessorParserWHERE                               = 111
	CSharpPreprocessorParserWHILE                               = 112
	CSharpPreprocessorParserYIELD                               = 113
	CSharpPreprocessorParserIDENTIFIER                          = 114
	CSharpPreprocessorParserLITERAL_ACCESS                      = 115
	CSharpPreprocessorParserINTEGER_LITERAL                     = 116
	CSharpPreprocessorParserHEX_INTEGER_LITERAL                 = 117
	CSharpPreprocessorParserBIN_INTEGER_LITERAL                 = 118
	CSharpPreprocessorParserREAL_LITERAL                        = 119
	CSharpPreprocessorParserCHARACTER_LITERAL                   = 120
	CSharpPreprocessorParserREGULAR_STRING                      = 121
	CSharpPreprocessorParserVERBATIUM_STRING                    = 122
	CSharpPreprocessorParserINTERPOLATED_REGULAR_STRING_START   = 123
	CSharpPreprocessorParserINTERPOLATED_VERBATIUM_STRING_START = 124
	CSharpPreprocessorParserOPEN_BRACE                          = 125
	CSharpPreprocessorParserCLOSE_BRACE                         = 126
	CSharpPreprocessorParserOPEN_BRACKET                        = 127
	CSharpPreprocessorParserCLOSE_BRACKET                       = 128
	CSharpPreprocessorParserOPEN_PARENS                         = 129
	CSharpPreprocessorParserCLOSE_PARENS                        = 130
	CSharpPreprocessorParserDOT                                 = 131
	CSharpPreprocessorParserCOMMA                               = 132
	CSharpPreprocessorParserCOLON                               = 133
	CSharpPreprocessorParserSEMICOLON                           = 134
	CSharpPreprocessorParserPLUS                                = 135
	CSharpPreprocessorParserMINUS                               = 136
	CSharpPreprocessorParserSTAR                                = 137
	CSharpPreprocessorParserDIV                                 = 138
	CSharpPreprocessorParserPERCENT                             = 139
	CSharpPreprocessorParserAMP                                 = 140
	CSharpPreprocessorParserBITWISE_OR                          = 141
	CSharpPreprocessorParserCARET                               = 142
	CSharpPreprocessorParserBANG                                = 143
	CSharpPreprocessorParserTILDE                               = 144
	CSharpPreprocessorParserASSIGNMENT                          = 145
	CSharpPreprocessorParserLT                                  = 146
	CSharpPreprocessorParserGT                                  = 147
	CSharpPreprocessorParserINTERR                              = 148
	CSharpPreprocessorParserDOUBLE_COLON                        = 149
	CSharpPreprocessorParserOP_COALESCING                       = 150
	CSharpPreprocessorParserOP_INC                              = 151
	CSharpPreprocessorParserOP_DEC                              = 152
	CSharpPreprocessorParserOP_AND                              = 153
	CSharpPreprocessorParserOP_OR                               = 154
	CSharpPreprocessorParserOP_PTR                              = 155
	CSharpPreprocessorParserOP_EQ                               = 156
	CSharpPreprocessorParserOP_NE                               = 157
	CSharpPreprocessorParserOP_LE                               = 158
	CSharpPreprocessorParserOP_GE                               = 159
	CSharpPreprocessorParserOP_ADD_ASSIGNMENT                   = 160
	CSharpPreprocessorParserOP_SUB_ASSIGNMENT                   = 161
	CSharpPreprocessorParserOP_MULT_ASSIGNMENT                  = 162
	CSharpPreprocessorParserOP_DIV_ASSIGNMENT                   = 163
	CSharpPreprocessorParserOP_MOD_ASSIGNMENT                   = 164
	CSharpPreprocessorParserOP_AND_ASSIGNMENT                   = 165
	CSharpPreprocessorParserOP_OR_ASSIGNMENT                    = 166
	CSharpPreprocessorParserOP_XOR_ASSIGNMENT                   = 167
	CSharpPreprocessorParserOP_LEFT_SHIFT                       = 168
	CSharpPreprocessorParserOP_LEFT_SHIFT_ASSIGNMENT            = 169
	CSharpPreprocessorParserOP_COALESCING_ASSIGNMENT            = 170
	CSharpPreprocessorParserOP_RANGE                            = 171
	CSharpPreprocessorParserDOUBLE_CURLY_INSIDE                 = 172
	CSharpPreprocessorParserOPEN_BRACE_INSIDE                   = 173
	CSharpPreprocessorParserREGULAR_CHAR_INSIDE                 = 174
	CSharpPreprocessorParserVERBATIUM_DOUBLE_QUOTE_INSIDE       = 175
	CSharpPreprocessorParserDOUBLE_QUOTE_INSIDE                 = 176
	CSharpPreprocessorParserREGULAR_STRING_INSIDE               = 177
	CSharpPreprocessorParserVERBATIUM_INSIDE_STRING             = 178
	CSharpPreprocessorParserCLOSE_BRACE_INSIDE                  = 179
	CSharpPreprocessorParserFORMAT_STRING                       = 180
	CSharpPreprocessorParserDIRECTIVE_WHITESPACES               = 181
	CSharpPreprocessorParserDIGITS                              = 182
	CSharpPreprocessorParserDEFINE                              = 183
	CSharpPreprocessorParserUNDEF                               = 184
	CSharpPreprocessorParserELIF                                = 185
	CSharpPreprocessorParserENDIF                               = 186
	CSharpPreprocessorParserLINE                                = 187
	CSharpPreprocessorParserERROR                               = 188
	CSharpPreprocessorParserWARNING                             = 189
	CSharpPreprocessorParserREGION                              = 190
	CSharpPreprocessorParserENDREGION                           = 191
	CSharpPreprocessorParserPRAGMA                              = 192
	CSharpPreprocessorParserNULLABLE                            = 193
	CSharpPreprocessorParserDIRECTIVE_HIDDEN                    = 194
	CSharpPreprocessorParserCONDITIONAL_SYMBOL                  = 195
	CSharpPreprocessorParserDIRECTIVE_NEW_LINE                  = 196
	CSharpPreprocessorParserTEXT                                = 197
	CSharpPreprocessorParserDOUBLE_CURLY_CLOSE_INSIDE           = 198
)

// CSharpPreprocessorParser rules.
const (
	CSharpPreprocessorParserRULE_preprocessor_directive      = 0
	CSharpPreprocessorParserRULE_directive_new_line_or_sharp = 1
	CSharpPreprocessorParserRULE_preprocessor_expression     = 2
)

// IPreprocessor_directiveContext is an interface to support dynamic dispatch.
type IPreprocessor_directiveContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// GetValue returns the value attribute.
	GetValue() Boolean

	// SetValue sets the value attribute.
	SetValue(Boolean)

	// IsPreprocessor_directiveContext differentiates from other interfaces.
	IsPreprocessor_directiveContext()
}

type Preprocessor_directiveContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
	value  Boolean
}

func NewEmptyPreprocessor_directiveContext() *Preprocessor_directiveContext {
	var p = new(Preprocessor_directiveContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = CSharpPreprocessorParserRULE_preprocessor_directive
	return p
}

func InitEmptyPreprocessor_directiveContext(p *Preprocessor_directiveContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = CSharpPreprocessorParserRULE_preprocessor_directive
}

func (*Preprocessor_directiveContext) IsPreprocessor_directiveContext() {}

func NewPreprocessor_directiveContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *Preprocessor_directiveContext {
	var p = new(Preprocessor_directiveContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = CSharpPreprocessorParserRULE_preprocessor_directive

	return p
}

func (s *Preprocessor_directiveContext) GetParser() antlr.Parser { return s.parser }

func (s *Preprocessor_directiveContext) GetValue() Boolean { return s.value }

func (s *Preprocessor_directiveContext) SetValue(v Boolean) { s.value = v }

func (s *Preprocessor_directiveContext) CopyAll(ctx *Preprocessor_directiveContext) {
	s.CopyFrom(&ctx.BaseParserRuleContext)
	s.value = ctx.value
}

func (s *Preprocessor_directiveContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *Preprocessor_directiveContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

type PreprocessorDiagnosticContext struct {
	Preprocessor_directiveContext
}

func NewPreprocessorDiagnosticContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *PreprocessorDiagnosticContext {
	var p = new(PreprocessorDiagnosticContext)

	InitEmptyPreprocessor_directiveContext(&p.Preprocessor_directiveContext)
	p.parser = parser
	p.CopyAll(ctx.(*Preprocessor_directiveContext))

	return p
}

func (s *PreprocessorDiagnosticContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *PreprocessorDiagnosticContext) ERROR() antlr.TerminalNode {
	return s.GetToken(CSharpPreprocessorParserERROR, 0)
}

func (s *PreprocessorDiagnosticContext) TEXT() antlr.TerminalNode {
	return s.GetToken(CSharpPreprocessorParserTEXT, 0)
}

func (s *PreprocessorDiagnosticContext) Directive_new_line_or_sharp() IDirective_new_line_or_sharpContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IDirective_new_line_or_sharpContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IDirective_new_line_or_sharpContext)
}

func (s *PreprocessorDiagnosticContext) WARNING() antlr.TerminalNode {
	return s.GetToken(CSharpPreprocessorParserWARNING, 0)
}

func (s *PreprocessorDiagnosticContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(CSharpPreprocessorParserListener); ok {
		listenerT.EnterPreprocessorDiagnostic(s)
	}
}

func (s *PreprocessorDiagnosticContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(CSharpPreprocessorParserListener); ok {
		listenerT.ExitPreprocessorDiagnostic(s)
	}
}

func (s *PreprocessorDiagnosticContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case CSharpPreprocessorParserVisitor:
		return t.VisitPreprocessorDiagnostic(s)

	default:
		return t.VisitChildren(s)
	}
}

type PreprocessorNullableContext struct {
	Preprocessor_directiveContext
}

func NewPreprocessorNullableContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *PreprocessorNullableContext {
	var p = new(PreprocessorNullableContext)

	InitEmptyPreprocessor_directiveContext(&p.Preprocessor_directiveContext)
	p.parser = parser
	p.CopyAll(ctx.(*Preprocessor_directiveContext))

	return p
}

func (s *PreprocessorNullableContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *PreprocessorNullableContext) NULLABLE() antlr.TerminalNode {
	return s.GetToken(CSharpPreprocessorParserNULLABLE, 0)
}

func (s *PreprocessorNullableContext) TEXT() antlr.TerminalNode {
	return s.GetToken(CSharpPreprocessorParserTEXT, 0)
}

func (s *PreprocessorNullableContext) Directive_new_line_or_sharp() IDirective_new_line_or_sharpContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IDirective_new_line_or_sharpContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IDirective_new_line_or_sharpContext)
}

func (s *PreprocessorNullableContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(CSharpPreprocessorParserListener); ok {
		listenerT.EnterPreprocessorNullable(s)
	}
}

func (s *PreprocessorNullableContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(CSharpPreprocessorParserListener); ok {
		listenerT.ExitPreprocessorNullable(s)
	}
}

func (s *PreprocessorNullableContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case CSharpPreprocessorParserVisitor:
		return t.VisitPreprocessorNullable(s)

	default:
		return t.VisitChildren(s)
	}
}

type PreprocessorRegionContext struct {
	Preprocessor_directiveContext
}

func NewPreprocessorRegionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *PreprocessorRegionContext {
	var p = new(PreprocessorRegionContext)

	InitEmptyPreprocessor_directiveContext(&p.Preprocessor_directiveContext)
	p.parser = parser
	p.CopyAll(ctx.(*Preprocessor_directiveContext))

	return p
}

func (s *PreprocessorRegionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *PreprocessorRegionContext) REGION() antlr.TerminalNode {
	return s.GetToken(CSharpPreprocessorParserREGION, 0)
}

func (s *PreprocessorRegionContext) Directive_new_line_or_sharp() IDirective_new_line_or_sharpContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IDirective_new_line_or_sharpContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IDirective_new_line_or_sharpContext)
}

func (s *PreprocessorRegionContext) TEXT() antlr.TerminalNode {
	return s.GetToken(CSharpPreprocessorParserTEXT, 0)
}

func (s *PreprocessorRegionContext) ENDREGION() antlr.TerminalNode {
	return s.GetToken(CSharpPreprocessorParserENDREGION, 0)
}

func (s *PreprocessorRegionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(CSharpPreprocessorParserListener); ok {
		listenerT.EnterPreprocessorRegion(s)
	}
}

func (s *PreprocessorRegionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(CSharpPreprocessorParserListener); ok {
		listenerT.ExitPreprocessorRegion(s)
	}
}

func (s *PreprocessorRegionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case CSharpPreprocessorParserVisitor:
		return t.VisitPreprocessorRegion(s)

	default:
		return t.VisitChildren(s)
	}
}

type PreprocessorDeclarationContext struct {
	Preprocessor_directiveContext
}

func NewPreprocessorDeclarationContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *PreprocessorDeclarationContext {
	var p = new(PreprocessorDeclarationContext)

	InitEmptyPreprocessor_directiveContext(&p.Preprocessor_directiveContext)
	p.parser = parser
	p.CopyAll(ctx.(*Preprocessor_directiveContext))

	return p
}

func (s *PreprocessorDeclarationContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *PreprocessorDeclarationContext) DEFINE() antlr.TerminalNode {
	return s.GetToken(CSharpPreprocessorParserDEFINE, 0)
}

func (s *PreprocessorDeclarationContext) CONDITIONAL_SYMBOL() antlr.TerminalNode {
	return s.GetToken(CSharpPreprocessorParserCONDITIONAL_SYMBOL, 0)
}

func (s *PreprocessorDeclarationContext) Directive_new_line_or_sharp() IDirective_new_line_or_sharpContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IDirective_new_line_or_sharpContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IDirective_new_line_or_sharpContext)
}

func (s *PreprocessorDeclarationContext) UNDEF() antlr.TerminalNode {
	return s.GetToken(CSharpPreprocessorParserUNDEF, 0)
}

func (s *PreprocessorDeclarationContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(CSharpPreprocessorParserListener); ok {
		listenerT.EnterPreprocessorDeclaration(s)
	}
}

func (s *PreprocessorDeclarationContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(CSharpPreprocessorParserListener); ok {
		listenerT.ExitPreprocessorDeclaration(s)
	}
}

func (s *PreprocessorDeclarationContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case CSharpPreprocessorParserVisitor:
		return t.VisitPreprocessorDeclaration(s)

	default:
		return t.VisitChildren(s)
	}
}

type PreprocessorConditionalContext struct {
	Preprocessor_directiveContext
	expr IPreprocessor_expressionContext
}

func NewPreprocessorConditionalContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *PreprocessorConditionalContext {
	var p = new(PreprocessorConditionalContext)

	InitEmptyPreprocessor_directiveContext(&p.Preprocessor_directiveContext)
	p.parser = parser
	p.CopyAll(ctx.(*Preprocessor_directiveContext))

	return p
}

func (s *PreprocessorConditionalContext) GetExpr() IPreprocessor_expressionContext { return s.expr }

func (s *PreprocessorConditionalContext) SetExpr(v IPreprocessor_expressionContext) { s.expr = v }

func (s *PreprocessorConditionalContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *PreprocessorConditionalContext) IF() antlr.TerminalNode {
	return s.GetToken(CSharpPreprocessorParserIF, 0)
}

func (s *PreprocessorConditionalContext) Directive_new_line_or_sharp() IDirective_new_line_or_sharpContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IDirective_new_line_or_sharpContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IDirective_new_line_or_sharpContext)
}

func (s *PreprocessorConditionalContext) Preprocessor_expression() IPreprocessor_expressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IPreprocessor_expressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IPreprocessor_expressionContext)
}

func (s *PreprocessorConditionalContext) ELIF() antlr.TerminalNode {
	return s.GetToken(CSharpPreprocessorParserELIF, 0)
}

func (s *PreprocessorConditionalContext) ELSE() antlr.TerminalNode {
	return s.GetToken(CSharpPreprocessorParserELSE, 0)
}

func (s *PreprocessorConditionalContext) ENDIF() antlr.TerminalNode {
	return s.GetToken(CSharpPreprocessorParserENDIF, 0)
}

func (s *PreprocessorConditionalContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(CSharpPreprocessorParserListener); ok {
		listenerT.EnterPreprocessorConditional(s)
	}
}

func (s *PreprocessorConditionalContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(CSharpPreprocessorParserListener); ok {
		listenerT.ExitPreprocessorConditional(s)
	}
}

func (s *PreprocessorConditionalContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case CSharpPreprocessorParserVisitor:
		return t.VisitPreprocessorConditional(s)

	default:
		return t.VisitChildren(s)
	}
}

type PreprocessorPragmaContext struct {
	Preprocessor_directiveContext
}

func NewPreprocessorPragmaContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *PreprocessorPragmaContext {
	var p = new(PreprocessorPragmaContext)

	InitEmptyPreprocessor_directiveContext(&p.Preprocessor_directiveContext)
	p.parser = parser
	p.CopyAll(ctx.(*Preprocessor_directiveContext))

	return p
}

func (s *PreprocessorPragmaContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *PreprocessorPragmaContext) PRAGMA() antlr.TerminalNode {
	return s.GetToken(CSharpPreprocessorParserPRAGMA, 0)
}

func (s *PreprocessorPragmaContext) TEXT() antlr.TerminalNode {
	return s.GetToken(CSharpPreprocessorParserTEXT, 0)
}

func (s *PreprocessorPragmaContext) Directive_new_line_or_sharp() IDirective_new_line_or_sharpContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IDirective_new_line_or_sharpContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IDirective_new_line_or_sharpContext)
}

func (s *PreprocessorPragmaContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(CSharpPreprocessorParserListener); ok {
		listenerT.EnterPreprocessorPragma(s)
	}
}

func (s *PreprocessorPragmaContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(CSharpPreprocessorParserListener); ok {
		listenerT.ExitPreprocessorPragma(s)
	}
}

func (s *PreprocessorPragmaContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case CSharpPreprocessorParserVisitor:
		return t.VisitPreprocessorPragma(s)

	default:
		return t.VisitChildren(s)
	}
}

type PreprocessorLineContext struct {
	Preprocessor_directiveContext
}

func NewPreprocessorLineContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *PreprocessorLineContext {
	var p = new(PreprocessorLineContext)

	InitEmptyPreprocessor_directiveContext(&p.Preprocessor_directiveContext)
	p.parser = parser
	p.CopyAll(ctx.(*Preprocessor_directiveContext))

	return p
}

func (s *PreprocessorLineContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *PreprocessorLineContext) LINE() antlr.TerminalNode {
	return s.GetToken(CSharpPreprocessorParserLINE, 0)
}

func (s *PreprocessorLineContext) Directive_new_line_or_sharp() IDirective_new_line_or_sharpContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IDirective_new_line_or_sharpContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IDirective_new_line_or_sharpContext)
}

func (s *PreprocessorLineContext) DIGITS() antlr.TerminalNode {
	return s.GetToken(CSharpPreprocessorParserDIGITS, 0)
}

func (s *PreprocessorLineContext) DEFAULT() antlr.TerminalNode {
	return s.GetToken(CSharpPreprocessorParserDEFAULT, 0)
}

func (s *PreprocessorLineContext) DIRECTIVE_HIDDEN() antlr.TerminalNode {
	return s.GetToken(CSharpPreprocessorParserDIRECTIVE_HIDDEN, 0)
}

func (s *PreprocessorLineContext) STRING() antlr.TerminalNode {
	return s.GetToken(CSharpPreprocessorParserSTRING, 0)
}

func (s *PreprocessorLineContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(CSharpPreprocessorParserListener); ok {
		listenerT.EnterPreprocessorLine(s)
	}
}

func (s *PreprocessorLineContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(CSharpPreprocessorParserListener); ok {
		listenerT.ExitPreprocessorLine(s)
	}
}

func (s *PreprocessorLineContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case CSharpPreprocessorParserVisitor:
		return t.VisitPreprocessorLine(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *CSharpPreprocessorParser) Preprocessor_directive() (localctx IPreprocessor_directiveContext) {
	localctx = NewPreprocessor_directiveContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 0, CSharpPreprocessorParserRULE_preprocessor_directive)
	var _la int

	p.SetState(80)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetTokenStream().LA(1) {
	case CSharpPreprocessorParserDEFINE:
		localctx = NewPreprocessorDeclarationContext(p, localctx)
		p.EnterOuterAlt(localctx, 1)
		{
			p.SetState(6)
			p.Match(CSharpPreprocessorParserDEFINE)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(7)
			p.Match(CSharpPreprocessorParserCONDITIONAL_SYMBOL)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(8)
			p.Directive_new_line_or_sharp()
		}
		this.OnPreprocessorDirectiveDefine()

	case CSharpPreprocessorParserUNDEF:
		localctx = NewPreprocessorDeclarationContext(p, localctx)
		p.EnterOuterAlt(localctx, 2)
		{
			p.SetState(11)
			p.Match(CSharpPreprocessorParserUNDEF)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(12)
			p.Match(CSharpPreprocessorParserCONDITIONAL_SYMBOL)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(13)
			p.Directive_new_line_or_sharp()
		}
		this.OnPreprocessorDirectiveUndef()

	case CSharpPreprocessorParserIF:
		localctx = NewPreprocessorConditionalContext(p, localctx)
		p.EnterOuterAlt(localctx, 3)
		{
			p.SetState(16)
			p.Match(CSharpPreprocessorParserIF)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(17)

			var _x = p.preprocessor_expression(0)

			localctx.(*PreprocessorConditionalContext).expr = _x
		}
		{
			p.SetState(18)
			p.Directive_new_line_or_sharp()
		}
		this.OnPreprocessorDirectiveIf()

	case CSharpPreprocessorParserELIF:
		localctx = NewPreprocessorConditionalContext(p, localctx)
		p.EnterOuterAlt(localctx, 4)
		{
			p.SetState(21)
			p.Match(CSharpPreprocessorParserELIF)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(22)

			var _x = p.preprocessor_expression(0)

			localctx.(*PreprocessorConditionalContext).expr = _x
		}
		{
			p.SetState(23)
			p.Directive_new_line_or_sharp()
		}
		this.OnPreprocessorDirectiveElif()

	case CSharpPreprocessorParserELSE:
		localctx = NewPreprocessorConditionalContext(p, localctx)
		p.EnterOuterAlt(localctx, 5)
		{
			p.SetState(26)
			p.Match(CSharpPreprocessorParserELSE)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(27)
			p.Directive_new_line_or_sharp()
		}
		this.OnPreprocessorDirectiveElse()

	case CSharpPreprocessorParserENDIF:
		localctx = NewPreprocessorConditionalContext(p, localctx)
		p.EnterOuterAlt(localctx, 6)
		{
			p.SetState(30)
			p.Match(CSharpPreprocessorParserENDIF)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(31)
			p.Directive_new_line_or_sharp()
		}
		this.OnPreprocessorDirectiveEndif()

	case CSharpPreprocessorParserLINE:
		localctx = NewPreprocessorLineContext(p, localctx)
		p.EnterOuterAlt(localctx, 7)
		{
			p.SetState(34)
			p.Match(CSharpPreprocessorParserLINE)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		p.SetState(41)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}

		switch p.GetTokenStream().LA(1) {
		case CSharpPreprocessorParserDIGITS:
			{
				p.SetState(35)
				p.Match(CSharpPreprocessorParserDIGITS)
				if p.HasError() {
					// Recognition error - abort rule
					goto errorExit
				}
			}
			p.SetState(37)
			p.GetErrorHandler().Sync(p)
			if p.HasError() {
				goto errorExit
			}
			_la = p.GetTokenStream().LA(1)

			if _la == CSharpPreprocessorParserSTRING {
				{
					p.SetState(36)
					p.Match(CSharpPreprocessorParserSTRING)
					if p.HasError() {
						// Recognition error - abort rule
						goto errorExit
					}
				}

			}

		case CSharpPreprocessorParserDEFAULT:
			{
				p.SetState(39)
				p.Match(CSharpPreprocessorParserDEFAULT)
				if p.HasError() {
					// Recognition error - abort rule
					goto errorExit
				}
			}

		case CSharpPreprocessorParserDIRECTIVE_HIDDEN:
			{
				p.SetState(40)
				p.Match(CSharpPreprocessorParserDIRECTIVE_HIDDEN)
				if p.HasError() {
					// Recognition error - abort rule
					goto errorExit
				}
			}

		default:
			p.SetError(antlr.NewNoViableAltException(p, nil, nil, nil, nil, nil))
			goto errorExit
		}
		{
			p.SetState(43)
			p.Directive_new_line_or_sharp()
		}
		this.OnPreprocessorDirectiveLine()

	case CSharpPreprocessorParserERROR:
		localctx = NewPreprocessorDiagnosticContext(p, localctx)
		p.EnterOuterAlt(localctx, 8)
		{
			p.SetState(46)
			p.Match(CSharpPreprocessorParserERROR)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(47)
			p.Match(CSharpPreprocessorParserTEXT)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(48)
			p.Directive_new_line_or_sharp()
		}
		this.OnPreprocessorDirectiveError()

	case CSharpPreprocessorParserWARNING:
		localctx = NewPreprocessorDiagnosticContext(p, localctx)
		p.EnterOuterAlt(localctx, 9)
		{
			p.SetState(51)
			p.Match(CSharpPreprocessorParserWARNING)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(52)
			p.Match(CSharpPreprocessorParserTEXT)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(53)
			p.Directive_new_line_or_sharp()
		}
		this.OnPreprocessorDirectiveWarning()

	case CSharpPreprocessorParserREGION:
		localctx = NewPreprocessorRegionContext(p, localctx)
		p.EnterOuterAlt(localctx, 10)
		{
			p.SetState(56)
			p.Match(CSharpPreprocessorParserREGION)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		p.SetState(58)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)

		if _la == CSharpPreprocessorParserTEXT {
			{
				p.SetState(57)
				p.Match(CSharpPreprocessorParserTEXT)
				if p.HasError() {
					// Recognition error - abort rule
					goto errorExit
				}
			}

		}
		{
			p.SetState(60)
			p.Directive_new_line_or_sharp()
		}
		this.OnPreprocessorDirectiveRegion()

	case CSharpPreprocessorParserENDREGION:
		localctx = NewPreprocessorRegionContext(p, localctx)
		p.EnterOuterAlt(localctx, 11)
		{
			p.SetState(63)
			p.Match(CSharpPreprocessorParserENDREGION)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		p.SetState(65)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)

		if _la == CSharpPreprocessorParserTEXT {
			{
				p.SetState(64)
				p.Match(CSharpPreprocessorParserTEXT)
				if p.HasError() {
					// Recognition error - abort rule
					goto errorExit
				}
			}

		}
		{
			p.SetState(67)
			p.Directive_new_line_or_sharp()
		}
		this.OnPreprocessorDirectiveEndregion()

	case CSharpPreprocessorParserPRAGMA:
		localctx = NewPreprocessorPragmaContext(p, localctx)
		p.EnterOuterAlt(localctx, 12)
		{
			p.SetState(70)
			p.Match(CSharpPreprocessorParserPRAGMA)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(71)
			p.Match(CSharpPreprocessorParserTEXT)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(72)
			p.Directive_new_line_or_sharp()
		}
		this.OnPreprocessorDirectivePragma()

	case CSharpPreprocessorParserNULLABLE:
		localctx = NewPreprocessorNullableContext(p, localctx)
		p.EnterOuterAlt(localctx, 13)
		{
			p.SetState(75)
			p.Match(CSharpPreprocessorParserNULLABLE)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(76)
			p.Match(CSharpPreprocessorParserTEXT)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(77)
			p.Directive_new_line_or_sharp()
		}
		this.OnPreprocessorDirectiveNullable()

	default:
		p.SetError(antlr.NewNoViableAltException(p, nil, nil, nil, nil, nil))
		goto errorExit
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IDirective_new_line_or_sharpContext is an interface to support dynamic dispatch.
type IDirective_new_line_or_sharpContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	DIRECTIVE_NEW_LINE() antlr.TerminalNode
	EOF() antlr.TerminalNode

	// IsDirective_new_line_or_sharpContext differentiates from other interfaces.
	IsDirective_new_line_or_sharpContext()
}

type Directive_new_line_or_sharpContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyDirective_new_line_or_sharpContext() *Directive_new_line_or_sharpContext {
	var p = new(Directive_new_line_or_sharpContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = CSharpPreprocessorParserRULE_directive_new_line_or_sharp
	return p
}

func InitEmptyDirective_new_line_or_sharpContext(p *Directive_new_line_or_sharpContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = CSharpPreprocessorParserRULE_directive_new_line_or_sharp
}

func (*Directive_new_line_or_sharpContext) IsDirective_new_line_or_sharpContext() {}

func NewDirective_new_line_or_sharpContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *Directive_new_line_or_sharpContext {
	var p = new(Directive_new_line_or_sharpContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = CSharpPreprocessorParserRULE_directive_new_line_or_sharp

	return p
}

func (s *Directive_new_line_or_sharpContext) GetParser() antlr.Parser { return s.parser }

func (s *Directive_new_line_or_sharpContext) DIRECTIVE_NEW_LINE() antlr.TerminalNode {
	return s.GetToken(CSharpPreprocessorParserDIRECTIVE_NEW_LINE, 0)
}

func (s *Directive_new_line_or_sharpContext) EOF() antlr.TerminalNode {
	return s.GetToken(CSharpPreprocessorParserEOF, 0)
}

func (s *Directive_new_line_or_sharpContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *Directive_new_line_or_sharpContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *Directive_new_line_or_sharpContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(CSharpPreprocessorParserListener); ok {
		listenerT.EnterDirective_new_line_or_sharp(s)
	}
}

func (s *Directive_new_line_or_sharpContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(CSharpPreprocessorParserListener); ok {
		listenerT.ExitDirective_new_line_or_sharp(s)
	}
}

func (s *Directive_new_line_or_sharpContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case CSharpPreprocessorParserVisitor:
		return t.VisitDirective_new_line_or_sharp(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *CSharpPreprocessorParser) Directive_new_line_or_sharp() (localctx IDirective_new_line_or_sharpContext) {
	localctx = NewDirective_new_line_or_sharpContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 2, CSharpPreprocessorParserRULE_directive_new_line_or_sharp)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(82)
		_la = p.GetTokenStream().LA(1)

		if !(_la == CSharpPreprocessorParserEOF || _la == CSharpPreprocessorParserDIRECTIVE_NEW_LINE) {
			p.GetErrorHandler().RecoverInline(p)
		} else {
			p.GetErrorHandler().ReportMatch(p)
			p.Consume()
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IPreprocessor_expressionContext is an interface to support dynamic dispatch.
type IPreprocessor_expressionContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// GetExpr1 returns the expr1 rule contexts.
	GetExpr1() IPreprocessor_expressionContext

	// GetExpr returns the expr rule contexts.
	GetExpr() IPreprocessor_expressionContext

	// GetExpr2 returns the expr2 rule contexts.
	GetExpr2() IPreprocessor_expressionContext

	// SetExpr1 sets the expr1 rule contexts.
	SetExpr1(IPreprocessor_expressionContext)

	// SetExpr sets the expr rule contexts.
	SetExpr(IPreprocessor_expressionContext)

	// SetExpr2 sets the expr2 rule contexts.
	SetExpr2(IPreprocessor_expressionContext)

	// GetValue returns the value attribute.
	GetValue() String

	// SetValue sets the value attribute.
	SetValue(String)

	// Getter signatures
	TRUE() antlr.TerminalNode
	FALSE() antlr.TerminalNode
	CONDITIONAL_SYMBOL() antlr.TerminalNode
	OPEN_PARENS() antlr.TerminalNode
	CLOSE_PARENS() antlr.TerminalNode
	AllPreprocessor_expression() []IPreprocessor_expressionContext
	Preprocessor_expression(i int) IPreprocessor_expressionContext
	BANG() antlr.TerminalNode
	OP_EQ() antlr.TerminalNode
	OP_NE() antlr.TerminalNode
	OP_AND() antlr.TerminalNode
	OP_OR() antlr.TerminalNode

	// IsPreprocessor_expressionContext differentiates from other interfaces.
	IsPreprocessor_expressionContext()
}

type Preprocessor_expressionContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
	value  String
	expr1  IPreprocessor_expressionContext
	expr   IPreprocessor_expressionContext
	expr2  IPreprocessor_expressionContext
}

func NewEmptyPreprocessor_expressionContext() *Preprocessor_expressionContext {
	var p = new(Preprocessor_expressionContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = CSharpPreprocessorParserRULE_preprocessor_expression
	return p
}

func InitEmptyPreprocessor_expressionContext(p *Preprocessor_expressionContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = CSharpPreprocessorParserRULE_preprocessor_expression
}

func (*Preprocessor_expressionContext) IsPreprocessor_expressionContext() {}

func NewPreprocessor_expressionContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *Preprocessor_expressionContext {
	var p = new(Preprocessor_expressionContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = CSharpPreprocessorParserRULE_preprocessor_expression

	return p
}

func (s *Preprocessor_expressionContext) GetParser() antlr.Parser { return s.parser }

func (s *Preprocessor_expressionContext) GetExpr1() IPreprocessor_expressionContext { return s.expr1 }

func (s *Preprocessor_expressionContext) GetExpr() IPreprocessor_expressionContext { return s.expr }

func (s *Preprocessor_expressionContext) GetExpr2() IPreprocessor_expressionContext { return s.expr2 }

func (s *Preprocessor_expressionContext) SetExpr1(v IPreprocessor_expressionContext) { s.expr1 = v }

func (s *Preprocessor_expressionContext) SetExpr(v IPreprocessor_expressionContext) { s.expr = v }

func (s *Preprocessor_expressionContext) SetExpr2(v IPreprocessor_expressionContext) { s.expr2 = v }

func (s *Preprocessor_expressionContext) GetValue() String { return s.value }

func (s *Preprocessor_expressionContext) SetValue(v String) { s.value = v }

func (s *Preprocessor_expressionContext) TRUE() antlr.TerminalNode {
	return s.GetToken(CSharpPreprocessorParserTRUE, 0)
}

func (s *Preprocessor_expressionContext) FALSE() antlr.TerminalNode {
	return s.GetToken(CSharpPreprocessorParserFALSE, 0)
}

func (s *Preprocessor_expressionContext) CONDITIONAL_SYMBOL() antlr.TerminalNode {
	return s.GetToken(CSharpPreprocessorParserCONDITIONAL_SYMBOL, 0)
}

func (s *Preprocessor_expressionContext) OPEN_PARENS() antlr.TerminalNode {
	return s.GetToken(CSharpPreprocessorParserOPEN_PARENS, 0)
}

func (s *Preprocessor_expressionContext) CLOSE_PARENS() antlr.TerminalNode {
	return s.GetToken(CSharpPreprocessorParserCLOSE_PARENS, 0)
}

func (s *Preprocessor_expressionContext) AllPreprocessor_expression() []IPreprocessor_expressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IPreprocessor_expressionContext); ok {
			len++
		}
	}

	tst := make([]IPreprocessor_expressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IPreprocessor_expressionContext); ok {
			tst[i] = t.(IPreprocessor_expressionContext)
			i++
		}
	}

	return tst
}

func (s *Preprocessor_expressionContext) Preprocessor_expression(i int) IPreprocessor_expressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IPreprocessor_expressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IPreprocessor_expressionContext)
}

func (s *Preprocessor_expressionContext) BANG() antlr.TerminalNode {
	return s.GetToken(CSharpPreprocessorParserBANG, 0)
}

func (s *Preprocessor_expressionContext) OP_EQ() antlr.TerminalNode {
	return s.GetToken(CSharpPreprocessorParserOP_EQ, 0)
}

func (s *Preprocessor_expressionContext) OP_NE() antlr.TerminalNode {
	return s.GetToken(CSharpPreprocessorParserOP_NE, 0)
}

func (s *Preprocessor_expressionContext) OP_AND() antlr.TerminalNode {
	return s.GetToken(CSharpPreprocessorParserOP_AND, 0)
}

func (s *Preprocessor_expressionContext) OP_OR() antlr.TerminalNode {
	return s.GetToken(CSharpPreprocessorParserOP_OR, 0)
}

func (s *Preprocessor_expressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *Preprocessor_expressionContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *Preprocessor_expressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(CSharpPreprocessorParserListener); ok {
		listenerT.EnterPreprocessor_expression(s)
	}
}

func (s *Preprocessor_expressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(CSharpPreprocessorParserListener); ok {
		listenerT.ExitPreprocessor_expression(s)
	}
}

func (s *Preprocessor_expressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case CSharpPreprocessorParserVisitor:
		return t.VisitPreprocessor_expression(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *CSharpPreprocessorParser) Preprocessor_expression() (localctx IPreprocessor_expressionContext) {
	return p.preprocessor_expression(0)
}

func (p *CSharpPreprocessorParser) preprocessor_expression(_p int) (localctx IPreprocessor_expressionContext) {
	var _parentctx antlr.ParserRuleContext = p.GetParserRuleContext()

	_parentState := p.GetState()
	localctx = NewPreprocessor_expressionContext(p, p.GetParserRuleContext(), _parentState)
	var _prevctx IPreprocessor_expressionContext = localctx
	var _ antlr.ParserRuleContext = _prevctx // TODO: To prevent unused variable warning.
	_startState := 4
	p.EnterRecursionRule(localctx, 4, CSharpPreprocessorParserRULE_preprocessor_expression, _p)
	var _alt int

	p.EnterOuterAlt(localctx, 1)
	p.SetState(100)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetTokenStream().LA(1) {
	case CSharpPreprocessorParserTRUE:
		{
			p.SetState(85)
			p.Match(CSharpPreprocessorParserTRUE)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		this.OnPreprocessorExpressionTrue()

	case CSharpPreprocessorParserFALSE:
		{
			p.SetState(87)
			p.Match(CSharpPreprocessorParserFALSE)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		this.OnPreprocessorExpressionFalse()

	case CSharpPreprocessorParserCONDITIONAL_SYMBOL:
		{
			p.SetState(89)
			p.Match(CSharpPreprocessorParserCONDITIONAL_SYMBOL)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		this.OnPreprocessorExpressionConditionalSymbol()

	case CSharpPreprocessorParserOPEN_PARENS:
		{
			p.SetState(91)
			p.Match(CSharpPreprocessorParserOPEN_PARENS)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(92)

			var _x = p.preprocessor_expression(0)

			localctx.(*Preprocessor_expressionContext).expr = _x
		}
		{
			p.SetState(93)
			p.Match(CSharpPreprocessorParserCLOSE_PARENS)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		this.OnPreprocessorExpressionConditionalOpenParens()

	case CSharpPreprocessorParserBANG:
		{
			p.SetState(96)
			p.Match(CSharpPreprocessorParserBANG)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(97)

			var _x = p.preprocessor_expression(5)

			localctx.(*Preprocessor_expressionContext).expr = _x
		}
		this.OnPreprocessorExpressionConditionalBang()

	default:
		p.SetError(antlr.NewNoViableAltException(p, nil, nil, nil, nil, nil))
		goto errorExit
	}
	p.GetParserRuleContext().SetStop(p.GetTokenStream().LT(-1))
	p.SetState(124)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_alt = p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 7, p.GetParserRuleContext())
	if p.HasError() {
		goto errorExit
	}
	for _alt != 2 && _alt != antlr.ATNInvalidAltNumber {
		if _alt == 1 {
			if p.GetParseListeners() != nil {
				p.TriggerExitRuleEvent()
			}
			_prevctx = localctx
			p.SetState(122)
			p.GetErrorHandler().Sync(p)
			if p.HasError() {
				goto errorExit
			}

			switch p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 6, p.GetParserRuleContext()) {
			case 1:
				localctx = NewPreprocessor_expressionContext(p, _parentctx, _parentState)
				localctx.(*Preprocessor_expressionContext).expr1 = _prevctx
				p.PushNewRecursionContext(localctx, _startState, CSharpPreprocessorParserRULE_preprocessor_expression)
				p.SetState(102)

				if !(p.Precpred(p.GetParserRuleContext(), 4)) {
					p.SetError(antlr.NewFailedPredicateException(p, "p.Precpred(p.GetParserRuleContext(), 4)", ""))
					goto errorExit
				}
				{
					p.SetState(103)
					p.Match(CSharpPreprocessorParserOP_EQ)
					if p.HasError() {
						// Recognition error - abort rule
						goto errorExit
					}
				}
				{
					p.SetState(104)

					var _x = p.preprocessor_expression(5)

					localctx.(*Preprocessor_expressionContext).expr2 = _x
				}
				this.OnPreprocessorExpressionConditionalEq()

			case 2:
				localctx = NewPreprocessor_expressionContext(p, _parentctx, _parentState)
				localctx.(*Preprocessor_expressionContext).expr1 = _prevctx
				p.PushNewRecursionContext(localctx, _startState, CSharpPreprocessorParserRULE_preprocessor_expression)
				p.SetState(107)

				if !(p.Precpred(p.GetParserRuleContext(), 3)) {
					p.SetError(antlr.NewFailedPredicateException(p, "p.Precpred(p.GetParserRuleContext(), 3)", ""))
					goto errorExit
				}
				{
					p.SetState(108)
					p.Match(CSharpPreprocessorParserOP_NE)
					if p.HasError() {
						// Recognition error - abort rule
						goto errorExit
					}
				}
				{
					p.SetState(109)

					var _x = p.preprocessor_expression(4)

					localctx.(*Preprocessor_expressionContext).expr2 = _x
				}
				this.OnPreprocessorExpressionConditionalNe()

			case 3:
				localctx = NewPreprocessor_expressionContext(p, _parentctx, _parentState)
				localctx.(*Preprocessor_expressionContext).expr1 = _prevctx
				p.PushNewRecursionContext(localctx, _startState, CSharpPreprocessorParserRULE_preprocessor_expression)
				p.SetState(112)

				if !(p.Precpred(p.GetParserRuleContext(), 2)) {
					p.SetError(antlr.NewFailedPredicateException(p, "p.Precpred(p.GetParserRuleContext(), 2)", ""))
					goto errorExit
				}
				{
					p.SetState(113)
					p.Match(CSharpPreprocessorParserOP_AND)
					if p.HasError() {
						// Recognition error - abort rule
						goto errorExit
					}
				}
				{
					p.SetState(114)

					var _x = p.preprocessor_expression(3)

					localctx.(*Preprocessor_expressionContext).expr2 = _x
				}
				this.OnPreprocessorExpressionConditionalAnd()

			case 4:
				localctx = NewPreprocessor_expressionContext(p, _parentctx, _parentState)
				localctx.(*Preprocessor_expressionContext).expr1 = _prevctx
				p.PushNewRecursionContext(localctx, _startState, CSharpPreprocessorParserRULE_preprocessor_expression)
				p.SetState(117)

				if !(p.Precpred(p.GetParserRuleContext(), 1)) {
					p.SetError(antlr.NewFailedPredicateException(p, "p.Precpred(p.GetParserRuleContext(), 1)", ""))
					goto errorExit
				}
				{
					p.SetState(118)
					p.Match(CSharpPreprocessorParserOP_OR)
					if p.HasError() {
						// Recognition error - abort rule
						goto errorExit
					}
				}
				{
					p.SetState(119)

					var _x = p.preprocessor_expression(2)

					localctx.(*Preprocessor_expressionContext).expr2 = _x
				}
				this.OnPreprocessorExpressionConditionalOr()

			case antlr.ATNInvalidAltNumber:
				goto errorExit
			}

		}
		p.SetState(126)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_alt = p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 7, p.GetParserRuleContext())
		if p.HasError() {
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.UnrollRecursionContexts(_parentctx)
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

func (p *CSharpPreprocessorParser) Sempred(localctx antlr.RuleContext, ruleIndex, predIndex int) bool {
	switch ruleIndex {
	case 2:
		var t *Preprocessor_expressionContext = nil
		if localctx != nil {
			t = localctx.(*Preprocessor_expressionContext)
		}
		return p.Preprocessor_expression_Sempred(t, predIndex)

	default:
		panic("No predicate with index: " + fmt.Sprint(ruleIndex))
	}
}

func (p *CSharpPreprocessorParser) Preprocessor_expression_Sempred(localctx antlr.RuleContext, predIndex int) bool {
	switch predIndex {
	case 0:
		return p.Precpred(p.GetParserRuleContext(), 4)

	case 1:
		return p.Precpred(p.GetParserRuleContext(), 3)

	case 2:
		return p.Precpred(p.GetParserRuleContext(), 2)

	case 3:
		return p.Precpred(p.GetParserRuleContext(), 1)

	default:
		panic("No predicate with index: " + fmt.Sprint(predIndex))
	}
}
