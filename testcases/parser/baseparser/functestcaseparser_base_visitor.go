// Code generated from FuncTestCaseParser.g4 by ANTLR 4.13.2. DO NOT EDIT.

package baseparser // FuncTestCaseParser
import "github.com/antlr4-go/antlr/v4"

type BaseFuncTestCaseParserVisitor struct {
	*antlr.BaseParseTreeVisitor
}

func (v *BaseFuncTestCaseParserVisitor) VisitDoc(ctx *DocContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitHeader(ctx *HeaderContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitVersion(ctx *VersionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitInclude(ctx *IncludeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitDependency(ctx *DependencyContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitTestGroupDescription(ctx *TestGroupDescriptionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitTestCase(ctx *TestCaseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitScalarFuncTestGroup(ctx *ScalarFuncTestGroupContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitAggregateFuncTestGroup(ctx *AggregateFuncTestGroupContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitWindowFuncTestGroup(ctx *WindowFuncTestGroupContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitArguments(ctx *ArgumentsContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitResult(ctx *ResultContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitArgument(ctx *ArgumentContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitAggFuncTestCase(ctx *AggFuncTestCaseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitMultiArgAggregateFuncCall(ctx *MultiArgAggregateFuncCallContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitCompactAggregateFuncCall(ctx *CompactAggregateFuncCallContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitSingleArgAggregateFuncCall(ctx *SingleArgAggregateFuncCallContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitWindowFuncTestCase(ctx *WindowFuncTestCaseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitWindowFuncCall(ctx *WindowFuncCallContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitWindowFuncName(ctx *WindowFuncNameContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitWindowResult(ctx *WindowResultContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitTableData(ctx *TableDataContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitTableRows(ctx *TableRowsContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitDataColumn(ctx *DataColumnContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitColumnValues(ctx *ColumnValuesContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitLiteral(ctx *LiteralContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitQualifiedAggregateFuncArgs(ctx *QualifiedAggregateFuncArgsContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitAggregateFuncArgs(ctx *AggregateFuncArgsContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitQualifiedAggregateFuncArg(ctx *QualifiedAggregateFuncArgContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitAggregateFuncArg(ctx *AggregateFuncArgContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitWindowFuncArgs(ctx *WindowFuncArgsContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitWindowFuncArg(ctx *WindowFuncArgContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitNumericLiteral(ctx *NumericLiteralContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitFloatLiteral(ctx *FloatLiteralContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitNullArg(ctx *NullArgContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitIntArg(ctx *IntArgContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitFloatArg(ctx *FloatArgContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitDecimalArg(ctx *DecimalArgContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitBooleanArg(ctx *BooleanArgContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitStringArg(ctx *StringArgContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitDateArg(ctx *DateArgContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitIntervalYearArg(ctx *IntervalYearArgContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitIntervalDayArg(ctx *IntervalDayArgContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitIntervalCompoundArg(ctx *IntervalCompoundArgContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitFixedCharArg(ctx *FixedCharArgContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitVarCharArg(ctx *VarCharArgContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitFixedBinaryArg(ctx *FixedBinaryArgContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitPrecisionTimeArg(ctx *PrecisionTimeArgContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitPrecisionTimestampArg(ctx *PrecisionTimestampArgContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitPrecisionTimestampTZArg(ctx *PrecisionTimestampTZArgContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitListArg(ctx *ListArgContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitStructArg(ctx *StructArgContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitMapArg(ctx *MapArgContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitUserDefinedArg(ctx *UserDefinedArgContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitLambdaArg(ctx *LambdaArgContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitFuncCallArg(ctx *FuncCallArgContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitEnumArg(ctx *EnumArgContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitLiteralList(ctx *LiteralListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitLiteralStruct(ctx *LiteralStructContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitLiteralMap(ctx *LiteralMapContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitMapEntry(ctx *MapEntryContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitCompoundLiteral(ctx *CompoundLiteralContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitLiteralLambda(ctx *LiteralLambdaContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitSingleParam(ctx *SingleParamContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitTupleParams(ctx *TupleParamsContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitLambdaBody(ctx *LambdaBodyContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitDataType(ctx *DataTypeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitBoolean(ctx *BooleanContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitInt(ctx *IntContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitFloat(ctx *FloatContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitString(ctx *StringContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitBinary(ctx *BinaryContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitDate(ctx *DateContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitIntervalYear(ctx *IntervalYearContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitUuid(ctx *UuidContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitUserDefined(ctx *UserDefinedContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitUserDefinedType(ctx *UserDefinedTypeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitBooleanType(ctx *BooleanTypeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitStringType(ctx *StringTypeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitBinaryType(ctx *BinaryTypeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitIntType(ctx *IntTypeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitFloatType(ctx *FloatTypeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitDateType(ctx *DateTypeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitIntervalYearType(ctx *IntervalYearTypeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitIntervalDayType(ctx *IntervalDayTypeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitIntervalCompoundType(ctx *IntervalCompoundTypeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitFixedCharType(ctx *FixedCharTypeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitVarCharType(ctx *VarCharTypeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitFixedBinaryType(ctx *FixedBinaryTypeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitDecimalType(ctx *DecimalTypeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitPrecisionTimeType(ctx *PrecisionTimeTypeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitPrecisionTimestampType(ctx *PrecisionTimestampTypeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitPrecisionTimestampTZType(ctx *PrecisionTimestampTZTypeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitList(ctx *ListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitStructType(ctx *StructTypeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitMapType(ctx *MapTypeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitFuncType(ctx *FuncTypeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitSingleFuncParam(ctx *SingleFuncParamContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitFuncParamsWithParens(ctx *FuncParamsWithParensContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitParameterizedType(ctx *ParameterizedTypeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitIntegerLiteral(ctx *IntegerLiteralContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitSubstraitError(ctx *SubstraitErrorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitFuncOption(ctx *FuncOptionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitOptionName(ctx *OptionNameContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitOptionValue(ctx *OptionValueContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitFuncOptions(ctx *FuncOptionsContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitNonReserved(ctx *NonReservedContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseFuncTestCaseParserVisitor) VisitIdentifier(ctx *IdentifierContext) interface{} {
	return v.VisitChildren(ctx)
}
