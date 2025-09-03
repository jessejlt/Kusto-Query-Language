// Code generated from Kql.g4 by ANTLR 4.13.1. DO NOT EDIT.

package kqlparser // Kql
import "github.com/antlr4-go/antlr/v4"

// A complete Visitor for a parse tree produced by KqlParser.
type KqlVisitor interface {
	antlr.ParseTreeVisitor

	// Visit a parse tree produced by KqlParser#top.
	VisitTop(ctx *TopContext) interface{}

	// Visit a parse tree produced by KqlParser#query.
	VisitQuery(ctx *QueryContext) interface{}

	// Visit a parse tree produced by KqlParser#statement.
	VisitStatement(ctx *StatementContext) interface{}

	// Visit a parse tree produced by KqlParser#aliasDatabaseStatement.
	VisitAliasDatabaseStatement(ctx *AliasDatabaseStatementContext) interface{}

	// Visit a parse tree produced by KqlParser#letStatement.
	VisitLetStatement(ctx *LetStatementContext) interface{}

	// Visit a parse tree produced by KqlParser#letVariableDeclaration.
	VisitLetVariableDeclaration(ctx *LetVariableDeclarationContext) interface{}

	// Visit a parse tree produced by KqlParser#letFunctionDeclaration.
	VisitLetFunctionDeclaration(ctx *LetFunctionDeclarationContext) interface{}

	// Visit a parse tree produced by KqlParser#letViewDeclaration.
	VisitLetViewDeclaration(ctx *LetViewDeclarationContext) interface{}

	// Visit a parse tree produced by KqlParser#letViewParameterList.
	VisitLetViewParameterList(ctx *LetViewParameterListContext) interface{}

	// Visit a parse tree produced by KqlParser#letMaterializeDeclaration.
	VisitLetMaterializeDeclaration(ctx *LetMaterializeDeclarationContext) interface{}

	// Visit a parse tree produced by KqlParser#letEntityGroupDeclaration.
	VisitLetEntityGroupDeclaration(ctx *LetEntityGroupDeclarationContext) interface{}

	// Visit a parse tree produced by KqlParser#letFunctionParameterList.
	VisitLetFunctionParameterList(ctx *LetFunctionParameterListContext) interface{}

	// Visit a parse tree produced by KqlParser#scalarParameter.
	VisitScalarParameter(ctx *ScalarParameterContext) interface{}

	// Visit a parse tree produced by KqlParser#scalarParameterDefault.
	VisitScalarParameterDefault(ctx *ScalarParameterDefaultContext) interface{}

	// Visit a parse tree produced by KqlParser#tabularParameter.
	VisitTabularParameter(ctx *TabularParameterContext) interface{}

	// Visit a parse tree produced by KqlParser#tabularParameterOpenSchema.
	VisitTabularParameterOpenSchema(ctx *TabularParameterOpenSchemaContext) interface{}

	// Visit a parse tree produced by KqlParser#tabularParameterRowSchema.
	VisitTabularParameterRowSchema(ctx *TabularParameterRowSchemaContext) interface{}

	// Visit a parse tree produced by KqlParser#tabularParameterRowSchemaColumnDeclaration.
	VisitTabularParameterRowSchemaColumnDeclaration(ctx *TabularParameterRowSchemaColumnDeclarationContext) interface{}

	// Visit a parse tree produced by KqlParser#letFunctionBody.
	VisitLetFunctionBody(ctx *LetFunctionBodyContext) interface{}

	// Visit a parse tree produced by KqlParser#letFunctionBodyStatement.
	VisitLetFunctionBodyStatement(ctx *LetFunctionBodyStatementContext) interface{}

	// Visit a parse tree produced by KqlParser#declarePatternStatement.
	VisitDeclarePatternStatement(ctx *DeclarePatternStatementContext) interface{}

	// Visit a parse tree produced by KqlParser#declarePatternDefinition.
	VisitDeclarePatternDefinition(ctx *DeclarePatternDefinitionContext) interface{}

	// Visit a parse tree produced by KqlParser#declarePatternParameterList.
	VisitDeclarePatternParameterList(ctx *DeclarePatternParameterListContext) interface{}

	// Visit a parse tree produced by KqlParser#declarePatternParameter.
	VisitDeclarePatternParameter(ctx *DeclarePatternParameterContext) interface{}

	// Visit a parse tree produced by KqlParser#declarePatternPathParameter.
	VisitDeclarePatternPathParameter(ctx *DeclarePatternPathParameterContext) interface{}

	// Visit a parse tree produced by KqlParser#declarePatternRule.
	VisitDeclarePatternRule(ctx *DeclarePatternRuleContext) interface{}

	// Visit a parse tree produced by KqlParser#declarePatternRuleArgumentList.
	VisitDeclarePatternRuleArgumentList(ctx *DeclarePatternRuleArgumentListContext) interface{}

	// Visit a parse tree produced by KqlParser#declarePatternRulePathArgument.
	VisitDeclarePatternRulePathArgument(ctx *DeclarePatternRulePathArgumentContext) interface{}

	// Visit a parse tree produced by KqlParser#declarePatternRuleArgument.
	VisitDeclarePatternRuleArgument(ctx *DeclarePatternRuleArgumentContext) interface{}

	// Visit a parse tree produced by KqlParser#declarePatternBody.
	VisitDeclarePatternBody(ctx *DeclarePatternBodyContext) interface{}

	// Visit a parse tree produced by KqlParser#restrictAccessStatement.
	VisitRestrictAccessStatement(ctx *RestrictAccessStatementContext) interface{}

	// Visit a parse tree produced by KqlParser#restrictAccessStatementEntity.
	VisitRestrictAccessStatementEntity(ctx *RestrictAccessStatementEntityContext) interface{}

	// Visit a parse tree produced by KqlParser#setStatement.
	VisitSetStatement(ctx *SetStatementContext) interface{}

	// Visit a parse tree produced by KqlParser#setStatementOptionValue.
	VisitSetStatementOptionValue(ctx *SetStatementOptionValueContext) interface{}

	// Visit a parse tree produced by KqlParser#declareQueryParametersStatement.
	VisitDeclareQueryParametersStatement(ctx *DeclareQueryParametersStatementContext) interface{}

	// Visit a parse tree produced by KqlParser#declareQueryParametersStatementParameter.
	VisitDeclareQueryParametersStatementParameter(ctx *DeclareQueryParametersStatementParameterContext) interface{}

	// Visit a parse tree produced by KqlParser#queryStatement.
	VisitQueryStatement(ctx *QueryStatementContext) interface{}

	// Visit a parse tree produced by KqlParser#expression.
	VisitExpression(ctx *ExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#pipeExpression.
	VisitPipeExpression(ctx *PipeExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#pipedOperator.
	VisitPipedOperator(ctx *PipedOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#pipeSubExpression.
	VisitPipeSubExpression(ctx *PipeSubExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#beforePipeExpression.
	VisitBeforePipeExpression(ctx *BeforePipeExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#afterPipeOperator.
	VisitAfterPipeOperator(ctx *AfterPipeOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#beforeOrAfterPipeOperator.
	VisitBeforeOrAfterPipeOperator(ctx *BeforeOrAfterPipeOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#forkPipeOperator.
	VisitForkPipeOperator(ctx *ForkPipeOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#asOperator.
	VisitAsOperator(ctx *AsOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#assertSchemaOperator.
	VisitAssertSchemaOperator(ctx *AssertSchemaOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#consumeOperator.
	VisitConsumeOperator(ctx *ConsumeOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#countOperator.
	VisitCountOperator(ctx *CountOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#countOperatorAsClause.
	VisitCountOperatorAsClause(ctx *CountOperatorAsClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#distinctOperator.
	VisitDistinctOperator(ctx *DistinctOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#distinctOperatorStarTarget.
	VisitDistinctOperatorStarTarget(ctx *DistinctOperatorStarTargetContext) interface{}

	// Visit a parse tree produced by KqlParser#distinctOperatorColumnListTarget.
	VisitDistinctOperatorColumnListTarget(ctx *DistinctOperatorColumnListTargetContext) interface{}

	// Visit a parse tree produced by KqlParser#evaluateOperator.
	VisitEvaluateOperator(ctx *EvaluateOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#evaluateOperatorSchemaClause.
	VisitEvaluateOperatorSchemaClause(ctx *EvaluateOperatorSchemaClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#extendOperator.
	VisitExtendOperator(ctx *ExtendOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#executeAndCacheOperator.
	VisitExecuteAndCacheOperator(ctx *ExecuteAndCacheOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#facetByOperator.
	VisitFacetByOperator(ctx *FacetByOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#facetByOperatorWithOperatorClause.
	VisitFacetByOperatorWithOperatorClause(ctx *FacetByOperatorWithOperatorClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#facetByOperatorWithExpressionClause.
	VisitFacetByOperatorWithExpressionClause(ctx *FacetByOperatorWithExpressionClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#findOperator.
	VisitFindOperator(ctx *FindOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#findOperatorParametersWhereClause.
	VisitFindOperatorParametersWhereClause(ctx *FindOperatorParametersWhereClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#findOperatorInClause.
	VisitFindOperatorInClause(ctx *FindOperatorInClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#findOperatorProjectClause.
	VisitFindOperatorProjectClause(ctx *FindOperatorProjectClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#findOperatorProjectExpression.
	VisitFindOperatorProjectExpression(ctx *FindOperatorProjectExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#findOperatorColumnExpression.
	VisitFindOperatorColumnExpression(ctx *FindOperatorColumnExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#findOperatorOptionalColumnType.
	VisitFindOperatorOptionalColumnType(ctx *FindOperatorOptionalColumnTypeContext) interface{}

	// Visit a parse tree produced by KqlParser#findOperatorPackExpression.
	VisitFindOperatorPackExpression(ctx *FindOperatorPackExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#findOperatorProjectSmartClause.
	VisitFindOperatorProjectSmartClause(ctx *FindOperatorProjectSmartClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#findOperatorProjectAwayClause.
	VisitFindOperatorProjectAwayClause(ctx *FindOperatorProjectAwayClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#findOperatorProjectAwayStar.
	VisitFindOperatorProjectAwayStar(ctx *FindOperatorProjectAwayStarContext) interface{}

	// Visit a parse tree produced by KqlParser#findOperatorProjectAwayColumnList.
	VisitFindOperatorProjectAwayColumnList(ctx *FindOperatorProjectAwayColumnListContext) interface{}

	// Visit a parse tree produced by KqlParser#findOperatorSource.
	VisitFindOperatorSource(ctx *FindOperatorSourceContext) interface{}

	// Visit a parse tree produced by KqlParser#findOperatorSourceEntityExpression.
	VisitFindOperatorSourceEntityExpression(ctx *FindOperatorSourceEntityExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#forkOperator.
	VisitForkOperator(ctx *ForkOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#forkOperatorFork.
	VisitForkOperatorFork(ctx *ForkOperatorForkContext) interface{}

	// Visit a parse tree produced by KqlParser#forkOperatorExpressionName.
	VisitForkOperatorExpressionName(ctx *ForkOperatorExpressionNameContext) interface{}

	// Visit a parse tree produced by KqlParser#forkOperatorExpression.
	VisitForkOperatorExpression(ctx *ForkOperatorExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#forkOperatorPipedOperator.
	VisitForkOperatorPipedOperator(ctx *ForkOperatorPipedOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#getSchemaOperator.
	VisitGetSchemaOperator(ctx *GetSchemaOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#graphMarkComponentsOperator.
	VisitGraphMarkComponentsOperator(ctx *GraphMarkComponentsOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#graphMatchOperator.
	VisitGraphMatchOperator(ctx *GraphMatchOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#graphMatchPattern.
	VisitGraphMatchPattern(ctx *GraphMatchPatternContext) interface{}

	// Visit a parse tree produced by KqlParser#graphMatchPatternNode.
	VisitGraphMatchPatternNode(ctx *GraphMatchPatternNodeContext) interface{}

	// Visit a parse tree produced by KqlParser#graphMatchPatternUnnamedEdge.
	VisitGraphMatchPatternUnnamedEdge(ctx *GraphMatchPatternUnnamedEdgeContext) interface{}

	// Visit a parse tree produced by KqlParser#graphMatchPatternNamedEdge.
	VisitGraphMatchPatternNamedEdge(ctx *GraphMatchPatternNamedEdgeContext) interface{}

	// Visit a parse tree produced by KqlParser#graphMatchPatternRange.
	VisitGraphMatchPatternRange(ctx *GraphMatchPatternRangeContext) interface{}

	// Visit a parse tree produced by KqlParser#graphMatchWhereClause.
	VisitGraphMatchWhereClause(ctx *GraphMatchWhereClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#graphMatchProjectClause.
	VisitGraphMatchProjectClause(ctx *GraphMatchProjectClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#graphToTableOperator.
	VisitGraphToTableOperator(ctx *GraphToTableOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#graphToTableOutput.
	VisitGraphToTableOutput(ctx *GraphToTableOutputContext) interface{}

	// Visit a parse tree produced by KqlParser#graphToTableAsClause.
	VisitGraphToTableAsClause(ctx *GraphToTableAsClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#graphShortestPathsOperator.
	VisitGraphShortestPathsOperator(ctx *GraphShortestPathsOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#invokeOperator.
	VisitInvokeOperator(ctx *InvokeOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#joinOperator.
	VisitJoinOperator(ctx *JoinOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#joinOperatorOnClause.
	VisitJoinOperatorOnClause(ctx *JoinOperatorOnClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#joinOperatorWhereClause.
	VisitJoinOperatorWhereClause(ctx *JoinOperatorWhereClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#lookupOperator.
	VisitLookupOperator(ctx *LookupOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#macroExpandOperator.
	VisitMacroExpandOperator(ctx *MacroExpandOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#macroExpandEntityGroup.
	VisitMacroExpandEntityGroup(ctx *MacroExpandEntityGroupContext) interface{}

	// Visit a parse tree produced by KqlParser#entityGroupExpression.
	VisitEntityGroupExpression(ctx *EntityGroupExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#makeGraphOperator.
	VisitMakeGraphOperator(ctx *MakeGraphOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#makeGraphIdClause.
	VisitMakeGraphIdClause(ctx *MakeGraphIdClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#makeGraphTablesAndKeysClause.
	VisitMakeGraphTablesAndKeysClause(ctx *MakeGraphTablesAndKeysClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#makeGraphPartitionedByClause.
	VisitMakeGraphPartitionedByClause(ctx *MakeGraphPartitionedByClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#makeSeriesOperator.
	VisitMakeSeriesOperator(ctx *MakeSeriesOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#makeSeriesOperatorOnClause.
	VisitMakeSeriesOperatorOnClause(ctx *MakeSeriesOperatorOnClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#makeSeriesOperatorAggregation.
	VisitMakeSeriesOperatorAggregation(ctx *MakeSeriesOperatorAggregationContext) interface{}

	// Visit a parse tree produced by KqlParser#makeSeriesOperatorExpressionDefaultClause.
	VisitMakeSeriesOperatorExpressionDefaultClause(ctx *MakeSeriesOperatorExpressionDefaultClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#makeSeriesOperatorInRangeClause.
	VisitMakeSeriesOperatorInRangeClause(ctx *MakeSeriesOperatorInRangeClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#makeSeriesOperatorFromToStepClause.
	VisitMakeSeriesOperatorFromToStepClause(ctx *MakeSeriesOperatorFromToStepClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#makeSeriesOperatorByClause.
	VisitMakeSeriesOperatorByClause(ctx *MakeSeriesOperatorByClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#mvapplyOperator.
	VisitMvapplyOperator(ctx *MvapplyOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#mvapplyOperatorLimitClause.
	VisitMvapplyOperatorLimitClause(ctx *MvapplyOperatorLimitClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#mvapplyOperatorIdClause.
	VisitMvapplyOperatorIdClause(ctx *MvapplyOperatorIdClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#mvapplyOperatorExpression.
	VisitMvapplyOperatorExpression(ctx *MvapplyOperatorExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#mvapplyOperatorExpressionToClause.
	VisitMvapplyOperatorExpressionToClause(ctx *MvapplyOperatorExpressionToClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#mvexpandOperator.
	VisitMvexpandOperator(ctx *MvexpandOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#mvexpandOperatorExpression.
	VisitMvexpandOperatorExpression(ctx *MvexpandOperatorExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#parseOperator.
	VisitParseOperator(ctx *ParseOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#parseOperatorKindClause.
	VisitParseOperatorKindClause(ctx *ParseOperatorKindClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#parseOperatorFlagsClause.
	VisitParseOperatorFlagsClause(ctx *ParseOperatorFlagsClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#parseOperatorNameAndOptionalType.
	VisitParseOperatorNameAndOptionalType(ctx *ParseOperatorNameAndOptionalTypeContext) interface{}

	// Visit a parse tree produced by KqlParser#parseOperatorPattern.
	VisitParseOperatorPattern(ctx *ParseOperatorPatternContext) interface{}

	// Visit a parse tree produced by KqlParser#parseOperatorPatternSegment.
	VisitParseOperatorPatternSegment(ctx *ParseOperatorPatternSegmentContext) interface{}

	// Visit a parse tree produced by KqlParser#parseWhereOperator.
	VisitParseWhereOperator(ctx *ParseWhereOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#parseKvOperator.
	VisitParseKvOperator(ctx *ParseKvOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#parseKvWithClause.
	VisitParseKvWithClause(ctx *ParseKvWithClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#partitionOperator.
	VisitPartitionOperator(ctx *PartitionOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#partitionOperatorInClause.
	VisitPartitionOperatorInClause(ctx *PartitionOperatorInClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#partitionOperatorSubExpressionBody.
	VisitPartitionOperatorSubExpressionBody(ctx *PartitionOperatorSubExpressionBodyContext) interface{}

	// Visit a parse tree produced by KqlParser#partitionOperatorFullExpressionBody.
	VisitPartitionOperatorFullExpressionBody(ctx *PartitionOperatorFullExpressionBodyContext) interface{}

	// Visit a parse tree produced by KqlParser#partitionByOperator.
	VisitPartitionByOperator(ctx *PartitionByOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#partitionByOperatorIdClause.
	VisitPartitionByOperatorIdClause(ctx *PartitionByOperatorIdClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#printOperator.
	VisitPrintOperator(ctx *PrintOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#projectAwayOperator.
	VisitProjectAwayOperator(ctx *ProjectAwayOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#projectKeepOperator.
	VisitProjectKeepOperator(ctx *ProjectKeepOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#projectOperator.
	VisitProjectOperator(ctx *ProjectOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#projectRenameOperator.
	VisitProjectRenameOperator(ctx *ProjectRenameOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#projectReorderOperator.
	VisitProjectReorderOperator(ctx *ProjectReorderOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#projectReorderExpression.
	VisitProjectReorderExpression(ctx *ProjectReorderExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#reduceByOperator.
	VisitReduceByOperator(ctx *ReduceByOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#reduceByWithClause.
	VisitReduceByWithClause(ctx *ReduceByWithClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#renderOperator.
	VisitRenderOperator(ctx *RenderOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#renderOperatorWithClause.
	VisitRenderOperatorWithClause(ctx *RenderOperatorWithClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#renderOperatorLegacyPropertyList.
	VisitRenderOperatorLegacyPropertyList(ctx *RenderOperatorLegacyPropertyListContext) interface{}

	// Visit a parse tree produced by KqlParser#renderOperatorProperty.
	VisitRenderOperatorProperty(ctx *RenderOperatorPropertyContext) interface{}

	// Visit a parse tree produced by KqlParser#renderPropertyNameList.
	VisitRenderPropertyNameList(ctx *RenderPropertyNameListContext) interface{}

	// Visit a parse tree produced by KqlParser#renderOperatorLegacyProperty.
	VisitRenderOperatorLegacyProperty(ctx *RenderOperatorLegacyPropertyContext) interface{}

	// Visit a parse tree produced by KqlParser#sampleDistinctOperator.
	VisitSampleDistinctOperator(ctx *SampleDistinctOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#sampleOperator.
	VisitSampleOperator(ctx *SampleOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#scanOperator.
	VisitScanOperator(ctx *ScanOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#scanOperatorOrderByClause.
	VisitScanOperatorOrderByClause(ctx *ScanOperatorOrderByClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#scanOperatorPartitionByClause.
	VisitScanOperatorPartitionByClause(ctx *ScanOperatorPartitionByClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#scanOperatorDeclareClause.
	VisitScanOperatorDeclareClause(ctx *ScanOperatorDeclareClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#scanOperatorStep.
	VisitScanOperatorStep(ctx *ScanOperatorStepContext) interface{}

	// Visit a parse tree produced by KqlParser#scanOperatorStepOutputClause.
	VisitScanOperatorStepOutputClause(ctx *ScanOperatorStepOutputClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#scanOperatorBody.
	VisitScanOperatorBody(ctx *ScanOperatorBodyContext) interface{}

	// Visit a parse tree produced by KqlParser#scanOperatorAssignment.
	VisitScanOperatorAssignment(ctx *ScanOperatorAssignmentContext) interface{}

	// Visit a parse tree produced by KqlParser#searchOperator.
	VisitSearchOperator(ctx *SearchOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#searchOperatorStarAndExpression.
	VisitSearchOperatorStarAndExpression(ctx *SearchOperatorStarAndExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#searchOperatorInClause.
	VisitSearchOperatorInClause(ctx *SearchOperatorInClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#serializeOperator.
	VisitSerializeOperator(ctx *SerializeOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#sortOperator.
	VisitSortOperator(ctx *SortOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#orderedExpression.
	VisitOrderedExpression(ctx *OrderedExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#sortOrdering.
	VisitSortOrdering(ctx *SortOrderingContext) interface{}

	// Visit a parse tree produced by KqlParser#summarizeOperator.
	VisitSummarizeOperator(ctx *SummarizeOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#summarizeOperatorByClause.
	VisitSummarizeOperatorByClause(ctx *SummarizeOperatorByClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#summarizeOperatorLegacyBinClause.
	VisitSummarizeOperatorLegacyBinClause(ctx *SummarizeOperatorLegacyBinClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#takeOperator.
	VisitTakeOperator(ctx *TakeOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#topOperator.
	VisitTopOperator(ctx *TopOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#topHittersOperator.
	VisitTopHittersOperator(ctx *TopHittersOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#topHittersOperatorByClause.
	VisitTopHittersOperatorByClause(ctx *TopHittersOperatorByClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#topNestedOperator.
	VisitTopNestedOperator(ctx *TopNestedOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#topNestedOperatorPart.
	VisitTopNestedOperatorPart(ctx *TopNestedOperatorPartContext) interface{}

	// Visit a parse tree produced by KqlParser#topNestedOperatorWithOthersClause.
	VisitTopNestedOperatorWithOthersClause(ctx *TopNestedOperatorWithOthersClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#unionOperator.
	VisitUnionOperator(ctx *UnionOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#unionOperatorExpression.
	VisitUnionOperatorExpression(ctx *UnionOperatorExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#whereOperator.
	VisitWhereOperator(ctx *WhereOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#contextualSubExpression.
	VisitContextualSubExpression(ctx *ContextualSubExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#contextualPipeExpression.
	VisitContextualPipeExpression(ctx *ContextualPipeExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#contextualPipeExpressionPipedOperator.
	VisitContextualPipeExpressionPipedOperator(ctx *ContextualPipeExpressionPipedOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#strictQueryOperatorParameter.
	VisitStrictQueryOperatorParameter(ctx *StrictQueryOperatorParameterContext) interface{}

	// Visit a parse tree produced by KqlParser#relaxedQueryOperatorParameter.
	VisitRelaxedQueryOperatorParameter(ctx *RelaxedQueryOperatorParameterContext) interface{}

	// Visit a parse tree produced by KqlParser#queryOperatorProperty.
	VisitQueryOperatorProperty(ctx *QueryOperatorPropertyContext) interface{}

	// Visit a parse tree produced by KqlParser#namedExpression.
	VisitNamedExpression(ctx *NamedExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#namedExpressionNameClause.
	VisitNamedExpressionNameClause(ctx *NamedExpressionNameClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#namedExpressionNameList.
	VisitNamedExpressionNameList(ctx *NamedExpressionNameListContext) interface{}

	// Visit a parse tree produced by KqlParser#scopedFunctionCallExpression.
	VisitScopedFunctionCallExpression(ctx *ScopedFunctionCallExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#unnamedExpression.
	VisitUnnamedExpression(ctx *UnnamedExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#logicalOrExpression.
	VisitLogicalOrExpression(ctx *LogicalOrExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#logicalOrOperation.
	VisitLogicalOrOperation(ctx *LogicalOrOperationContext) interface{}

	// Visit a parse tree produced by KqlParser#logicalAndExpression.
	VisitLogicalAndExpression(ctx *LogicalAndExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#logicalAndOperation.
	VisitLogicalAndOperation(ctx *LogicalAndOperationContext) interface{}

	// Visit a parse tree produced by KqlParser#equalityExpression.
	VisitEqualityExpression(ctx *EqualityExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#equalsEqualityExpression.
	VisitEqualsEqualityExpression(ctx *EqualsEqualityExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#listEqualityExpression.
	VisitListEqualityExpression(ctx *ListEqualityExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#betweenEqualityExpression.
	VisitBetweenEqualityExpression(ctx *BetweenEqualityExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#starEqualityExpression.
	VisitStarEqualityExpression(ctx *StarEqualityExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#relationalExpression.
	VisitRelationalExpression(ctx *RelationalExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#additiveExpression.
	VisitAdditiveExpression(ctx *AdditiveExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#additiveOperation.
	VisitAdditiveOperation(ctx *AdditiveOperationContext) interface{}

	// Visit a parse tree produced by KqlParser#multiplicativeExpression.
	VisitMultiplicativeExpression(ctx *MultiplicativeExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#multiplicativeOperation.
	VisitMultiplicativeOperation(ctx *MultiplicativeOperationContext) interface{}

	// Visit a parse tree produced by KqlParser#stringOperatorExpression.
	VisitStringOperatorExpression(ctx *StringOperatorExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#stringBinaryOperatorExpression.
	VisitStringBinaryOperatorExpression(ctx *StringBinaryOperatorExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#stringBinaryOperation.
	VisitStringBinaryOperation(ctx *StringBinaryOperationContext) interface{}

	// Visit a parse tree produced by KqlParser#stringBinaryOperator.
	VisitStringBinaryOperator(ctx *StringBinaryOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#stringStarOperatorExpression.
	VisitStringStarOperatorExpression(ctx *StringStarOperatorExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#invocationExpression.
	VisitInvocationExpression(ctx *InvocationExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#functionCallOrPathExpression.
	VisitFunctionCallOrPathExpression(ctx *FunctionCallOrPathExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#functionCallOrPathRoot.
	VisitFunctionCallOrPathRoot(ctx *FunctionCallOrPathRootContext) interface{}

	// Visit a parse tree produced by KqlParser#functionCallOrPathPathExpression.
	VisitFunctionCallOrPathPathExpression(ctx *FunctionCallOrPathPathExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#functionCallOrPathOperation.
	VisitFunctionCallOrPathOperation(ctx *FunctionCallOrPathOperationContext) interface{}

	// Visit a parse tree produced by KqlParser#functionalCallOrPathPathOperation.
	VisitFunctionalCallOrPathPathOperation(ctx *FunctionalCallOrPathPathOperationContext) interface{}

	// Visit a parse tree produced by KqlParser#functionCallOrPathElementOperation.
	VisitFunctionCallOrPathElementOperation(ctx *FunctionCallOrPathElementOperationContext) interface{}

	// Visit a parse tree produced by KqlParser#legacyFunctionCallOrPathElementOperation.
	VisitLegacyFunctionCallOrPathElementOperation(ctx *LegacyFunctionCallOrPathElementOperationContext) interface{}

	// Visit a parse tree produced by KqlParser#toScalarExpression.
	VisitToScalarExpression(ctx *ToScalarExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#toTableExpression.
	VisitToTableExpression(ctx *ToTableExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#noOptimizationParameter.
	VisitNoOptimizationParameter(ctx *NoOptimizationParameterContext) interface{}

	// Visit a parse tree produced by KqlParser#dotCompositeFunctionCallExpression.
	VisitDotCompositeFunctionCallExpression(ctx *DotCompositeFunctionCallExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#dotCompositeFunctionCallOperation.
	VisitDotCompositeFunctionCallOperation(ctx *DotCompositeFunctionCallOperationContext) interface{}

	// Visit a parse tree produced by KqlParser#functionCallExpression.
	VisitFunctionCallExpression(ctx *FunctionCallExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#namedFunctionCallExpression.
	VisitNamedFunctionCallExpression(ctx *NamedFunctionCallExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#argumentExpression.
	VisitArgumentExpression(ctx *ArgumentExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#countExpression.
	VisitCountExpression(ctx *CountExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#starExpression.
	VisitStarExpression(ctx *StarExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#primaryExpression.
	VisitPrimaryExpression(ctx *PrimaryExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#nameReferenceWithDataScope.
	VisitNameReferenceWithDataScope(ctx *NameReferenceWithDataScopeContext) interface{}

	// Visit a parse tree produced by KqlParser#dataScopeClause.
	VisitDataScopeClause(ctx *DataScopeClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#parenthesizedExpression.
	VisitParenthesizedExpression(ctx *ParenthesizedExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#rangeExpression.
	VisitRangeExpression(ctx *RangeExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#entityExpression.
	VisitEntityExpression(ctx *EntityExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#entityPathOrElementExpression.
	VisitEntityPathOrElementExpression(ctx *EntityPathOrElementExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#entityPathOrElementOperator.
	VisitEntityPathOrElementOperator(ctx *EntityPathOrElementOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#entityPathOperator.
	VisitEntityPathOperator(ctx *EntityPathOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#entityElementOperator.
	VisitEntityElementOperator(ctx *EntityElementOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#legacyEntityPathElementOperator.
	VisitLegacyEntityPathElementOperator(ctx *LegacyEntityPathElementOperatorContext) interface{}

	// Visit a parse tree produced by KqlParser#entityName.
	VisitEntityName(ctx *EntityNameContext) interface{}

	// Visit a parse tree produced by KqlParser#entityNameReference.
	VisitEntityNameReference(ctx *EntityNameReferenceContext) interface{}

	// Visit a parse tree produced by KqlParser#atSignName.
	VisitAtSignName(ctx *AtSignNameContext) interface{}

	// Visit a parse tree produced by KqlParser#extendedPathName.
	VisitExtendedPathName(ctx *ExtendedPathNameContext) interface{}

	// Visit a parse tree produced by KqlParser#wildcardedEntityExpression.
	VisitWildcardedEntityExpression(ctx *WildcardedEntityExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#wildcardedPathExpression.
	VisitWildcardedPathExpression(ctx *WildcardedPathExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#wildcardedPathName.
	VisitWildcardedPathName(ctx *WildcardedPathNameContext) interface{}

	// Visit a parse tree produced by KqlParser#contextualDataTableExpression.
	VisitContextualDataTableExpression(ctx *ContextualDataTableExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#dataTableExpression.
	VisitDataTableExpression(ctx *DataTableExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#rowSchema.
	VisitRowSchema(ctx *RowSchemaContext) interface{}

	// Visit a parse tree produced by KqlParser#rowSchemaColumnDeclaration.
	VisitRowSchemaColumnDeclaration(ctx *RowSchemaColumnDeclarationContext) interface{}

	// Visit a parse tree produced by KqlParser#externalDataExpression.
	VisitExternalDataExpression(ctx *ExternalDataExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#externalDataWithClause.
	VisitExternalDataWithClause(ctx *ExternalDataWithClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#externalDataWithClauseProperty.
	VisitExternalDataWithClauseProperty(ctx *ExternalDataWithClausePropertyContext) interface{}

	// Visit a parse tree produced by KqlParser#materializedViewCombineExpression.
	VisitMaterializedViewCombineExpression(ctx *MaterializedViewCombineExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#materializeViewCombineBaseClause.
	VisitMaterializeViewCombineBaseClause(ctx *MaterializeViewCombineBaseClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#materializedViewCombineDeltaClause.
	VisitMaterializedViewCombineDeltaClause(ctx *MaterializedViewCombineDeltaClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#materializedViewCombineAggregationsClause.
	VisitMaterializedViewCombineAggregationsClause(ctx *MaterializedViewCombineAggregationsClauseContext) interface{}

	// Visit a parse tree produced by KqlParser#scalarType.
	VisitScalarType(ctx *ScalarTypeContext) interface{}

	// Visit a parse tree produced by KqlParser#extendedScalarType.
	VisitExtendedScalarType(ctx *ExtendedScalarTypeContext) interface{}

	// Visit a parse tree produced by KqlParser#parameterName.
	VisitParameterName(ctx *ParameterNameContext) interface{}

	// Visit a parse tree produced by KqlParser#simpleNameReference.
	VisitSimpleNameReference(ctx *SimpleNameReferenceContext) interface{}

	// Visit a parse tree produced by KqlParser#extendedNameReference.
	VisitExtendedNameReference(ctx *ExtendedNameReferenceContext) interface{}

	// Visit a parse tree produced by KqlParser#wildcardedNameReference.
	VisitWildcardedNameReference(ctx *WildcardedNameReferenceContext) interface{}

	// Visit a parse tree produced by KqlParser#simpleOrWildcardedNameReference.
	VisitSimpleOrWildcardedNameReference(ctx *SimpleOrWildcardedNameReferenceContext) interface{}

	// Visit a parse tree produced by KqlParser#identifierName.
	VisitIdentifierName(ctx *IdentifierNameContext) interface{}

	// Visit a parse tree produced by KqlParser#keywordName.
	VisitKeywordName(ctx *KeywordNameContext) interface{}

	// Visit a parse tree produced by KqlParser#extendedKeywordName.
	VisitExtendedKeywordName(ctx *ExtendedKeywordNameContext) interface{}

	// Visit a parse tree produced by KqlParser#escapedName.
	VisitEscapedName(ctx *EscapedNameContext) interface{}

	// Visit a parse tree produced by KqlParser#identifierOrKeywordName.
	VisitIdentifierOrKeywordName(ctx *IdentifierOrKeywordNameContext) interface{}

	// Visit a parse tree produced by KqlParser#identifierOrKeywordOrEscapedName.
	VisitIdentifierOrKeywordOrEscapedName(ctx *IdentifierOrKeywordOrEscapedNameContext) interface{}

	// Visit a parse tree produced by KqlParser#identifierOrExtendedKeywordOrEscapedName.
	VisitIdentifierOrExtendedKeywordOrEscapedName(ctx *IdentifierOrExtendedKeywordOrEscapedNameContext) interface{}

	// Visit a parse tree produced by KqlParser#identifierOrExtendedKeywordName.
	VisitIdentifierOrExtendedKeywordName(ctx *IdentifierOrExtendedKeywordNameContext) interface{}

	// Visit a parse tree produced by KqlParser#wildcardedName.
	VisitWildcardedName(ctx *WildcardedNameContext) interface{}

	// Visit a parse tree produced by KqlParser#wildcardedNamePrefix.
	VisitWildcardedNamePrefix(ctx *WildcardedNamePrefixContext) interface{}

	// Visit a parse tree produced by KqlParser#wildcardedNameSegment.
	VisitWildcardedNameSegment(ctx *WildcardedNameSegmentContext) interface{}

	// Visit a parse tree produced by KqlParser#literalExpression.
	VisitLiteralExpression(ctx *LiteralExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#unsignedLiteralExpression.
	VisitUnsignedLiteralExpression(ctx *UnsignedLiteralExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#numberLikeLiteralExpression.
	VisitNumberLikeLiteralExpression(ctx *NumberLikeLiteralExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#numericLiteralExpression.
	VisitNumericLiteralExpression(ctx *NumericLiteralExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#signedLiteralExpression.
	VisitSignedLiteralExpression(ctx *SignedLiteralExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#longLiteralExpression.
	VisitLongLiteralExpression(ctx *LongLiteralExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#intLiteralExpression.
	VisitIntLiteralExpression(ctx *IntLiteralExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#realLiteralExpression.
	VisitRealLiteralExpression(ctx *RealLiteralExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#decimalLiteralExpression.
	VisitDecimalLiteralExpression(ctx *DecimalLiteralExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#dateTimeLiteralExpression.
	VisitDateTimeLiteralExpression(ctx *DateTimeLiteralExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#timeSpanLiteralExpression.
	VisitTimeSpanLiteralExpression(ctx *TimeSpanLiteralExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#booleanLiteralExpression.
	VisitBooleanLiteralExpression(ctx *BooleanLiteralExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#guidLiteralExpression.
	VisitGuidLiteralExpression(ctx *GuidLiteralExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#typeLiteralExpression.
	VisitTypeLiteralExpression(ctx *TypeLiteralExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#signedLongLiteralExpression.
	VisitSignedLongLiteralExpression(ctx *SignedLongLiteralExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#signedRealLiteralExpression.
	VisitSignedRealLiteralExpression(ctx *SignedRealLiteralExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#stringLiteralExpression.
	VisitStringLiteralExpression(ctx *StringLiteralExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#dynamicLiteralExpression.
	VisitDynamicLiteralExpression(ctx *DynamicLiteralExpressionContext) interface{}

	// Visit a parse tree produced by KqlParser#jsonValue.
	VisitJsonValue(ctx *JsonValueContext) interface{}

	// Visit a parse tree produced by KqlParser#jsonObject.
	VisitJsonObject(ctx *JsonObjectContext) interface{}

	// Visit a parse tree produced by KqlParser#jsonPair.
	VisitJsonPair(ctx *JsonPairContext) interface{}

	// Visit a parse tree produced by KqlParser#jsonArray.
	VisitJsonArray(ctx *JsonArrayContext) interface{}

	// Visit a parse tree produced by KqlParser#jsonBoolean.
	VisitJsonBoolean(ctx *JsonBooleanContext) interface{}

	// Visit a parse tree produced by KqlParser#jsonDateTime.
	VisitJsonDateTime(ctx *JsonDateTimeContext) interface{}

	// Visit a parse tree produced by KqlParser#jsonGuid.
	VisitJsonGuid(ctx *JsonGuidContext) interface{}

	// Visit a parse tree produced by KqlParser#jsonNull.
	VisitJsonNull(ctx *JsonNullContext) interface{}

	// Visit a parse tree produced by KqlParser#jsonString.
	VisitJsonString(ctx *JsonStringContext) interface{}

	// Visit a parse tree produced by KqlParser#jsonTimeSpan.
	VisitJsonTimeSpan(ctx *JsonTimeSpanContext) interface{}

	// Visit a parse tree produced by KqlParser#jsonLong.
	VisitJsonLong(ctx *JsonLongContext) interface{}

	// Visit a parse tree produced by KqlParser#jsonReal.
	VisitJsonReal(ctx *JsonRealContext) interface{}
}
