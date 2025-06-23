// Code generated from CSharpParser.g4 by ANTLR 4.13.2. DO NOT EDIT.

package csharp // CSharpParser
import "github.com/antlr4-go/antlr/v4"

// CSharpParserListener is a complete listener for a parse tree produced by CSharpParser.
type CSharpParserListener interface {
	antlr.ParseTreeListener

	// EnterCompilation_unit is called when entering the compilation_unit production.
	EnterCompilation_unit(c *Compilation_unitContext)

	// EnterNamespace_or_type_name is called when entering the namespace_or_type_name production.
	EnterNamespace_or_type_name(c *Namespace_or_type_nameContext)

	// EnterType_ is called when entering the type_ production.
	EnterType_(c *Type_Context)

	// EnterBase_type is called when entering the base_type production.
	EnterBase_type(c *Base_typeContext)

	// EnterTuple_type is called when entering the tuple_type production.
	EnterTuple_type(c *Tuple_typeContext)

	// EnterTuple_element is called when entering the tuple_element production.
	EnterTuple_element(c *Tuple_elementContext)

	// EnterSimple_type is called when entering the simple_type production.
	EnterSimple_type(c *Simple_typeContext)

	// EnterNumeric_type is called when entering the numeric_type production.
	EnterNumeric_type(c *Numeric_typeContext)

	// EnterIntegral_type is called when entering the integral_type production.
	EnterIntegral_type(c *Integral_typeContext)

	// EnterFloating_point_type is called when entering the floating_point_type production.
	EnterFloating_point_type(c *Floating_point_typeContext)

	// EnterClass_type is called when entering the class_type production.
	EnterClass_type(c *Class_typeContext)

	// EnterType_argument_list is called when entering the type_argument_list production.
	EnterType_argument_list(c *Type_argument_listContext)

	// EnterArgument_list is called when entering the argument_list production.
	EnterArgument_list(c *Argument_listContext)

	// EnterArgument is called when entering the argument production.
	EnterArgument(c *ArgumentContext)

	// EnterExpression is called when entering the expression production.
	EnterExpression(c *ExpressionContext)

	// EnterNon_assignment_expression is called when entering the non_assignment_expression production.
	EnterNon_assignment_expression(c *Non_assignment_expressionContext)

	// EnterAssignment is called when entering the assignment production.
	EnterAssignment(c *AssignmentContext)

	// EnterAssignment_operator is called when entering the assignment_operator production.
	EnterAssignment_operator(c *Assignment_operatorContext)

	// EnterConditional_expression is called when entering the conditional_expression production.
	EnterConditional_expression(c *Conditional_expressionContext)

	// EnterNull_coalescing_expression is called when entering the null_coalescing_expression production.
	EnterNull_coalescing_expression(c *Null_coalescing_expressionContext)

	// EnterConditional_or_expression is called when entering the conditional_or_expression production.
	EnterConditional_or_expression(c *Conditional_or_expressionContext)

	// EnterConditional_and_expression is called when entering the conditional_and_expression production.
	EnterConditional_and_expression(c *Conditional_and_expressionContext)

	// EnterInclusive_or_expression is called when entering the inclusive_or_expression production.
	EnterInclusive_or_expression(c *Inclusive_or_expressionContext)

	// EnterExclusive_or_expression is called when entering the exclusive_or_expression production.
	EnterExclusive_or_expression(c *Exclusive_or_expressionContext)

	// EnterAnd_expression is called when entering the and_expression production.
	EnterAnd_expression(c *And_expressionContext)

	// EnterEquality_expression is called when entering the equality_expression production.
	EnterEquality_expression(c *Equality_expressionContext)

	// EnterRelational_expression is called when entering the relational_expression production.
	EnterRelational_expression(c *Relational_expressionContext)

	// EnterShift_expression is called when entering the shift_expression production.
	EnterShift_expression(c *Shift_expressionContext)

	// EnterAdditive_expression is called when entering the additive_expression production.
	EnterAdditive_expression(c *Additive_expressionContext)

	// EnterMultiplicative_expression is called when entering the multiplicative_expression production.
	EnterMultiplicative_expression(c *Multiplicative_expressionContext)

	// EnterSwitch_expression is called when entering the switch_expression production.
	EnterSwitch_expression(c *Switch_expressionContext)

	// EnterSwitch_expression_arms is called when entering the switch_expression_arms production.
	EnterSwitch_expression_arms(c *Switch_expression_armsContext)

	// EnterSwitch_expression_arm is called when entering the switch_expression_arm production.
	EnterSwitch_expression_arm(c *Switch_expression_armContext)

	// EnterRange_expression is called when entering the range_expression production.
	EnterRange_expression(c *Range_expressionContext)

	// EnterUnary_expression is called when entering the unary_expression production.
	EnterUnary_expression(c *Unary_expressionContext)

	// EnterCast_expression is called when entering the cast_expression production.
	EnterCast_expression(c *Cast_expressionContext)

	// EnterPrimary_expression is called when entering the primary_expression production.
	EnterPrimary_expression(c *Primary_expressionContext)

	// EnterLiteralExpression is called when entering the literalExpression production.
	EnterLiteralExpression(c *LiteralExpressionContext)

	// EnterSimpleNameExpression is called when entering the simpleNameExpression production.
	EnterSimpleNameExpression(c *SimpleNameExpressionContext)

	// EnterParenthesisExpressions is called when entering the parenthesisExpressions production.
	EnterParenthesisExpressions(c *ParenthesisExpressionsContext)

	// EnterMemberAccessExpression is called when entering the memberAccessExpression production.
	EnterMemberAccessExpression(c *MemberAccessExpressionContext)

	// EnterLiteralAccessExpression is called when entering the literalAccessExpression production.
	EnterLiteralAccessExpression(c *LiteralAccessExpressionContext)

	// EnterThisReferenceExpression is called when entering the thisReferenceExpression production.
	EnterThisReferenceExpression(c *ThisReferenceExpressionContext)

	// EnterBaseAccessExpression is called when entering the baseAccessExpression production.
	EnterBaseAccessExpression(c *BaseAccessExpressionContext)

	// EnterObjectCreationExpression is called when entering the objectCreationExpression production.
	EnterObjectCreationExpression(c *ObjectCreationExpressionContext)

	// EnterTupleExpression is called when entering the tupleExpression production.
	EnterTupleExpression(c *TupleExpressionContext)

	// EnterTypeofExpression is called when entering the typeofExpression production.
	EnterTypeofExpression(c *TypeofExpressionContext)

	// EnterCheckedExpression is called when entering the checkedExpression production.
	EnterCheckedExpression(c *CheckedExpressionContext)

	// EnterUncheckedExpression is called when entering the uncheckedExpression production.
	EnterUncheckedExpression(c *UncheckedExpressionContext)

	// EnterDefaultValueExpression is called when entering the defaultValueExpression production.
	EnterDefaultValueExpression(c *DefaultValueExpressionContext)

	// EnterAnonymousMethodExpression is called when entering the anonymousMethodExpression production.
	EnterAnonymousMethodExpression(c *AnonymousMethodExpressionContext)

	// EnterSizeofExpression is called when entering the sizeofExpression production.
	EnterSizeofExpression(c *SizeofExpressionContext)

	// EnterNameofExpression is called when entering the nameofExpression production.
	EnterNameofExpression(c *NameofExpressionContext)

	// EnterThrowable_expression is called when entering the throwable_expression production.
	EnterThrowable_expression(c *Throwable_expressionContext)

	// EnterThrow_expression is called when entering the throw_expression production.
	EnterThrow_expression(c *Throw_expressionContext)

	// EnterMember_access is called when entering the member_access production.
	EnterMember_access(c *Member_accessContext)

	// EnterBracket_expression is called when entering the bracket_expression production.
	EnterBracket_expression(c *Bracket_expressionContext)

	// EnterIndexer_argument is called when entering the indexer_argument production.
	EnterIndexer_argument(c *Indexer_argumentContext)

	// EnterPredefined_type is called when entering the predefined_type production.
	EnterPredefined_type(c *Predefined_typeContext)

	// EnterExpression_list is called when entering the expression_list production.
	EnterExpression_list(c *Expression_listContext)

	// EnterObject_or_collection_initializer is called when entering the object_or_collection_initializer production.
	EnterObject_or_collection_initializer(c *Object_or_collection_initializerContext)

	// EnterObject_initializer is called when entering the object_initializer production.
	EnterObject_initializer(c *Object_initializerContext)

	// EnterMember_initializer_list is called when entering the member_initializer_list production.
	EnterMember_initializer_list(c *Member_initializer_listContext)

	// EnterMember_initializer is called when entering the member_initializer production.
	EnterMember_initializer(c *Member_initializerContext)

	// EnterInitializer_value is called when entering the initializer_value production.
	EnterInitializer_value(c *Initializer_valueContext)

	// EnterCollection_initializer is called when entering the collection_initializer production.
	EnterCollection_initializer(c *Collection_initializerContext)

	// EnterElement_initializer is called when entering the element_initializer production.
	EnterElement_initializer(c *Element_initializerContext)

	// EnterAnonymous_object_initializer is called when entering the anonymous_object_initializer production.
	EnterAnonymous_object_initializer(c *Anonymous_object_initializerContext)

	// EnterMember_declarator_list is called when entering the member_declarator_list production.
	EnterMember_declarator_list(c *Member_declarator_listContext)

	// EnterMember_declarator is called when entering the member_declarator production.
	EnterMember_declarator(c *Member_declaratorContext)

	// EnterUnbound_type_name is called when entering the unbound_type_name production.
	EnterUnbound_type_name(c *Unbound_type_nameContext)

	// EnterGeneric_dimension_specifier is called when entering the generic_dimension_specifier production.
	EnterGeneric_dimension_specifier(c *Generic_dimension_specifierContext)

	// EnterIsType is called when entering the isType production.
	EnterIsType(c *IsTypeContext)

	// EnterIsTypePatternArms is called when entering the isTypePatternArms production.
	EnterIsTypePatternArms(c *IsTypePatternArmsContext)

	// EnterIsTypePatternArm is called when entering the isTypePatternArm production.
	EnterIsTypePatternArm(c *IsTypePatternArmContext)

	// EnterLambda_expression is called when entering the lambda_expression production.
	EnterLambda_expression(c *Lambda_expressionContext)

	// EnterAnonymous_function_signature is called when entering the anonymous_function_signature production.
	EnterAnonymous_function_signature(c *Anonymous_function_signatureContext)

	// EnterExplicit_anonymous_function_parameter_list is called when entering the explicit_anonymous_function_parameter_list production.
	EnterExplicit_anonymous_function_parameter_list(c *Explicit_anonymous_function_parameter_listContext)

	// EnterExplicit_anonymous_function_parameter is called when entering the explicit_anonymous_function_parameter production.
	EnterExplicit_anonymous_function_parameter(c *Explicit_anonymous_function_parameterContext)

	// EnterImplicit_anonymous_function_parameter_list is called when entering the implicit_anonymous_function_parameter_list production.
	EnterImplicit_anonymous_function_parameter_list(c *Implicit_anonymous_function_parameter_listContext)

	// EnterAnonymous_function_body is called when entering the anonymous_function_body production.
	EnterAnonymous_function_body(c *Anonymous_function_bodyContext)

	// EnterQuery_expression is called when entering the query_expression production.
	EnterQuery_expression(c *Query_expressionContext)

	// EnterFrom_clause is called when entering the from_clause production.
	EnterFrom_clause(c *From_clauseContext)

	// EnterQuery_body is called when entering the query_body production.
	EnterQuery_body(c *Query_bodyContext)

	// EnterQuery_body_clause is called when entering the query_body_clause production.
	EnterQuery_body_clause(c *Query_body_clauseContext)

	// EnterLet_clause is called when entering the let_clause production.
	EnterLet_clause(c *Let_clauseContext)

	// EnterWhere_clause is called when entering the where_clause production.
	EnterWhere_clause(c *Where_clauseContext)

	// EnterCombined_join_clause is called when entering the combined_join_clause production.
	EnterCombined_join_clause(c *Combined_join_clauseContext)

	// EnterOrderby_clause is called when entering the orderby_clause production.
	EnterOrderby_clause(c *Orderby_clauseContext)

	// EnterOrdering is called when entering the ordering production.
	EnterOrdering(c *OrderingContext)

	// EnterSelect_or_group_clause is called when entering the select_or_group_clause production.
	EnterSelect_or_group_clause(c *Select_or_group_clauseContext)

	// EnterQuery_continuation is called when entering the query_continuation production.
	EnterQuery_continuation(c *Query_continuationContext)

	// EnterStatement is called when entering the statement production.
	EnterStatement(c *StatementContext)

	// EnterDeclarationStatement is called when entering the declarationStatement production.
	EnterDeclarationStatement(c *DeclarationStatementContext)

	// EnterLocal_function_declaration is called when entering the local_function_declaration production.
	EnterLocal_function_declaration(c *Local_function_declarationContext)

	// EnterLocal_function_header is called when entering the local_function_header production.
	EnterLocal_function_header(c *Local_function_headerContext)

	// EnterLocal_function_modifiers is called when entering the local_function_modifiers production.
	EnterLocal_function_modifiers(c *Local_function_modifiersContext)

	// EnterLocal_function_body is called when entering the local_function_body production.
	EnterLocal_function_body(c *Local_function_bodyContext)

	// EnterLabeled_Statement is called when entering the labeled_Statement production.
	EnterLabeled_Statement(c *Labeled_StatementContext)

	// EnterEmbedded_statement is called when entering the embedded_statement production.
	EnterEmbedded_statement(c *Embedded_statementContext)

	// EnterTheEmptyStatement is called when entering the theEmptyStatement production.
	EnterTheEmptyStatement(c *TheEmptyStatementContext)

	// EnterExpressionStatement is called when entering the expressionStatement production.
	EnterExpressionStatement(c *ExpressionStatementContext)

	// EnterIfStatement is called when entering the ifStatement production.
	EnterIfStatement(c *IfStatementContext)

	// EnterSwitchStatement is called when entering the switchStatement production.
	EnterSwitchStatement(c *SwitchStatementContext)

	// EnterWhileStatement is called when entering the whileStatement production.
	EnterWhileStatement(c *WhileStatementContext)

	// EnterDoStatement is called when entering the doStatement production.
	EnterDoStatement(c *DoStatementContext)

	// EnterForStatement is called when entering the forStatement production.
	EnterForStatement(c *ForStatementContext)

	// EnterForeachStatement is called when entering the foreachStatement production.
	EnterForeachStatement(c *ForeachStatementContext)

	// EnterBreakStatement is called when entering the breakStatement production.
	EnterBreakStatement(c *BreakStatementContext)

	// EnterContinueStatement is called when entering the continueStatement production.
	EnterContinueStatement(c *ContinueStatementContext)

	// EnterGotoStatement is called when entering the gotoStatement production.
	EnterGotoStatement(c *GotoStatementContext)

	// EnterReturnStatement is called when entering the returnStatement production.
	EnterReturnStatement(c *ReturnStatementContext)

	// EnterThrowStatement is called when entering the throwStatement production.
	EnterThrowStatement(c *ThrowStatementContext)

	// EnterTryStatement is called when entering the tryStatement production.
	EnterTryStatement(c *TryStatementContext)

	// EnterCheckedStatement is called when entering the checkedStatement production.
	EnterCheckedStatement(c *CheckedStatementContext)

	// EnterUncheckedStatement is called when entering the uncheckedStatement production.
	EnterUncheckedStatement(c *UncheckedStatementContext)

	// EnterLockStatement is called when entering the lockStatement production.
	EnterLockStatement(c *LockStatementContext)

	// EnterUsingStatement is called when entering the usingStatement production.
	EnterUsingStatement(c *UsingStatementContext)

	// EnterYieldStatement is called when entering the yieldStatement production.
	EnterYieldStatement(c *YieldStatementContext)

	// EnterUnsafeStatement is called when entering the unsafeStatement production.
	EnterUnsafeStatement(c *UnsafeStatementContext)

	// EnterFixedStatement is called when entering the fixedStatement production.
	EnterFixedStatement(c *FixedStatementContext)

	// EnterBlock is called when entering the block production.
	EnterBlock(c *BlockContext)

	// EnterLocal_variable_declaration is called when entering the local_variable_declaration production.
	EnterLocal_variable_declaration(c *Local_variable_declarationContext)

	// EnterLocal_variable_type is called when entering the local_variable_type production.
	EnterLocal_variable_type(c *Local_variable_typeContext)

	// EnterLocal_variable_declarator is called when entering the local_variable_declarator production.
	EnterLocal_variable_declarator(c *Local_variable_declaratorContext)

	// EnterLocal_variable_initializer is called when entering the local_variable_initializer production.
	EnterLocal_variable_initializer(c *Local_variable_initializerContext)

	// EnterLocal_constant_declaration is called when entering the local_constant_declaration production.
	EnterLocal_constant_declaration(c *Local_constant_declarationContext)

	// EnterIf_body is called when entering the if_body production.
	EnterIf_body(c *If_bodyContext)

	// EnterSwitch_section is called when entering the switch_section production.
	EnterSwitch_section(c *Switch_sectionContext)

	// EnterSwitch_label is called when entering the switch_label production.
	EnterSwitch_label(c *Switch_labelContext)

	// EnterCase_guard is called when entering the case_guard production.
	EnterCase_guard(c *Case_guardContext)

	// EnterStatement_list is called when entering the statement_list production.
	EnterStatement_list(c *Statement_listContext)

	// EnterFor_initializer is called when entering the for_initializer production.
	EnterFor_initializer(c *For_initializerContext)

	// EnterFor_iterator is called when entering the for_iterator production.
	EnterFor_iterator(c *For_iteratorContext)

	// EnterCatch_clauses is called when entering the catch_clauses production.
	EnterCatch_clauses(c *Catch_clausesContext)

	// EnterSpecific_catch_clause is called when entering the specific_catch_clause production.
	EnterSpecific_catch_clause(c *Specific_catch_clauseContext)

	// EnterGeneral_catch_clause is called when entering the general_catch_clause production.
	EnterGeneral_catch_clause(c *General_catch_clauseContext)

	// EnterException_filter is called when entering the exception_filter production.
	EnterException_filter(c *Exception_filterContext)

	// EnterFinally_clause is called when entering the finally_clause production.
	EnterFinally_clause(c *Finally_clauseContext)

	// EnterResource_acquisition is called when entering the resource_acquisition production.
	EnterResource_acquisition(c *Resource_acquisitionContext)

	// EnterNamespace_declaration is called when entering the namespace_declaration production.
	EnterNamespace_declaration(c *Namespace_declarationContext)

	// EnterQualified_identifier is called when entering the qualified_identifier production.
	EnterQualified_identifier(c *Qualified_identifierContext)

	// EnterNamespace_body is called when entering the namespace_body production.
	EnterNamespace_body(c *Namespace_bodyContext)

	// EnterExtern_alias_directives is called when entering the extern_alias_directives production.
	EnterExtern_alias_directives(c *Extern_alias_directivesContext)

	// EnterExtern_alias_directive is called when entering the extern_alias_directive production.
	EnterExtern_alias_directive(c *Extern_alias_directiveContext)

	// EnterUsing_directives is called when entering the using_directives production.
	EnterUsing_directives(c *Using_directivesContext)

	// EnterUsingAliasDirective is called when entering the usingAliasDirective production.
	EnterUsingAliasDirective(c *UsingAliasDirectiveContext)

	// EnterUsingNamespaceDirective is called when entering the usingNamespaceDirective production.
	EnterUsingNamespaceDirective(c *UsingNamespaceDirectiveContext)

	// EnterUsingStaticDirective is called when entering the usingStaticDirective production.
	EnterUsingStaticDirective(c *UsingStaticDirectiveContext)

	// EnterNamespace_member_declarations is called when entering the namespace_member_declarations production.
	EnterNamespace_member_declarations(c *Namespace_member_declarationsContext)

	// EnterNamespace_member_declaration is called when entering the namespace_member_declaration production.
	EnterNamespace_member_declaration(c *Namespace_member_declarationContext)

	// EnterType_declaration is called when entering the type_declaration production.
	EnterType_declaration(c *Type_declarationContext)

	// EnterQualified_alias_member is called when entering the qualified_alias_member production.
	EnterQualified_alias_member(c *Qualified_alias_memberContext)

	// EnterType_parameter_list is called when entering the type_parameter_list production.
	EnterType_parameter_list(c *Type_parameter_listContext)

	// EnterType_parameter is called when entering the type_parameter production.
	EnterType_parameter(c *Type_parameterContext)

	// EnterClass_base is called when entering the class_base production.
	EnterClass_base(c *Class_baseContext)

	// EnterInterface_type_list is called when entering the interface_type_list production.
	EnterInterface_type_list(c *Interface_type_listContext)

	// EnterType_parameter_constraints_clauses is called when entering the type_parameter_constraints_clauses production.
	EnterType_parameter_constraints_clauses(c *Type_parameter_constraints_clausesContext)

	// EnterType_parameter_constraints_clause is called when entering the type_parameter_constraints_clause production.
	EnterType_parameter_constraints_clause(c *Type_parameter_constraints_clauseContext)

	// EnterType_parameter_constraints is called when entering the type_parameter_constraints production.
	EnterType_parameter_constraints(c *Type_parameter_constraintsContext)

	// EnterPrimary_constraint is called when entering the primary_constraint production.
	EnterPrimary_constraint(c *Primary_constraintContext)

	// EnterSecondary_constraints is called when entering the secondary_constraints production.
	EnterSecondary_constraints(c *Secondary_constraintsContext)

	// EnterConstructor_constraint is called when entering the constructor_constraint production.
	EnterConstructor_constraint(c *Constructor_constraintContext)

	// EnterClass_body is called when entering the class_body production.
	EnterClass_body(c *Class_bodyContext)

	// EnterClass_member_declarations is called when entering the class_member_declarations production.
	EnterClass_member_declarations(c *Class_member_declarationsContext)

	// EnterClass_member_declaration is called when entering the class_member_declaration production.
	EnterClass_member_declaration(c *Class_member_declarationContext)

	// EnterAll_member_modifiers is called when entering the all_member_modifiers production.
	EnterAll_member_modifiers(c *All_member_modifiersContext)

	// EnterAll_member_modifier is called when entering the all_member_modifier production.
	EnterAll_member_modifier(c *All_member_modifierContext)

	// EnterCommon_member_declaration is called when entering the common_member_declaration production.
	EnterCommon_member_declaration(c *Common_member_declarationContext)

	// EnterTyped_member_declaration is called when entering the typed_member_declaration production.
	EnterTyped_member_declaration(c *Typed_member_declarationContext)

	// EnterConstant_declarators is called when entering the constant_declarators production.
	EnterConstant_declarators(c *Constant_declaratorsContext)

	// EnterConstant_declarator is called when entering the constant_declarator production.
	EnterConstant_declarator(c *Constant_declaratorContext)

	// EnterVariable_declarators is called when entering the variable_declarators production.
	EnterVariable_declarators(c *Variable_declaratorsContext)

	// EnterVariable_declarator is called when entering the variable_declarator production.
	EnterVariable_declarator(c *Variable_declaratorContext)

	// EnterVariable_initializer is called when entering the variable_initializer production.
	EnterVariable_initializer(c *Variable_initializerContext)

	// EnterReturn_type is called when entering the return_type production.
	EnterReturn_type(c *Return_typeContext)

	// EnterMember_name is called when entering the member_name production.
	EnterMember_name(c *Member_nameContext)

	// EnterMethod_body is called when entering the method_body production.
	EnterMethod_body(c *Method_bodyContext)

	// EnterFormal_parameter_list is called when entering the formal_parameter_list production.
	EnterFormal_parameter_list(c *Formal_parameter_listContext)

	// EnterFixed_parameters is called when entering the fixed_parameters production.
	EnterFixed_parameters(c *Fixed_parametersContext)

	// EnterFixed_parameter is called when entering the fixed_parameter production.
	EnterFixed_parameter(c *Fixed_parameterContext)

	// EnterParameter_modifier is called when entering the parameter_modifier production.
	EnterParameter_modifier(c *Parameter_modifierContext)

	// EnterParameter_array is called when entering the parameter_array production.
	EnterParameter_array(c *Parameter_arrayContext)

	// EnterAccessor_declarations is called when entering the accessor_declarations production.
	EnterAccessor_declarations(c *Accessor_declarationsContext)

	// EnterGet_accessor_declaration is called when entering the get_accessor_declaration production.
	EnterGet_accessor_declaration(c *Get_accessor_declarationContext)

	// EnterSet_accessor_declaration is called when entering the set_accessor_declaration production.
	EnterSet_accessor_declaration(c *Set_accessor_declarationContext)

	// EnterAccessor_modifier is called when entering the accessor_modifier production.
	EnterAccessor_modifier(c *Accessor_modifierContext)

	// EnterAccessor_body is called when entering the accessor_body production.
	EnterAccessor_body(c *Accessor_bodyContext)

	// EnterEvent_accessor_declarations is called when entering the event_accessor_declarations production.
	EnterEvent_accessor_declarations(c *Event_accessor_declarationsContext)

	// EnterAdd_accessor_declaration is called when entering the add_accessor_declaration production.
	EnterAdd_accessor_declaration(c *Add_accessor_declarationContext)

	// EnterRemove_accessor_declaration is called when entering the remove_accessor_declaration production.
	EnterRemove_accessor_declaration(c *Remove_accessor_declarationContext)

	// EnterOverloadable_operator is called when entering the overloadable_operator production.
	EnterOverloadable_operator(c *Overloadable_operatorContext)

	// EnterConversion_operator_declarator is called when entering the conversion_operator_declarator production.
	EnterConversion_operator_declarator(c *Conversion_operator_declaratorContext)

	// EnterConstructor_initializer is called when entering the constructor_initializer production.
	EnterConstructor_initializer(c *Constructor_initializerContext)

	// EnterBody is called when entering the body production.
	EnterBody(c *BodyContext)

	// EnterStruct_interfaces is called when entering the struct_interfaces production.
	EnterStruct_interfaces(c *Struct_interfacesContext)

	// EnterStruct_body is called when entering the struct_body production.
	EnterStruct_body(c *Struct_bodyContext)

	// EnterStruct_member_declaration is called when entering the struct_member_declaration production.
	EnterStruct_member_declaration(c *Struct_member_declarationContext)

	// EnterArray_type is called when entering the array_type production.
	EnterArray_type(c *Array_typeContext)

	// EnterRank_specifier is called when entering the rank_specifier production.
	EnterRank_specifier(c *Rank_specifierContext)

	// EnterArray_initializer is called when entering the array_initializer production.
	EnterArray_initializer(c *Array_initializerContext)

	// EnterVariant_type_parameter_list is called when entering the variant_type_parameter_list production.
	EnterVariant_type_parameter_list(c *Variant_type_parameter_listContext)

	// EnterVariant_type_parameter is called when entering the variant_type_parameter production.
	EnterVariant_type_parameter(c *Variant_type_parameterContext)

	// EnterVariance_annotation is called when entering the variance_annotation production.
	EnterVariance_annotation(c *Variance_annotationContext)

	// EnterInterface_base is called when entering the interface_base production.
	EnterInterface_base(c *Interface_baseContext)

	// EnterInterface_body is called when entering the interface_body production.
	EnterInterface_body(c *Interface_bodyContext)

	// EnterInterface_member_declaration is called when entering the interface_member_declaration production.
	EnterInterface_member_declaration(c *Interface_member_declarationContext)

	// EnterInterface_accessors is called when entering the interface_accessors production.
	EnterInterface_accessors(c *Interface_accessorsContext)

	// EnterEnum_base is called when entering the enum_base production.
	EnterEnum_base(c *Enum_baseContext)

	// EnterEnum_body is called when entering the enum_body production.
	EnterEnum_body(c *Enum_bodyContext)

	// EnterEnum_member_declaration is called when entering the enum_member_declaration production.
	EnterEnum_member_declaration(c *Enum_member_declarationContext)

	// EnterGlobal_attribute_section is called when entering the global_attribute_section production.
	EnterGlobal_attribute_section(c *Global_attribute_sectionContext)

	// EnterGlobal_attribute_target is called when entering the global_attribute_target production.
	EnterGlobal_attribute_target(c *Global_attribute_targetContext)

	// EnterAttributes is called when entering the attributes production.
	EnterAttributes(c *AttributesContext)

	// EnterAttribute_section is called when entering the attribute_section production.
	EnterAttribute_section(c *Attribute_sectionContext)

	// EnterAttribute_target is called when entering the attribute_target production.
	EnterAttribute_target(c *Attribute_targetContext)

	// EnterAttribute_list is called when entering the attribute_list production.
	EnterAttribute_list(c *Attribute_listContext)

	// EnterAttribute is called when entering the attribute production.
	EnterAttribute(c *AttributeContext)

	// EnterAttribute_argument is called when entering the attribute_argument production.
	EnterAttribute_argument(c *Attribute_argumentContext)

	// EnterPointer_type is called when entering the pointer_type production.
	EnterPointer_type(c *Pointer_typeContext)

	// EnterFixed_pointer_declarators is called when entering the fixed_pointer_declarators production.
	EnterFixed_pointer_declarators(c *Fixed_pointer_declaratorsContext)

	// EnterFixed_pointer_declarator is called when entering the fixed_pointer_declarator production.
	EnterFixed_pointer_declarator(c *Fixed_pointer_declaratorContext)

	// EnterFixed_pointer_initializer is called when entering the fixed_pointer_initializer production.
	EnterFixed_pointer_initializer(c *Fixed_pointer_initializerContext)

	// EnterFixed_size_buffer_declarator is called when entering the fixed_size_buffer_declarator production.
	EnterFixed_size_buffer_declarator(c *Fixed_size_buffer_declaratorContext)

	// EnterStackalloc_initializer is called when entering the stackalloc_initializer production.
	EnterStackalloc_initializer(c *Stackalloc_initializerContext)

	// EnterRight_arrow is called when entering the right_arrow production.
	EnterRight_arrow(c *Right_arrowContext)

	// EnterRight_shift is called when entering the right_shift production.
	EnterRight_shift(c *Right_shiftContext)

	// EnterRight_shift_assignment is called when entering the right_shift_assignment production.
	EnterRight_shift_assignment(c *Right_shift_assignmentContext)

	// EnterLiteral is called when entering the literal production.
	EnterLiteral(c *LiteralContext)

	// EnterBoolean_literal is called when entering the boolean_literal production.
	EnterBoolean_literal(c *Boolean_literalContext)

	// EnterString_literal is called when entering the string_literal production.
	EnterString_literal(c *String_literalContext)

	// EnterInterpolated_regular_string is called when entering the interpolated_regular_string production.
	EnterInterpolated_regular_string(c *Interpolated_regular_stringContext)

	// EnterInterpolated_verbatium_string is called when entering the interpolated_verbatium_string production.
	EnterInterpolated_verbatium_string(c *Interpolated_verbatium_stringContext)

	// EnterInterpolated_regular_string_part is called when entering the interpolated_regular_string_part production.
	EnterInterpolated_regular_string_part(c *Interpolated_regular_string_partContext)

	// EnterInterpolated_verbatium_string_part is called when entering the interpolated_verbatium_string_part production.
	EnterInterpolated_verbatium_string_part(c *Interpolated_verbatium_string_partContext)

	// EnterInterpolated_string_expression is called when entering the interpolated_string_expression production.
	EnterInterpolated_string_expression(c *Interpolated_string_expressionContext)

	// EnterKeyword is called when entering the keyword production.
	EnterKeyword(c *KeywordContext)

	// EnterClass_definition is called when entering the class_definition production.
	EnterClass_definition(c *Class_definitionContext)

	// EnterStruct_definition is called when entering the struct_definition production.
	EnterStruct_definition(c *Struct_definitionContext)

	// EnterInterface_definition is called when entering the interface_definition production.
	EnterInterface_definition(c *Interface_definitionContext)

	// EnterEnum_definition is called when entering the enum_definition production.
	EnterEnum_definition(c *Enum_definitionContext)

	// EnterDelegate_definition is called when entering the delegate_definition production.
	EnterDelegate_definition(c *Delegate_definitionContext)

	// EnterEvent_declaration is called when entering the event_declaration production.
	EnterEvent_declaration(c *Event_declarationContext)

	// EnterField_declaration is called when entering the field_declaration production.
	EnterField_declaration(c *Field_declarationContext)

	// EnterProperty_declaration is called when entering the property_declaration production.
	EnterProperty_declaration(c *Property_declarationContext)

	// EnterConstant_declaration is called when entering the constant_declaration production.
	EnterConstant_declaration(c *Constant_declarationContext)

	// EnterIndexer_declaration is called when entering the indexer_declaration production.
	EnterIndexer_declaration(c *Indexer_declarationContext)

	// EnterDestructor_definition is called when entering the destructor_definition production.
	EnterDestructor_definition(c *Destructor_definitionContext)

	// EnterConstructor_declaration is called when entering the constructor_declaration production.
	EnterConstructor_declaration(c *Constructor_declarationContext)

	// EnterMethod_declaration is called when entering the method_declaration production.
	EnterMethod_declaration(c *Method_declarationContext)

	// EnterMethod_member_name is called when entering the method_member_name production.
	EnterMethod_member_name(c *Method_member_nameContext)

	// EnterOperator_declaration is called when entering the operator_declaration production.
	EnterOperator_declaration(c *Operator_declarationContext)

	// EnterArg_declaration is called when entering the arg_declaration production.
	EnterArg_declaration(c *Arg_declarationContext)

	// EnterMethod_invocation is called when entering the method_invocation production.
	EnterMethod_invocation(c *Method_invocationContext)

	// EnterObject_creation_expression is called when entering the object_creation_expression production.
	EnterObject_creation_expression(c *Object_creation_expressionContext)

	// EnterIdentifier is called when entering the identifier production.
	EnterIdentifier(c *IdentifierContext)

	// ExitCompilation_unit is called when exiting the compilation_unit production.
	ExitCompilation_unit(c *Compilation_unitContext)

	// ExitNamespace_or_type_name is called when exiting the namespace_or_type_name production.
	ExitNamespace_or_type_name(c *Namespace_or_type_nameContext)

	// ExitType_ is called when exiting the type_ production.
	ExitType_(c *Type_Context)

	// ExitBase_type is called when exiting the base_type production.
	ExitBase_type(c *Base_typeContext)

	// ExitTuple_type is called when exiting the tuple_type production.
	ExitTuple_type(c *Tuple_typeContext)

	// ExitTuple_element is called when exiting the tuple_element production.
	ExitTuple_element(c *Tuple_elementContext)

	// ExitSimple_type is called when exiting the simple_type production.
	ExitSimple_type(c *Simple_typeContext)

	// ExitNumeric_type is called when exiting the numeric_type production.
	ExitNumeric_type(c *Numeric_typeContext)

	// ExitIntegral_type is called when exiting the integral_type production.
	ExitIntegral_type(c *Integral_typeContext)

	// ExitFloating_point_type is called when exiting the floating_point_type production.
	ExitFloating_point_type(c *Floating_point_typeContext)

	// ExitClass_type is called when exiting the class_type production.
	ExitClass_type(c *Class_typeContext)

	// ExitType_argument_list is called when exiting the type_argument_list production.
	ExitType_argument_list(c *Type_argument_listContext)

	// ExitArgument_list is called when exiting the argument_list production.
	ExitArgument_list(c *Argument_listContext)

	// ExitArgument is called when exiting the argument production.
	ExitArgument(c *ArgumentContext)

	// ExitExpression is called when exiting the expression production.
	ExitExpression(c *ExpressionContext)

	// ExitNon_assignment_expression is called when exiting the non_assignment_expression production.
	ExitNon_assignment_expression(c *Non_assignment_expressionContext)

	// ExitAssignment is called when exiting the assignment production.
	ExitAssignment(c *AssignmentContext)

	// ExitAssignment_operator is called when exiting the assignment_operator production.
	ExitAssignment_operator(c *Assignment_operatorContext)

	// ExitConditional_expression is called when exiting the conditional_expression production.
	ExitConditional_expression(c *Conditional_expressionContext)

	// ExitNull_coalescing_expression is called when exiting the null_coalescing_expression production.
	ExitNull_coalescing_expression(c *Null_coalescing_expressionContext)

	// ExitConditional_or_expression is called when exiting the conditional_or_expression production.
	ExitConditional_or_expression(c *Conditional_or_expressionContext)

	// ExitConditional_and_expression is called when exiting the conditional_and_expression production.
	ExitConditional_and_expression(c *Conditional_and_expressionContext)

	// ExitInclusive_or_expression is called when exiting the inclusive_or_expression production.
	ExitInclusive_or_expression(c *Inclusive_or_expressionContext)

	// ExitExclusive_or_expression is called when exiting the exclusive_or_expression production.
	ExitExclusive_or_expression(c *Exclusive_or_expressionContext)

	// ExitAnd_expression is called when exiting the and_expression production.
	ExitAnd_expression(c *And_expressionContext)

	// ExitEquality_expression is called when exiting the equality_expression production.
	ExitEquality_expression(c *Equality_expressionContext)

	// ExitRelational_expression is called when exiting the relational_expression production.
	ExitRelational_expression(c *Relational_expressionContext)

	// ExitShift_expression is called when exiting the shift_expression production.
	ExitShift_expression(c *Shift_expressionContext)

	// ExitAdditive_expression is called when exiting the additive_expression production.
	ExitAdditive_expression(c *Additive_expressionContext)

	// ExitMultiplicative_expression is called when exiting the multiplicative_expression production.
	ExitMultiplicative_expression(c *Multiplicative_expressionContext)

	// ExitSwitch_expression is called when exiting the switch_expression production.
	ExitSwitch_expression(c *Switch_expressionContext)

	// ExitSwitch_expression_arms is called when exiting the switch_expression_arms production.
	ExitSwitch_expression_arms(c *Switch_expression_armsContext)

	// ExitSwitch_expression_arm is called when exiting the switch_expression_arm production.
	ExitSwitch_expression_arm(c *Switch_expression_armContext)

	// ExitRange_expression is called when exiting the range_expression production.
	ExitRange_expression(c *Range_expressionContext)

	// ExitUnary_expression is called when exiting the unary_expression production.
	ExitUnary_expression(c *Unary_expressionContext)

	// ExitCast_expression is called when exiting the cast_expression production.
	ExitCast_expression(c *Cast_expressionContext)

	// ExitPrimary_expression is called when exiting the primary_expression production.
	ExitPrimary_expression(c *Primary_expressionContext)

	// ExitLiteralExpression is called when exiting the literalExpression production.
	ExitLiteralExpression(c *LiteralExpressionContext)

	// ExitSimpleNameExpression is called when exiting the simpleNameExpression production.
	ExitSimpleNameExpression(c *SimpleNameExpressionContext)

	// ExitParenthesisExpressions is called when exiting the parenthesisExpressions production.
	ExitParenthesisExpressions(c *ParenthesisExpressionsContext)

	// ExitMemberAccessExpression is called when exiting the memberAccessExpression production.
	ExitMemberAccessExpression(c *MemberAccessExpressionContext)

	// ExitLiteralAccessExpression is called when exiting the literalAccessExpression production.
	ExitLiteralAccessExpression(c *LiteralAccessExpressionContext)

	// ExitThisReferenceExpression is called when exiting the thisReferenceExpression production.
	ExitThisReferenceExpression(c *ThisReferenceExpressionContext)

	// ExitBaseAccessExpression is called when exiting the baseAccessExpression production.
	ExitBaseAccessExpression(c *BaseAccessExpressionContext)

	// ExitObjectCreationExpression is called when exiting the objectCreationExpression production.
	ExitObjectCreationExpression(c *ObjectCreationExpressionContext)

	// ExitTupleExpression is called when exiting the tupleExpression production.
	ExitTupleExpression(c *TupleExpressionContext)

	// ExitTypeofExpression is called when exiting the typeofExpression production.
	ExitTypeofExpression(c *TypeofExpressionContext)

	// ExitCheckedExpression is called when exiting the checkedExpression production.
	ExitCheckedExpression(c *CheckedExpressionContext)

	// ExitUncheckedExpression is called when exiting the uncheckedExpression production.
	ExitUncheckedExpression(c *UncheckedExpressionContext)

	// ExitDefaultValueExpression is called when exiting the defaultValueExpression production.
	ExitDefaultValueExpression(c *DefaultValueExpressionContext)

	// ExitAnonymousMethodExpression is called when exiting the anonymousMethodExpression production.
	ExitAnonymousMethodExpression(c *AnonymousMethodExpressionContext)

	// ExitSizeofExpression is called when exiting the sizeofExpression production.
	ExitSizeofExpression(c *SizeofExpressionContext)

	// ExitNameofExpression is called when exiting the nameofExpression production.
	ExitNameofExpression(c *NameofExpressionContext)

	// ExitThrowable_expression is called when exiting the throwable_expression production.
	ExitThrowable_expression(c *Throwable_expressionContext)

	// ExitThrow_expression is called when exiting the throw_expression production.
	ExitThrow_expression(c *Throw_expressionContext)

	// ExitMember_access is called when exiting the member_access production.
	ExitMember_access(c *Member_accessContext)

	// ExitBracket_expression is called when exiting the bracket_expression production.
	ExitBracket_expression(c *Bracket_expressionContext)

	// ExitIndexer_argument is called when exiting the indexer_argument production.
	ExitIndexer_argument(c *Indexer_argumentContext)

	// ExitPredefined_type is called when exiting the predefined_type production.
	ExitPredefined_type(c *Predefined_typeContext)

	// ExitExpression_list is called when exiting the expression_list production.
	ExitExpression_list(c *Expression_listContext)

	// ExitObject_or_collection_initializer is called when exiting the object_or_collection_initializer production.
	ExitObject_or_collection_initializer(c *Object_or_collection_initializerContext)

	// ExitObject_initializer is called when exiting the object_initializer production.
	ExitObject_initializer(c *Object_initializerContext)

	// ExitMember_initializer_list is called when exiting the member_initializer_list production.
	ExitMember_initializer_list(c *Member_initializer_listContext)

	// ExitMember_initializer is called when exiting the member_initializer production.
	ExitMember_initializer(c *Member_initializerContext)

	// ExitInitializer_value is called when exiting the initializer_value production.
	ExitInitializer_value(c *Initializer_valueContext)

	// ExitCollection_initializer is called when exiting the collection_initializer production.
	ExitCollection_initializer(c *Collection_initializerContext)

	// ExitElement_initializer is called when exiting the element_initializer production.
	ExitElement_initializer(c *Element_initializerContext)

	// ExitAnonymous_object_initializer is called when exiting the anonymous_object_initializer production.
	ExitAnonymous_object_initializer(c *Anonymous_object_initializerContext)

	// ExitMember_declarator_list is called when exiting the member_declarator_list production.
	ExitMember_declarator_list(c *Member_declarator_listContext)

	// ExitMember_declarator is called when exiting the member_declarator production.
	ExitMember_declarator(c *Member_declaratorContext)

	// ExitUnbound_type_name is called when exiting the unbound_type_name production.
	ExitUnbound_type_name(c *Unbound_type_nameContext)

	// ExitGeneric_dimension_specifier is called when exiting the generic_dimension_specifier production.
	ExitGeneric_dimension_specifier(c *Generic_dimension_specifierContext)

	// ExitIsType is called when exiting the isType production.
	ExitIsType(c *IsTypeContext)

	// ExitIsTypePatternArms is called when exiting the isTypePatternArms production.
	ExitIsTypePatternArms(c *IsTypePatternArmsContext)

	// ExitIsTypePatternArm is called when exiting the isTypePatternArm production.
	ExitIsTypePatternArm(c *IsTypePatternArmContext)

	// ExitLambda_expression is called when exiting the lambda_expression production.
	ExitLambda_expression(c *Lambda_expressionContext)

	// ExitAnonymous_function_signature is called when exiting the anonymous_function_signature production.
	ExitAnonymous_function_signature(c *Anonymous_function_signatureContext)

	// ExitExplicit_anonymous_function_parameter_list is called when exiting the explicit_anonymous_function_parameter_list production.
	ExitExplicit_anonymous_function_parameter_list(c *Explicit_anonymous_function_parameter_listContext)

	// ExitExplicit_anonymous_function_parameter is called when exiting the explicit_anonymous_function_parameter production.
	ExitExplicit_anonymous_function_parameter(c *Explicit_anonymous_function_parameterContext)

	// ExitImplicit_anonymous_function_parameter_list is called when exiting the implicit_anonymous_function_parameter_list production.
	ExitImplicit_anonymous_function_parameter_list(c *Implicit_anonymous_function_parameter_listContext)

	// ExitAnonymous_function_body is called when exiting the anonymous_function_body production.
	ExitAnonymous_function_body(c *Anonymous_function_bodyContext)

	// ExitQuery_expression is called when exiting the query_expression production.
	ExitQuery_expression(c *Query_expressionContext)

	// ExitFrom_clause is called when exiting the from_clause production.
	ExitFrom_clause(c *From_clauseContext)

	// ExitQuery_body is called when exiting the query_body production.
	ExitQuery_body(c *Query_bodyContext)

	// ExitQuery_body_clause is called when exiting the query_body_clause production.
	ExitQuery_body_clause(c *Query_body_clauseContext)

	// ExitLet_clause is called when exiting the let_clause production.
	ExitLet_clause(c *Let_clauseContext)

	// ExitWhere_clause is called when exiting the where_clause production.
	ExitWhere_clause(c *Where_clauseContext)

	// ExitCombined_join_clause is called when exiting the combined_join_clause production.
	ExitCombined_join_clause(c *Combined_join_clauseContext)

	// ExitOrderby_clause is called when exiting the orderby_clause production.
	ExitOrderby_clause(c *Orderby_clauseContext)

	// ExitOrdering is called when exiting the ordering production.
	ExitOrdering(c *OrderingContext)

	// ExitSelect_or_group_clause is called when exiting the select_or_group_clause production.
	ExitSelect_or_group_clause(c *Select_or_group_clauseContext)

	// ExitQuery_continuation is called when exiting the query_continuation production.
	ExitQuery_continuation(c *Query_continuationContext)

	// ExitStatement is called when exiting the statement production.
	ExitStatement(c *StatementContext)

	// ExitDeclarationStatement is called when exiting the declarationStatement production.
	ExitDeclarationStatement(c *DeclarationStatementContext)

	// ExitLocal_function_declaration is called when exiting the local_function_declaration production.
	ExitLocal_function_declaration(c *Local_function_declarationContext)

	// ExitLocal_function_header is called when exiting the local_function_header production.
	ExitLocal_function_header(c *Local_function_headerContext)

	// ExitLocal_function_modifiers is called when exiting the local_function_modifiers production.
	ExitLocal_function_modifiers(c *Local_function_modifiersContext)

	// ExitLocal_function_body is called when exiting the local_function_body production.
	ExitLocal_function_body(c *Local_function_bodyContext)

	// ExitLabeled_Statement is called when exiting the labeled_Statement production.
	ExitLabeled_Statement(c *Labeled_StatementContext)

	// ExitEmbedded_statement is called when exiting the embedded_statement production.
	ExitEmbedded_statement(c *Embedded_statementContext)

	// ExitTheEmptyStatement is called when exiting the theEmptyStatement production.
	ExitTheEmptyStatement(c *TheEmptyStatementContext)

	// ExitExpressionStatement is called when exiting the expressionStatement production.
	ExitExpressionStatement(c *ExpressionStatementContext)

	// ExitIfStatement is called when exiting the ifStatement production.
	ExitIfStatement(c *IfStatementContext)

	// ExitSwitchStatement is called when exiting the switchStatement production.
	ExitSwitchStatement(c *SwitchStatementContext)

	// ExitWhileStatement is called when exiting the whileStatement production.
	ExitWhileStatement(c *WhileStatementContext)

	// ExitDoStatement is called when exiting the doStatement production.
	ExitDoStatement(c *DoStatementContext)

	// ExitForStatement is called when exiting the forStatement production.
	ExitForStatement(c *ForStatementContext)

	// ExitForeachStatement is called when exiting the foreachStatement production.
	ExitForeachStatement(c *ForeachStatementContext)

	// ExitBreakStatement is called when exiting the breakStatement production.
	ExitBreakStatement(c *BreakStatementContext)

	// ExitContinueStatement is called when exiting the continueStatement production.
	ExitContinueStatement(c *ContinueStatementContext)

	// ExitGotoStatement is called when exiting the gotoStatement production.
	ExitGotoStatement(c *GotoStatementContext)

	// ExitReturnStatement is called when exiting the returnStatement production.
	ExitReturnStatement(c *ReturnStatementContext)

	// ExitThrowStatement is called when exiting the throwStatement production.
	ExitThrowStatement(c *ThrowStatementContext)

	// ExitTryStatement is called when exiting the tryStatement production.
	ExitTryStatement(c *TryStatementContext)

	// ExitCheckedStatement is called when exiting the checkedStatement production.
	ExitCheckedStatement(c *CheckedStatementContext)

	// ExitUncheckedStatement is called when exiting the uncheckedStatement production.
	ExitUncheckedStatement(c *UncheckedStatementContext)

	// ExitLockStatement is called when exiting the lockStatement production.
	ExitLockStatement(c *LockStatementContext)

	// ExitUsingStatement is called when exiting the usingStatement production.
	ExitUsingStatement(c *UsingStatementContext)

	// ExitYieldStatement is called when exiting the yieldStatement production.
	ExitYieldStatement(c *YieldStatementContext)

	// ExitUnsafeStatement is called when exiting the unsafeStatement production.
	ExitUnsafeStatement(c *UnsafeStatementContext)

	// ExitFixedStatement is called when exiting the fixedStatement production.
	ExitFixedStatement(c *FixedStatementContext)

	// ExitBlock is called when exiting the block production.
	ExitBlock(c *BlockContext)

	// ExitLocal_variable_declaration is called when exiting the local_variable_declaration production.
	ExitLocal_variable_declaration(c *Local_variable_declarationContext)

	// ExitLocal_variable_type is called when exiting the local_variable_type production.
	ExitLocal_variable_type(c *Local_variable_typeContext)

	// ExitLocal_variable_declarator is called when exiting the local_variable_declarator production.
	ExitLocal_variable_declarator(c *Local_variable_declaratorContext)

	// ExitLocal_variable_initializer is called when exiting the local_variable_initializer production.
	ExitLocal_variable_initializer(c *Local_variable_initializerContext)

	// ExitLocal_constant_declaration is called when exiting the local_constant_declaration production.
	ExitLocal_constant_declaration(c *Local_constant_declarationContext)

	// ExitIf_body is called when exiting the if_body production.
	ExitIf_body(c *If_bodyContext)

	// ExitSwitch_section is called when exiting the switch_section production.
	ExitSwitch_section(c *Switch_sectionContext)

	// ExitSwitch_label is called when exiting the switch_label production.
	ExitSwitch_label(c *Switch_labelContext)

	// ExitCase_guard is called when exiting the case_guard production.
	ExitCase_guard(c *Case_guardContext)

	// ExitStatement_list is called when exiting the statement_list production.
	ExitStatement_list(c *Statement_listContext)

	// ExitFor_initializer is called when exiting the for_initializer production.
	ExitFor_initializer(c *For_initializerContext)

	// ExitFor_iterator is called when exiting the for_iterator production.
	ExitFor_iterator(c *For_iteratorContext)

	// ExitCatch_clauses is called when exiting the catch_clauses production.
	ExitCatch_clauses(c *Catch_clausesContext)

	// ExitSpecific_catch_clause is called when exiting the specific_catch_clause production.
	ExitSpecific_catch_clause(c *Specific_catch_clauseContext)

	// ExitGeneral_catch_clause is called when exiting the general_catch_clause production.
	ExitGeneral_catch_clause(c *General_catch_clauseContext)

	// ExitException_filter is called when exiting the exception_filter production.
	ExitException_filter(c *Exception_filterContext)

	// ExitFinally_clause is called when exiting the finally_clause production.
	ExitFinally_clause(c *Finally_clauseContext)

	// ExitResource_acquisition is called when exiting the resource_acquisition production.
	ExitResource_acquisition(c *Resource_acquisitionContext)

	// ExitNamespace_declaration is called when exiting the namespace_declaration production.
	ExitNamespace_declaration(c *Namespace_declarationContext)

	// ExitQualified_identifier is called when exiting the qualified_identifier production.
	ExitQualified_identifier(c *Qualified_identifierContext)

	// ExitNamespace_body is called when exiting the namespace_body production.
	ExitNamespace_body(c *Namespace_bodyContext)

	// ExitExtern_alias_directives is called when exiting the extern_alias_directives production.
	ExitExtern_alias_directives(c *Extern_alias_directivesContext)

	// ExitExtern_alias_directive is called when exiting the extern_alias_directive production.
	ExitExtern_alias_directive(c *Extern_alias_directiveContext)

	// ExitUsing_directives is called when exiting the using_directives production.
	ExitUsing_directives(c *Using_directivesContext)

	// ExitUsingAliasDirective is called when exiting the usingAliasDirective production.
	ExitUsingAliasDirective(c *UsingAliasDirectiveContext)

	// ExitUsingNamespaceDirective is called when exiting the usingNamespaceDirective production.
	ExitUsingNamespaceDirective(c *UsingNamespaceDirectiveContext)

	// ExitUsingStaticDirective is called when exiting the usingStaticDirective production.
	ExitUsingStaticDirective(c *UsingStaticDirectiveContext)

	// ExitNamespace_member_declarations is called when exiting the namespace_member_declarations production.
	ExitNamespace_member_declarations(c *Namespace_member_declarationsContext)

	// ExitNamespace_member_declaration is called when exiting the namespace_member_declaration production.
	ExitNamespace_member_declaration(c *Namespace_member_declarationContext)

	// ExitType_declaration is called when exiting the type_declaration production.
	ExitType_declaration(c *Type_declarationContext)

	// ExitQualified_alias_member is called when exiting the qualified_alias_member production.
	ExitQualified_alias_member(c *Qualified_alias_memberContext)

	// ExitType_parameter_list is called when exiting the type_parameter_list production.
	ExitType_parameter_list(c *Type_parameter_listContext)

	// ExitType_parameter is called when exiting the type_parameter production.
	ExitType_parameter(c *Type_parameterContext)

	// ExitClass_base is called when exiting the class_base production.
	ExitClass_base(c *Class_baseContext)

	// ExitInterface_type_list is called when exiting the interface_type_list production.
	ExitInterface_type_list(c *Interface_type_listContext)

	// ExitType_parameter_constraints_clauses is called when exiting the type_parameter_constraints_clauses production.
	ExitType_parameter_constraints_clauses(c *Type_parameter_constraints_clausesContext)

	// ExitType_parameter_constraints_clause is called when exiting the type_parameter_constraints_clause production.
	ExitType_parameter_constraints_clause(c *Type_parameter_constraints_clauseContext)

	// ExitType_parameter_constraints is called when exiting the type_parameter_constraints production.
	ExitType_parameter_constraints(c *Type_parameter_constraintsContext)

	// ExitPrimary_constraint is called when exiting the primary_constraint production.
	ExitPrimary_constraint(c *Primary_constraintContext)

	// ExitSecondary_constraints is called when exiting the secondary_constraints production.
	ExitSecondary_constraints(c *Secondary_constraintsContext)

	// ExitConstructor_constraint is called when exiting the constructor_constraint production.
	ExitConstructor_constraint(c *Constructor_constraintContext)

	// ExitClass_body is called when exiting the class_body production.
	ExitClass_body(c *Class_bodyContext)

	// ExitClass_member_declarations is called when exiting the class_member_declarations production.
	ExitClass_member_declarations(c *Class_member_declarationsContext)

	// ExitClass_member_declaration is called when exiting the class_member_declaration production.
	ExitClass_member_declaration(c *Class_member_declarationContext)

	// ExitAll_member_modifiers is called when exiting the all_member_modifiers production.
	ExitAll_member_modifiers(c *All_member_modifiersContext)

	// ExitAll_member_modifier is called when exiting the all_member_modifier production.
	ExitAll_member_modifier(c *All_member_modifierContext)

	// ExitCommon_member_declaration is called when exiting the common_member_declaration production.
	ExitCommon_member_declaration(c *Common_member_declarationContext)

	// ExitTyped_member_declaration is called when exiting the typed_member_declaration production.
	ExitTyped_member_declaration(c *Typed_member_declarationContext)

	// ExitConstant_declarators is called when exiting the constant_declarators production.
	ExitConstant_declarators(c *Constant_declaratorsContext)

	// ExitConstant_declarator is called when exiting the constant_declarator production.
	ExitConstant_declarator(c *Constant_declaratorContext)

	// ExitVariable_declarators is called when exiting the variable_declarators production.
	ExitVariable_declarators(c *Variable_declaratorsContext)

	// ExitVariable_declarator is called when exiting the variable_declarator production.
	ExitVariable_declarator(c *Variable_declaratorContext)

	// ExitVariable_initializer is called when exiting the variable_initializer production.
	ExitVariable_initializer(c *Variable_initializerContext)

	// ExitReturn_type is called when exiting the return_type production.
	ExitReturn_type(c *Return_typeContext)

	// ExitMember_name is called when exiting the member_name production.
	ExitMember_name(c *Member_nameContext)

	// ExitMethod_body is called when exiting the method_body production.
	ExitMethod_body(c *Method_bodyContext)

	// ExitFormal_parameter_list is called when exiting the formal_parameter_list production.
	ExitFormal_parameter_list(c *Formal_parameter_listContext)

	// ExitFixed_parameters is called when exiting the fixed_parameters production.
	ExitFixed_parameters(c *Fixed_parametersContext)

	// ExitFixed_parameter is called when exiting the fixed_parameter production.
	ExitFixed_parameter(c *Fixed_parameterContext)

	// ExitParameter_modifier is called when exiting the parameter_modifier production.
	ExitParameter_modifier(c *Parameter_modifierContext)

	// ExitParameter_array is called when exiting the parameter_array production.
	ExitParameter_array(c *Parameter_arrayContext)

	// ExitAccessor_declarations is called when exiting the accessor_declarations production.
	ExitAccessor_declarations(c *Accessor_declarationsContext)

	// ExitGet_accessor_declaration is called when exiting the get_accessor_declaration production.
	ExitGet_accessor_declaration(c *Get_accessor_declarationContext)

	// ExitSet_accessor_declaration is called when exiting the set_accessor_declaration production.
	ExitSet_accessor_declaration(c *Set_accessor_declarationContext)

	// ExitAccessor_modifier is called when exiting the accessor_modifier production.
	ExitAccessor_modifier(c *Accessor_modifierContext)

	// ExitAccessor_body is called when exiting the accessor_body production.
	ExitAccessor_body(c *Accessor_bodyContext)

	// ExitEvent_accessor_declarations is called when exiting the event_accessor_declarations production.
	ExitEvent_accessor_declarations(c *Event_accessor_declarationsContext)

	// ExitAdd_accessor_declaration is called when exiting the add_accessor_declaration production.
	ExitAdd_accessor_declaration(c *Add_accessor_declarationContext)

	// ExitRemove_accessor_declaration is called when exiting the remove_accessor_declaration production.
	ExitRemove_accessor_declaration(c *Remove_accessor_declarationContext)

	// ExitOverloadable_operator is called when exiting the overloadable_operator production.
	ExitOverloadable_operator(c *Overloadable_operatorContext)

	// ExitConversion_operator_declarator is called when exiting the conversion_operator_declarator production.
	ExitConversion_operator_declarator(c *Conversion_operator_declaratorContext)

	// ExitConstructor_initializer is called when exiting the constructor_initializer production.
	ExitConstructor_initializer(c *Constructor_initializerContext)

	// ExitBody is called when exiting the body production.
	ExitBody(c *BodyContext)

	// ExitStruct_interfaces is called when exiting the struct_interfaces production.
	ExitStruct_interfaces(c *Struct_interfacesContext)

	// ExitStruct_body is called when exiting the struct_body production.
	ExitStruct_body(c *Struct_bodyContext)

	// ExitStruct_member_declaration is called when exiting the struct_member_declaration production.
	ExitStruct_member_declaration(c *Struct_member_declarationContext)

	// ExitArray_type is called when exiting the array_type production.
	ExitArray_type(c *Array_typeContext)

	// ExitRank_specifier is called when exiting the rank_specifier production.
	ExitRank_specifier(c *Rank_specifierContext)

	// ExitArray_initializer is called when exiting the array_initializer production.
	ExitArray_initializer(c *Array_initializerContext)

	// ExitVariant_type_parameter_list is called when exiting the variant_type_parameter_list production.
	ExitVariant_type_parameter_list(c *Variant_type_parameter_listContext)

	// ExitVariant_type_parameter is called when exiting the variant_type_parameter production.
	ExitVariant_type_parameter(c *Variant_type_parameterContext)

	// ExitVariance_annotation is called when exiting the variance_annotation production.
	ExitVariance_annotation(c *Variance_annotationContext)

	// ExitInterface_base is called when exiting the interface_base production.
	ExitInterface_base(c *Interface_baseContext)

	// ExitInterface_body is called when exiting the interface_body production.
	ExitInterface_body(c *Interface_bodyContext)

	// ExitInterface_member_declaration is called when exiting the interface_member_declaration production.
	ExitInterface_member_declaration(c *Interface_member_declarationContext)

	// ExitInterface_accessors is called when exiting the interface_accessors production.
	ExitInterface_accessors(c *Interface_accessorsContext)

	// ExitEnum_base is called when exiting the enum_base production.
	ExitEnum_base(c *Enum_baseContext)

	// ExitEnum_body is called when exiting the enum_body production.
	ExitEnum_body(c *Enum_bodyContext)

	// ExitEnum_member_declaration is called when exiting the enum_member_declaration production.
	ExitEnum_member_declaration(c *Enum_member_declarationContext)

	// ExitGlobal_attribute_section is called when exiting the global_attribute_section production.
	ExitGlobal_attribute_section(c *Global_attribute_sectionContext)

	// ExitGlobal_attribute_target is called when exiting the global_attribute_target production.
	ExitGlobal_attribute_target(c *Global_attribute_targetContext)

	// ExitAttributes is called when exiting the attributes production.
	ExitAttributes(c *AttributesContext)

	// ExitAttribute_section is called when exiting the attribute_section production.
	ExitAttribute_section(c *Attribute_sectionContext)

	// ExitAttribute_target is called when exiting the attribute_target production.
	ExitAttribute_target(c *Attribute_targetContext)

	// ExitAttribute_list is called when exiting the attribute_list production.
	ExitAttribute_list(c *Attribute_listContext)

	// ExitAttribute is called when exiting the attribute production.
	ExitAttribute(c *AttributeContext)

	// ExitAttribute_argument is called when exiting the attribute_argument production.
	ExitAttribute_argument(c *Attribute_argumentContext)

	// ExitPointer_type is called when exiting the pointer_type production.
	ExitPointer_type(c *Pointer_typeContext)

	// ExitFixed_pointer_declarators is called when exiting the fixed_pointer_declarators production.
	ExitFixed_pointer_declarators(c *Fixed_pointer_declaratorsContext)

	// ExitFixed_pointer_declarator is called when exiting the fixed_pointer_declarator production.
	ExitFixed_pointer_declarator(c *Fixed_pointer_declaratorContext)

	// ExitFixed_pointer_initializer is called when exiting the fixed_pointer_initializer production.
	ExitFixed_pointer_initializer(c *Fixed_pointer_initializerContext)

	// ExitFixed_size_buffer_declarator is called when exiting the fixed_size_buffer_declarator production.
	ExitFixed_size_buffer_declarator(c *Fixed_size_buffer_declaratorContext)

	// ExitStackalloc_initializer is called when exiting the stackalloc_initializer production.
	ExitStackalloc_initializer(c *Stackalloc_initializerContext)

	// ExitRight_arrow is called when exiting the right_arrow production.
	ExitRight_arrow(c *Right_arrowContext)

	// ExitRight_shift is called when exiting the right_shift production.
	ExitRight_shift(c *Right_shiftContext)

	// ExitRight_shift_assignment is called when exiting the right_shift_assignment production.
	ExitRight_shift_assignment(c *Right_shift_assignmentContext)

	// ExitLiteral is called when exiting the literal production.
	ExitLiteral(c *LiteralContext)

	// ExitBoolean_literal is called when exiting the boolean_literal production.
	ExitBoolean_literal(c *Boolean_literalContext)

	// ExitString_literal is called when exiting the string_literal production.
	ExitString_literal(c *String_literalContext)

	// ExitInterpolated_regular_string is called when exiting the interpolated_regular_string production.
	ExitInterpolated_regular_string(c *Interpolated_regular_stringContext)

	// ExitInterpolated_verbatium_string is called when exiting the interpolated_verbatium_string production.
	ExitInterpolated_verbatium_string(c *Interpolated_verbatium_stringContext)

	// ExitInterpolated_regular_string_part is called when exiting the interpolated_regular_string_part production.
	ExitInterpolated_regular_string_part(c *Interpolated_regular_string_partContext)

	// ExitInterpolated_verbatium_string_part is called when exiting the interpolated_verbatium_string_part production.
	ExitInterpolated_verbatium_string_part(c *Interpolated_verbatium_string_partContext)

	// ExitInterpolated_string_expression is called when exiting the interpolated_string_expression production.
	ExitInterpolated_string_expression(c *Interpolated_string_expressionContext)

	// ExitKeyword is called when exiting the keyword production.
	ExitKeyword(c *KeywordContext)

	// ExitClass_definition is called when exiting the class_definition production.
	ExitClass_definition(c *Class_definitionContext)

	// ExitStruct_definition is called when exiting the struct_definition production.
	ExitStruct_definition(c *Struct_definitionContext)

	// ExitInterface_definition is called when exiting the interface_definition production.
	ExitInterface_definition(c *Interface_definitionContext)

	// ExitEnum_definition is called when exiting the enum_definition production.
	ExitEnum_definition(c *Enum_definitionContext)

	// ExitDelegate_definition is called when exiting the delegate_definition production.
	ExitDelegate_definition(c *Delegate_definitionContext)

	// ExitEvent_declaration is called when exiting the event_declaration production.
	ExitEvent_declaration(c *Event_declarationContext)

	// ExitField_declaration is called when exiting the field_declaration production.
	ExitField_declaration(c *Field_declarationContext)

	// ExitProperty_declaration is called when exiting the property_declaration production.
	ExitProperty_declaration(c *Property_declarationContext)

	// ExitConstant_declaration is called when exiting the constant_declaration production.
	ExitConstant_declaration(c *Constant_declarationContext)

	// ExitIndexer_declaration is called when exiting the indexer_declaration production.
	ExitIndexer_declaration(c *Indexer_declarationContext)

	// ExitDestructor_definition is called when exiting the destructor_definition production.
	ExitDestructor_definition(c *Destructor_definitionContext)

	// ExitConstructor_declaration is called when exiting the constructor_declaration production.
	ExitConstructor_declaration(c *Constructor_declarationContext)

	// ExitMethod_declaration is called when exiting the method_declaration production.
	ExitMethod_declaration(c *Method_declarationContext)

	// ExitMethod_member_name is called when exiting the method_member_name production.
	ExitMethod_member_name(c *Method_member_nameContext)

	// ExitOperator_declaration is called when exiting the operator_declaration production.
	ExitOperator_declaration(c *Operator_declarationContext)

	// ExitArg_declaration is called when exiting the arg_declaration production.
	ExitArg_declaration(c *Arg_declarationContext)

	// ExitMethod_invocation is called when exiting the method_invocation production.
	ExitMethod_invocation(c *Method_invocationContext)

	// ExitObject_creation_expression is called when exiting the object_creation_expression production.
	ExitObject_creation_expression(c *Object_creation_expressionContext)

	// ExitIdentifier is called when exiting the identifier production.
	ExitIdentifier(c *IdentifierContext)
}
