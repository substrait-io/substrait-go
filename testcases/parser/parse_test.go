package parser

import (
	"embed"
	"fmt"
	"io/fs"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/substrait-io/substrait"
	"github.com/substrait-io/substrait-go/v10/expr"
	"github.com/substrait-io/substrait-go/v10/extensions"
	"github.com/substrait-io/substrait-go/v10/functions"
	"github.com/substrait-io/substrait-go/v10/literal"
	"github.com/substrait-io/substrait-go/v10/types"
)

func resultLiteral(t *testing.T, r TestCaseResult) *CaseLiteral {
	t.Helper()
	lit, ok := r.(*CaseLiteral)
	require.True(t, ok, "expected *CaseLiteral, got %T", r)
	return lit
}

func TestNonValueOutcomeString(t *testing.T) {
	assert.Equal(t, "<!ERROR>", NonValueError.String())
	assert.Equal(t, "<!UNDEFINED>", NonValueUndefined.String())
}

func TestUnknownNonValueOutcomeStringPanics(t *testing.T) {
	assert.Panics(t, func() {
		_ = NonValueOutcome(99).String()
	})
}

func TestParseErrorResult(t *testing.T) {
	header := makeHeader("v1.0", "extension:io.substrait:functions_arithmetic")
	testFile, err := ParseTestCasesFromString(header + `# basic
add(1::i8, 2::i8) = <!ERROR>`)
	require.NoError(t, err)
	require.Len(t, testFile.TestCases, 1)

	assert.Equal(t, NonValueError, testFile.TestCases[0].Result)
	assert.Equal(t, "add(1::i8, 2::i8) = <!ERROR>", testFile.TestCases[0].String())
}

func TestParseUndefinedResult(t *testing.T) {
	header := makeHeader("v1.0", "extension:io.substrait:functions_arithmetic")
	testFile, err := ParseTestCasesFromString(header + `# basic
add(1::i8, 2::i8) = <!UNDEFINED>`)
	require.NoError(t, err)
	require.Len(t, testFile.TestCases, 1)

	assert.Equal(t, NonValueUndefined, testFile.TestCases[0].Result)
	assert.Equal(t, "add(1::i8, 2::i8) = <!UNDEFINED>", testFile.TestCases[0].String())
}

func makeHeader(version, include string) string {
	return fmt.Sprintf("### SUBSTRAIT_SCALAR_TEST: %s\n### SUBSTRAIT_INCLUDE: %s\n\n", version, include)
}

func makeAggregateTestHeader(version, include string) string {
	return fmt.Sprintf("### SUBSTRAIT_AGGREGATE_TEST: %s\n### SUBSTRAIT_INCLUDE: %s\n\n", version, include)
}

func TestParseValidExtensionURN(t *testing.T) {
	urn := "extension:io.substrait:functions_arithmetic"
	header := makeHeader("v1.0", urn)
	file, err := ParseTestCasesFromString(header + "add(1::i32, 2::i32) = 3::i32")
	require.NoError(t, err)
	require.Equal(t, urn, file.Header.IncludedURI)
}

func TestParseInvalidExtensionURN(t *testing.T) {
	header := makeHeader("v1.0", "extension:io.substrait:functions_arithmetic@")
	_, err := ParseTestCasesFromString(header + "add(1::i32, 2::i32) = 3::i32")
	require.ErrorContains(t, err, "token recognition error at: '@'")
}

func TestParseBasicExample(t *testing.T) {
	header := makeHeader("v1.0", "extension:io.substrait:functions_arithmetic")
	tests := `#  'Basic examples without any special cases'
add(120::i8, 5::i8) = 125::i8
add(100::i16, 100::i16) = 200::i16
add(1::i8?, 2::i8?) = 3::i8?

# Overflow examples demonstrating overflow behavior  
add(120::i8, 10::i8) [overflow:ERROR] = <!ERROR>
`

	testStrings := []string{
		"add(120::i8, 5::i8) = 125::i8",
		"add(100::i16, 100::i16) = 200::i16",
		"add(1::i8?, 2::i8?) = 3::i8?",
		"add(120::i8, 10::i8) [overflow:ERROR] = <!ERROR>",
	}
	testFile, err := ParseTestCasesFromString(header + tests)
	require.NoError(t, err)
	assert.Len(t, testFile.TestCases, 4)

	arithURN := "extension:io.substrait:functions_arithmetic"
	ids := []string{"add:i8_i8", "add:i16_i16", "add:i8_i8", "add:i8_i8"}
	argTypes := [][]types.Type{
		{&types.Int8Type{Nullability: types.NullabilityRequired}, &types.Int8Type{Nullability: types.NullabilityRequired}},
		{&types.Int16Type{Nullability: types.NullabilityRequired}, &types.Int16Type{Nullability: types.NullabilityRequired}},
		{&types.Int8Type{Nullability: types.NullabilityNullable}, &types.Int8Type{Nullability: types.NullabilityNullable}},
		{&types.Int8Type{Nullability: types.NullabilityRequired}, &types.Int8Type{Nullability: types.NullabilityRequired}},
	}
	reg, funcRegistry := functions.NewExtensionAndFunctionRegistries(extensions.GetDefaultCollectionWithNoError())
	basicGroupDesc := "'Basic examples without any special cases'"
	overflowGroupDesc := "Overflow examples demonstrating overflow behavior"
	groupDescs := []string{basicGroupDesc, basicGroupDesc, basicGroupDesc, overflowGroupDesc}
	for i, tc := range testFile.TestCases {
		assert.Equal(t, extensions.FunctionID{URN: arithURN, Name: ids[i]}, tc.ID())
		scalarFunc, err1 := tc.GetScalarFunctionInvocation(&reg, funcRegistry)
		require.NoError(t, err1)
		assert.Equal(t, tc.FuncName, scalarFunc.Name())
		require.Equal(t, 2, scalarFunc.NArgs())
		assert.Equal(t, tc.Args[0].Value, scalarFunc.Arg(0))
		assert.Equal(t, tc.Args[1].Value, scalarFunc.Arg(1))
		assert.Equal(t, argTypes[i], tc.GetArgTypes())
		assert.Equal(t, ids[i], tc.CompoundFunctionName())
		assert.Equal(t, groupDescs[i], tc.GroupDesc)
		assert.Equal(t, testStrings[i], tc.String())
	}
}

func TestParseDataTimeExample(t *testing.T) {
	header := makeHeader("v1.0", "extension:io.substrait:functions_datetime")
	tests := `#  timestamp examples using the precision timestamp type 
lt(2016-12-31T13:30:15::pts<6>, 2017-12-31T13:30:15::pts<6>) = true::bool
`
	testFile, err := ParseTestCasesFromString(header + tests)
	require.NoError(t, err)
	require.NotNil(t, testFile)
	assert.Len(t, testFile.TestCases, 1)
	assert.Equal(t, "lt", testFile.TestCases[0].FuncName)

	assert.Equal(t, testFile.TestCases[0].BaseURI, "extension:io.substrait:functions_datetime")
	assert.Equal(t, testFile.TestCases[0].GroupDesc, "timestamp examples using the precision timestamp type")
	assert.Len(t, testFile.TestCases[0].Args, 2)
	tsLiteral, err := literal.NewPrecisionTimestampFromString(types.PrecisionMicroSeconds, "2016-12-31T13:30:15", false)
	require.NoError(t, err)
	assert.Equal(t, tsLiteral, testFile.TestCases[0].Args[0].Value)
	tsLiteral, err = literal.NewPrecisionTimestampFromString(types.PrecisionMicroSeconds, "2017-12-31T13:30:15", false)
	require.NoError(t, err)
	assert.Equal(t, tsLiteral, testFile.TestCases[0].Args[1].Value)
	boolLiteral := literal.NewBool(true, false)
	assert.Equal(t, boolLiteral, resultLiteral(t, testFile.TestCases[0].Result).Value)
	assert.Equal(t, &types.BooleanType{Nullability: types.NullabilityRequired}, resultLiteral(t, testFile.TestCases[0].Result).Type)
	timestampType := &types.PrecisionTimestampType{Nullability: types.NullabilityRequired, Precision: types.PrecisionMicroSeconds}
	assert.Equal(t, timestampType, testFile.TestCases[0].Args[0].Type)
	assert.Equal(t, timestampType, testFile.TestCases[0].Args[1].Type)
	assert.Equal(t, ScalarFuncType, testFile.TestCases[0].FuncType)
}

func TestParseDecimalExample(t *testing.T) {
	header := makeHeader("v1.0", "extension:io.substrait:functions_arithmetic_decimal")
	tests := `# basic
power(8::dec<38,0>, 2::dec<38, 0>) = 64::fp64
power(1.0::dec<38, 5>, -1.0::dec<38, 5>) = 1.0::fp64
power(-1::dec, 0.5::dec<38,1>) [complex_number_result:NAN] = nan::fp64

add(0.5::dec<1, 1>, 0.25::dec<2, 2>) = 0.75::dec<5, 2>
`

	testFile, err := ParseTestCasesFromString(header + tests)
	require.NoError(t, err)
	require.NotNil(t, testFile)
	assert.Len(t, testFile.TestCases, 4)
	assert.Equal(t, "power", testFile.TestCases[0].FuncName)
	assert.Equal(t, "power", testFile.TestCases[1].FuncName)
	assert.Equal(t, "power", testFile.TestCases[2].FuncName)
	dec8Value, _ := literal.NewDecimalFromString("8", false)
	dec2Value, _ := literal.NewDecimalFromString("2", false)
	dec1Value, _ := literal.NewDecimalFromString("1.0", false)
	decMinus1Value, _ := literal.NewDecimalFromString("-1", false)
	decMinus1Point0Value, _ := literal.NewDecimalFromString("-1.0", false)
	decPoint5Value, _ := literal.NewDecimalFromString("0.5", false)
	dec8, _ := dec8Value.(expr.WithTypeLiteral).WithType(&types.DecimalType{Precision: 38, Scale: 0, Nullability: types.NullabilityRequired})
	dec2, _ := dec2Value.(expr.WithTypeLiteral).WithType(&types.DecimalType{Precision: 38, Scale: 0, Nullability: types.NullabilityRequired})
	dec1, _ := dec1Value.(expr.WithTypeLiteral).WithType(&types.DecimalType{Precision: 38, Scale: 5, Nullability: types.NullabilityRequired})
	decMinus1, _ := decMinus1Value.(expr.WithTypeLiteral).WithType(&types.DecimalType{Precision: 38, Scale: 0, Nullability: types.NullabilityRequired})
	decMinus1Point0, _ := decMinus1Point0Value.(expr.WithTypeLiteral).WithType(&types.DecimalType{Precision: 38, Scale: 5, Nullability: types.NullabilityRequired})
	decPoint5, _ := decPoint5Value.(expr.WithTypeLiteral).WithType(&types.DecimalType{Precision: 38, Scale: 1, Nullability: types.NullabilityRequired})
	f6464 := literal.NewFloat64(64, false)
	f641 := literal.NewFloat64(1, false)
	assert.Equal(t, dec8, testFile.TestCases[0].Args[0].Value)
	assert.Equal(t, dec2, testFile.TestCases[0].Args[1].Value)
	assert.Equal(t, f6464, resultLiteral(t, testFile.TestCases[0].Result).Value)
	assert.Equal(t, dec1, testFile.TestCases[1].Args[0].Value)
	assert.Equal(t, decMinus1Point0, testFile.TestCases[1].Args[1].Value)
	assert.Equal(t, f641, resultLiteral(t, testFile.TestCases[1].Result).Value)
	assert.Equal(t, decMinus1, testFile.TestCases[2].Args[0].Value)
	assert.Equal(t, decPoint5, testFile.TestCases[2].Args[1].Value)
	assert.Equal(t, "fp64(NaN)", resultLiteral(t, testFile.TestCases[2].Result).Value.String())

	decPoint25Value, _ := literal.NewDecimalFromString("0.25", false)
	decPoint75Value, _ := literal.NewDecimalFromString("0.75", false)
	decPoint25, _ := decPoint25Value.(expr.WithTypeLiteral).WithType(&types.DecimalType{Precision: 2, Scale: 2, Nullability: types.NullabilityRequired})
	decPoint75, _ := decPoint75Value.(expr.WithTypeLiteral).WithType(&types.DecimalType{Precision: 5, Scale: 2, Nullability: types.NullabilityRequired})
	decPoint5, _ = decPoint5Value.(expr.WithTypeLiteral).WithType(&types.DecimalType{Precision: 1, Scale: 1, Nullability: types.NullabilityRequired})
	assert.Equal(t, decPoint5, testFile.TestCases[3].Args[0].Value)
	assert.Equal(t, decPoint25, testFile.TestCases[3].Args[1].Value)
	assert.Equal(t, decPoint75, resultLiteral(t, testFile.TestCases[3].Result).Value)
}

func TestParseEscapedStringLiterals(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		expected string
	}{
		{name: "empty", text: `''`, expected: ""},
		{name: "backslash", text: `'\\'`, expected: `\`},
		{name: "escaped quote", text: `'\''`, expected: `'`},
		{name: "doubled quotes remain unchanged", text: `'it''s'`, expected: `it''s`},
		{name: "embedded quotes", text: `'it\'s \'quoted\''`, expected: `it's 'quoted'`},
		{name: "trailing backslash", text: `'path\\'`, expected: `path\`},
		{name: "backslash before quote", text: `'\\\''`, expected: `\'`},
		{name: "unicode", text: `'é\\世界'`, expected: `é\世界`},
		{name: "other backslashes", text: `'\d+\s'`, expected: `\d+\s`},
	}
	header := makeHeader("v1.0", "extension:io.substrait:functions_string") + "# escaped strings\n"
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			testFile, err := ParseTestCasesFromString(header + "identity(" + test.text + "::str) = " + test.text + "::str")
			require.NoError(t, err)
			require.Len(t, testFile.TestCases, 1)
			testCase := testFile.TestCases[0]
			assert.Equal(t, literal.NewString(test.expected, false), testCase.Args[0].Value)
			assert.Equal(t, test.text, testCase.Args[0].ValueText)
			assert.Equal(t, literal.NewString(test.expected, false), resultLiteral(t, testCase.Result).Value)
		})
	}
}

func TestParseTestWithVariousTypes(t *testing.T) {
	header := makeHeader("v1.0", "extension:io.substrait:functions_arithmetic_decimal") + "# basic \n"
	tests := []struct {
		testCaseStr string
		expTestStr  string
	}{
		{testCaseStr: "f1(1::i8, 2::i16, 3::i32, 4::i64?) = -7.0::fp32?", expTestStr: "f1(1::i8, 2::i16, 3::i32, 4::i64?) = -7::fp32?"},
		{testCaseStr: "f2(1.0::fp32, 2.0::fp64) = -7.0::fp32", expTestStr: "f2(1::fp32, 2::fp64) = -7::fp32"},
		{testCaseStr: "f3('a'::str, 'b'::string) = 'c'::str", expTestStr: "f3('a'::string, 'b'::string) = 'c'::string"},
		{testCaseStr: "f4(false::bool, true::boolean) = false::bool", expTestStr: "f4(false::boolean, true::boolean) = false::boolean"},
		{testCaseStr: "f5(1::dec, 2::decimal) = 3::dec", expTestStr: "f5(1::decimal<38,0>, 2::decimal<38,0>) = 3::decimal<38,0>"},
		{testCaseStr: "f6(1.1::dec<38,10>, 2.2::dec<38,10>) = 3.3::dec<38,10>", expTestStr: "f6(1.1000000000::decimal<38,10>, 2.2000000000::decimal<38,10>) = 3.3000000000::decimal<38,10>"},
		{testCaseStr: "f7(1.1::dec<38,1>, 2.2::decimal<38,1>) = 3.3::decimal<38,1>", expTestStr: "f7(1.1::decimal<38,1>, 2.2::decimal<38,1>) = 3.3::decimal<38,1>"},
		{testCaseStr: "f8(1991-01-01::date) = 2001-01-01::date"},
		{testCaseStr: "f10(P10Y5M::interval_year, 5::i64) = P15Y5M::interval_year"},
		{testCaseStr: "f10(P10Y5M::iyear, 5::i64) = P15Y5M::iyear", expTestStr: "f10(P10Y5M::interval_year, 5::i64) = P15Y5M::interval_year"},
		{testCaseStr: "f11(P10DT5H6M7S::interval_day, 5::i64) = P10DT10H6M7S::interval_day", expTestStr: "f11(P10DT5H6M7S::interval_day<0>, 5::i64) = P10DT10H6M7S::interval_day<0>"},
		{testCaseStr: "f11(P10DT6M7S::interval_day, 5::i64) = P10DT11M7S::interval_day", expTestStr: "f11(P10DT6M7S::interval_day<0>, 5::i64) = P10DT11M7S::interval_day<0>"},
		{testCaseStr: "or(false::bool, null::bool?) = null::bool?", expTestStr: "or(false::boolean, null::boolean?) = null::boolean?"},
		{testCaseStr: "f12('a'::vchar<9>, 'b'::varchar<4>) = 'c'::varchar<3>", expTestStr: "f12('a'::varchar<9>, 'b'::varchar<4>) = 'c'::varchar<3>"},
		{testCaseStr: "f8(1991-01-01T01:02:03.456::pts<3>, 1991-01-01T00:00:00.000000::pts<6>) = 1991-01-01T22:33:44::pts<0>", expTestStr: "f8(1991-01-01T01:02:03.456::precision_timestamp<3>, 1991-01-01T00:00:00::precision_timestamp<6>) = 1991-01-01T22:33:44::precision_timestamp<0>"},
		{testCaseStr: "f8(1991-01-01T01:02:03.456+05:30::ptstz<3>, 1991-01-01T00:00:00+15:30::ptstz<0>) = 1991-01-01T22:33:44+15:30::ptstz<0>", expTestStr: "f8(1990-12-31T19:32:03.456+00:00::precision_timestamp_tz<3>, 1990-12-31T08:30:00+00:00::precision_timestamp_tz<0>) = 1991-01-01T07:03:44+00:00::precision_timestamp_tz<0>"},
		//{"f12(P10DT6M7.2000S::iday<4>, 5::i64) = P10DT11M7.2000S::iday<4>"},  // TODO enable after fixing the grammar
		{testCaseStr: "f12(P10DT6M7S::interval_day, 5::i64) = P10DT11M7S::interval_day", expTestStr: "f12(P10DT6M7S::interval_day<0>, 5::i64) = P10DT11M7S::interval_day<0>"},
		{testCaseStr: "concat('abcd'::varchar<9>, Null::str?) [null_handling:ACCEPT_NULLS] = Null::str?", expTestStr: "concat('abcd'::varchar<9>, null::string?) [null_handling:ACCEPT_NULLS] = null::string?"},
		{testCaseStr: "concat('abcd'::varchar<9>, null::string?) [null_handling:ACCEPT_NULLS] = null::string?", expTestStr: "concat('abcd'::varchar<9>, null::string?) [null_handling:ACCEPT_NULLS] = null::string?"},
		{testCaseStr: "concat('abcd'::varchar<9>, null::varchar?<9>) [null_handling:ACCEPT_NULLS] = null::varchar?<9>"},
		{testCaseStr: "concat('abcd'::vchar<9>, 'ef'::varchar<9>) = 'abcdef'::vchar<9>", expTestStr: "concat('abcd'::varchar<9>, 'ef'::varchar<9>) = 'abcdef'::varchar<9>"},
		{testCaseStr: "concat('abcd'::fchar<9>, 'ef'::fixedchar<9>) = 'abcdef'::fchar<9>", expTestStr: "concat('abcd'::fixedchar<9>, 'ef'::fixedchar<9>) = 'abcdef'::fixedchar<9>"},
		{testCaseStr: "concat('abcd'::vchar<9>, Null::varchar?<9>) = Null::vchar?<9>", expTestStr: "concat('abcd'::varchar<9>, null::varchar?<9>) = null::varchar?<9>"},
		{testCaseStr: "concat('abcd'::vchar<9>, Null::fixedchar?<9>) = Null::fchar?<9>", expTestStr: "concat('abcd'::varchar<9>, null::fixedchar?<9>) = null::fixedchar?<9>"},
		{testCaseStr: "concat('abcd'::fbin<9>, Null::fixedbinary?<9>) = Null::fbin?<9>", expTestStr: "concat('0x61626364'::fixedbinary<9>, null::fixedbinary?<9>) = null::fixedbinary?<9>"},
		{testCaseStr: "extract(YEAR::enum, 2016-12-31T13:30:15::pts<0>) = 2016::i64", expTestStr: "extract(YEAR::enum, 2016-12-31T13:30:15::precision_timestamp<0>) = 2016::i64"},
		{testCaseStr: "f35(1991-01-01T01:02:03.456::pts<3>) = 1991-01-01T01:02:30.123123::precision_timestamp<3>", expTestStr: "f35(1991-01-01T01:02:03.456::precision_timestamp<3>) = 1991-01-01T01:02:30.123::precision_timestamp<3>"},
		{testCaseStr: "f36(1991-01-01T01:02:03.456::pts<3>, 1991-01-01T01:02:30.123123::precision_timestamp<3>) = 123456::i64", expTestStr: "f36(1991-01-01T01:02:03.456::precision_timestamp<3>, 1991-01-01T01:02:30.123::precision_timestamp<3>) = 123456::i64"},
		{testCaseStr: "f37(1991-01-01T01:02:03.123456::pts<6>, 1991-01-01T04:05:06.456::precision_timestamp<6>) = 123456::i64", expTestStr: "f37(1991-01-01T01:02:03.123456::precision_timestamp<6>, 1991-01-01T04:05:06.456::precision_timestamp<6>) = 123456::i64"},
		{testCaseStr: "f38(1991-01-01T01:02:03.456+05:30::ptstz<3>) = 1991-01-01T00:00:00+15:30::precision_timestamp_tz<3>", expTestStr: "f38(1990-12-31T19:32:03.456+00:00::precision_timestamp_tz<3>) = 1990-12-31T08:30:00+00:00::precision_timestamp_tz<3>"},
		{testCaseStr: "f39(1991-01-01T01:02:03.123456+05:30::ptstz<6>) = 1991-01-01T00:00:00+15:30::precision_timestamp_tz<6>", expTestStr: "f39(1990-12-31T19:32:03.123456+00:00::precision_timestamp_tz<6>) = 1990-12-31T08:30:00+00:00::precision_timestamp_tz<6>"},
	}
	for _, test := range tests {
		t.Run(test.testCaseStr, func(t *testing.T) {
			testFile, err := ParseTestCasesFromString(header + test.testCaseStr)
			require.NoError(t, err)
			require.NotNil(t, testFile)
			assert.Len(t, testFile.TestCases, 1)
			if test.expTestStr != "" {
				assert.Equal(t, test.expTestStr, testFile.TestCases[0].String())
			} else {
				assert.Equal(t, test.testCaseStr, testFile.TestCases[0].String())
			}
			for _, arg := range testFile.TestCases[0].Args {
				assert.NotNil(t, arg.Value)
				switch v := arg.Value.(type) {
				case expr.Literal:
					checkNullability(t, v, arg.Type)
				case types.Enum:
					assert.Equal(t, types.CommonEnumType, arg.Type)
				default:
					t.Errorf("unexpected arg value type %T", v)
				}
			}
			resultLit, ok := resultLiteral(t, testFile.TestCases[0].Result).Value.(expr.Literal)
			require.True(t, ok, "result should be a literal, got %T", resultLiteral(t, testFile.TestCases[0].Result).Value)
			checkNullability(t, resultLit, resultLiteral(t, testFile.TestCases[0].Result).Type)
		})
	}
}

func TestParseUnsupportedNullType(t *testing.T) {
	header := makeHeader("v1.0", "extension:io.substrait:functions_comparison")
	for _, input := range []string{
		"is_null(null::struct?<i32>) = true::bool",
		"identity(null::i32?) = null::struct?<i32>",
	} {
		t.Run(input, func(t *testing.T) {
			_, err := ParseTestCasesFromString(header + input)
			require.ErrorContains(t, err, "null literal type struct?<i32> is not implemented")
			require.NotContains(t, err.Error(), "panic")
		})
	}
}

func TestParseNullableIntegerNull(t *testing.T) {
	header := makeHeader("v1.0", "extension:io.substrait:functions_comparison")
	file, err := ParseTestCasesFromString(header + "is_null(null::i32?) = true::bool")
	require.NoError(t, err)
	expected := expr.NewNullLiteral(&types.Int32Type{Nullability: types.NullabilityNullable})
	require.Equal(t, expected, file.TestCases[0].Args[0].Value)
}

func checkNullability(t *testing.T, lit expr.Literal, argType types.Type) {
	if _, ok := lit.(*expr.NullLiteral); !ok {
		assert.Equal(t, lit.GetType().GetNullability(), argType.GetNullability())
	} else {
		assert.Equal(t, types.NullabilityNullable, argType.GetNullability())
	}
	assert.Equal(t, argType, lit.GetType())
}

func TestParseStringTestCases(t *testing.T) {
	header := makeHeader("v1.0", "extension:io.substrait:functions_arithmetic_decimal")
	tests := `# basic
concat('abc'::str, 'def'::str) = 'abcdef'::str
regexp_string_split('HHHelloooo'::str, 'Hel+'::str) = ['HH', 'oooo']::List<str>
octet_length('à'::str) = 2::i64
octet_length('😄'::str) = 4::i64
starts_with('abcd'::str, 'AB'::str) [case_sensitivity:CASE_INSENSITIVE] = true::bool`

	testFile, err := ParseTestCasesFromString(header + tests)
	require.NoError(t, err)
	require.NotNil(t, testFile)
	assert.Len(t, testFile.TestCases, 5)
	assert.Equal(t, "concat", testFile.TestCases[0].FuncName)
	assert.Equal(t, "regexp_string_split", testFile.TestCases[1].FuncName)
	assert.Equal(t, "octet_length", testFile.TestCases[2].FuncName)
	assert.Equal(t, "octet_length", testFile.TestCases[3].FuncName)

	strAbc := literal.NewString("abc", false)
	strDef := literal.NewString("def", false)
	strRes := literal.NewString("abcdef", false)
	assert.Equal(t, strAbc, testFile.TestCases[0].Args[0].Value)
	assert.Equal(t, strDef, testFile.TestCases[0].Args[1].Value)
	assert.Equal(t, strRes, resultLiteral(t, testFile.TestCases[0].Result).Value)

	strArg1 := literal.NewString("HHHelloooo", false)
	strArg2 := literal.NewString("Hel+", false)
	//listStr := &types.ListType{Type: &types.StringType{}}
	assert.Equal(t, strArg1, testFile.TestCases[1].Args[0].Value)
	assert.Equal(t, strArg2, testFile.TestCases[1].Args[1].Value)
	strRes1 := literal.NewString("HH", false)
	strRes2 := literal.NewString("oooo", false)
	result, _ := literal.NewList([]expr.Literal{strRes1, strRes2}, false)
	assert.Equal(t, result, resultLiteral(t, testFile.TestCases[1].Result).Value)

	str1 := literal.NewString("à", false)
	i642 := literal.NewInt64(2, false)
	assert.Equal(t, str1, testFile.TestCases[2].Args[0].Value)
	assert.Equal(t, i642, resultLiteral(t, testFile.TestCases[2].Result).Value)

	str2 := literal.NewString("😄", false)
	i644 := literal.NewInt64(4, false)
	assert.Equal(t, str2, testFile.TestCases[3].Args[0].Value)
	assert.Equal(t, i644, resultLiteral(t, testFile.TestCases[3].Result).Value)

}

func TestParseStringWithIntList(t *testing.T) {
	header := makeHeader("v1.0", "extension:io.substrait:functions_arithmetic_decimal")
	tests := `# basic
some_func('abc'::str, 'def'::str) = [1, 2, 3, 4, 5, 6]::List<i8>`

	testFile, err := ParseTestCasesFromString(header + tests)
	require.NoError(t, err)
	require.NotNil(t, testFile)
	assert.Len(t, testFile.TestCases, 1)

	assert.Equal(t, "some_func", testFile.TestCases[0].FuncName)
	strAbc := literal.NewString("abc", false)
	strDef := literal.NewString("def", false)
	assert.Equal(t, strAbc, testFile.TestCases[0].Args[0].Value)
	assert.Equal(t, strDef, testFile.TestCases[0].Args[1].Value)
	i8List := &types.ListType{Type: &types.Int8Type{Nullability: types.NullabilityRequired}, Nullability: types.NullabilityRequired}
	list, _ := literal.NewList([]expr.Literal{
		literal.NewInt8(1, false), literal.NewInt8(2, false), literal.NewInt8(3, false),
		literal.NewInt8(4, false), literal.NewInt8(5, false), literal.NewInt8(6, false),
	}, false)
	assert.Equal(t, list, resultLiteral(t, testFile.TestCases[0].Result).Value)
	assert.Equal(t, i8List, resultLiteral(t, testFile.TestCases[0].Result).Type)
}

func TestParseNestedListLiteral(t *testing.T) {
	header := makeHeader("v1.0", "extension:io.substrait:functions_list")
	tests := `# basic
some_func([[1, null, 2], [3, 4]]::list<list<i32?>>) = true::bool
`
	testFile, err := ParseTestCasesFromString(header + tests)
	require.NoError(t, err)

	expectedType := &types.ListType{
		Type: &types.ListType{
			Type:        &types.Int32Type{Nullability: types.NullabilityNullable},
			Nullability: types.NullabilityRequired,
		},
		Nullability: types.NullabilityRequired,
	}
	assert.Equal(t, expectedType, testFile.TestCases[0].Args[0].Type)

	inner1, _ := literal.NewList([]expr.Literal{
		literal.NewInt32(1, true),
		expr.NewNullLiteral(&types.Int32Type{Nullability: types.NullabilityNullable}),
		literal.NewInt32(2, true),
	}, false)
	inner2, _ := literal.NewList([]expr.Literal{
		literal.NewInt32(3, true),
		literal.NewInt32(4, true),
	}, false)
	expected, _ := literal.NewList([]expr.Literal{inner1, inner2}, false)
	assert.Equal(t, expected, testFile.TestCases[0].Args[0].Value)
}

func TestParseNullablePrimitiveListLiterals(t *testing.T) {
	header := makeHeader("v1.0", "extension:io.substrait:functions_list")
	tests := `# nullable primitive lists
some_func([true, null]::list<bool?>) = true::bool
some_func(['a', null]::list<string?>) = true::bool
some_func(['a', null]::list<binary?>) = true::bool
some_func([1991-01-01, null]::list<date?>) = true::bool
some_func([13:01:01.234, null]::list<pt?<3>>) = true::bool
some_func([1991-01-01T01:02:03.456, null]::list<pts?<3>>) = true::bool
some_func([1991-01-01T01:02:03.456+00:00, null]::list<ptstz?<3>>) = true::bool
some_func([P10Y5M, null]::list<interval_year?>) = true::bool
some_func([P10DT5H6M7S, null]::list<interval_day?>) = true::bool
`

	testFile, err := ParseTestCasesFromString(header + tests)
	require.NoError(t, err)
	assert.Len(t, testFile.TestCases, 9)
}

func TestParseTriplyNestedListLiteral(t *testing.T) {
	header := makeHeader("v1.0", "extension:io.substrait:functions_list")
	tests := `# basic
some_func([[[1, 2], [3]], [[4]]]::list<list<list<i32>>>) = true::bool
`
	testFile, err := ParseTestCasesFromString(header + tests)
	require.NoError(t, err)

	i32Type := &types.Int32Type{Nullability: types.NullabilityRequired}
	expectedType := &types.ListType{
		Type: &types.ListType{
			Type:        &types.ListType{Type: i32Type, Nullability: types.NullabilityRequired},
			Nullability: types.NullabilityRequired,
		},
		Nullability: types.NullabilityRequired,
	}
	assert.Equal(t, expectedType, testFile.TestCases[0].Args[0].Type)

	leaf1, _ := literal.NewList([]expr.Literal{literal.NewInt32(1, false), literal.NewInt32(2, false)}, false)
	leaf2, _ := literal.NewList([]expr.Literal{literal.NewInt32(3, false)}, false)
	leaf3, _ := literal.NewList([]expr.Literal{literal.NewInt32(4, false)}, false)
	mid1, _ := literal.NewList([]expr.Literal{leaf1, leaf2}, false)
	mid2, _ := literal.NewList([]expr.Literal{leaf3}, false)
	expected, _ := literal.NewList([]expr.Literal{mid1, mid2}, false)
	assert.Equal(t, expected, testFile.TestCases[0].Args[0].Value)
}

func TestParseEmptyListArg(t *testing.T) {
	header := makeHeader("v1.0", "extension:io.substrait:functions_list")
	tests := `# basic
some_func([]::list<i32>) = true::bool
`
	testFile, err := ParseTestCasesFromString(header + tests)
	require.NoError(t, err)

	expectedType := &types.ListType{
		Type:        &types.Int32Type{Nullability: types.NullabilityRequired},
		Nullability: types.NullabilityRequired,
	}
	assert.Equal(t, expectedType, testFile.TestCases[0].Args[0].Type)
	assert.Equal(t, expr.NewEmptyListLiteral(&types.Int32Type{Nullability: types.NullabilityRequired}, false), testFile.TestCases[0].Args[0].Value)
}

func TestScalarOptions(t *testing.T) {
	header := makeHeader("v1.0", "extension:io.substrait:functions_string")
	tests := `# stuff
contains('abba'::str, 'AB'::str) [case_sensitivity:CASE_INSENSITIVE] = true::bool`

	testFile, err := ParseTestCasesFromString(header + tests)
	require.NoError(t, err)
	require.NotNil(t, testFile)
	assert.Len(t, testFile.TestCases, 1)
	assert.Len(t, testFile.TestCases[0].Options, 1)
	assert.Equal(t, "CASE_INSENSITIVE", testFile.TestCases[0].Options["case_sensitivity"])
}

func TestMultipleScalarOptions(t *testing.T) {
	header := makeHeader("v1.0", "extension:io.substrait:functions_arithmetic")
	tests := `# stuff
add(2::fp64, 2::fp64) [overflow:ERROR, rounding:TIE_TO_EVEN] = 4::fp64`

	testFile, err := ParseTestCasesFromString(header + tests)
	require.NoError(t, err)
	require.NotNil(t, testFile)
	assert.Len(t, testFile.TestCases, 1)
	assert.Len(t, testFile.TestCases[0].Options, 2)
	assert.Equal(t, "ERROR", testFile.TestCases[0].Options["overflow"])
	assert.Equal(t, "TIE_TO_EVEN", testFile.TestCases[0].Options["rounding"])
}

func TestParseAggregateFunc(t *testing.T) {
	header := makeAggregateTestHeader("v1.0", "extension:io.substrait:functions_arithmetic")
	tests := `# basic
avg((1,2,3)::fp32) = 2::fp64
avg((1,2,3, NULL)::fp32?) = 2::fp64?
sum((9223372036854775806, 1, 1, 1, 1, 10000000000)::i64) [overflow:ERROR] = <!ERROR>`

	reg, funcRegistry := functions.NewExtensionAndFunctionRegistries(extensions.GetDefaultCollectionWithNoError())
	arithUrn := "extension:io.substrait:functions_arithmetic"
	testFile, err := ParseTestCasesFromString(header + tests)
	require.NoError(t, err)
	require.NotNil(t, testFile)
	assert.Len(t, testFile.TestCases, 3)
	assert.Equal(t, "avg", testFile.TestCases[0].FuncName)
	tc := testFile.TestCases[0]
	assert.Equal(t, testFile.TestCases[0].GroupDesc, "basic")
	assert.Equal(t, testFile.TestCases[0].BaseURI, "extension:io.substrait:functions_arithmetic")
	assert.Len(t, testFile.TestCases[0].Args, 0)
	assert.Len(t, testFile.TestCases[0].AggregateArgs, 1)
	assert.Equal(t, "fp32", testFile.TestCases[0].AggregateArgs[0].ColumnType.String())
	listType := &types.ListType{
		Type:        &types.Float32Type{Nullability: types.NullabilityRequired},
		Nullability: types.NullabilityRequired,
	}

	testStrings := []string{
		"avg((1, 2, 3)::fp32) = 2::fp64",
		"avg((1, 2, 3, NULL)::fp32?) = 2::fp64?",
		"sum((9223372036854775806, 1, 1, 1, 1, 10000000000)::i64) [overflow:ERROR] = <!ERROR>",
	}
	assert.Equal(t, newFloat32List(1, 2, 3), tc.AggregateArgs[0].Argument.Value)
	lit, ok := tc.AggregateArgs[0].Argument.Value.(expr.Literal)
	require.True(t, ok, "aggregate arg should be a literal, got %T", tc.AggregateArgs[0].Argument.Value)
	assert.Equal(t, listType, lit.GetType())
	nullableLit, ok := testFile.TestCases[1].AggregateArgs[0].Argument.Value.(expr.Literal)
	require.True(t, ok, "aggregate arg should be a literal, got %T", testFile.TestCases[1].AggregateArgs[0].Argument.Value)
	assert.Equal(t, &types.ListType{
		Type:        &types.Float32Type{Nullability: types.NullabilityNullable},
		Nullability: types.NullabilityRequired,
	}, nullableLit.GetType())
	assert.Equal(t, "fp64", resultLiteral(t, tc.Result).Type.String())
	assert.Equal(t, literal.NewFloat64(2, false), resultLiteral(t, tc.Result).Value)
	assert.Equal(t, AggregateFuncType, tc.FuncType)
	_, err = tc.GetScalarFunctionInvocation(nil, nil)
	require.Error(t, err)
	assert.Equal(t, extensions.FunctionID{URN: arithUrn, Name: "avg:fp32"}, tc.ID())
	assert.Equal(t, "avg:fp32", tc.CompoundFunctionName())
	aggregateFunc, err1 := tc.GetAggregateFunctionInvocation(&reg, funcRegistry)
	require.NoError(t, err1)
	assert.Equal(t, tc.FuncName, aggregateFunc.Name())
	require.Equal(t, 1, aggregateFunc.NArgs())
	aggArg, ok := aggregateFunc.Arg(0).(*expr.FieldReference)
	require.True(t, ok)
	assert.Equal(t, &types.Float32Type{Nullability: types.NullabilityRequired}, aggArg.GetType())
	assert.Equal(t, ".field(0) => fp32", aggArg.String())
	assert.Equal(t, []types.Type{&types.Float32Type{Nullability: types.NullabilityRequired}}, tc.GetArgTypes())
	assert.Equal(t, testStrings[0], tc.String())

	tc = testFile.TestCases[1]
	aggregateFunc, err1 = tc.GetAggregateFunctionInvocation(&reg, funcRegistry)
	require.NoError(t, err1)
	aggArg, ok = aggregateFunc.Arg(0).(*expr.FieldReference)
	require.True(t, ok)
	assert.Equal(t, tc.FuncName, aggregateFunc.Name())
	require.Equal(t, 1, aggregateFunc.NArgs())
	assert.Equal(t, &types.Float32Type{Nullability: types.NullabilityNullable}, aggArg.GetType())
	assert.Equal(t, []types.Type{&types.Float32Type{Nullability: types.NullabilityNullable}}, tc.GetArgTypes())
	assert.Equal(t, resultLiteral(t, tc.Result).Type, &types.Float64Type{Nullability: types.NullabilityNullable})
	argValues := newFloat32Values(true, 1, 2, 3)
	argValues = append(argValues, &expr.NullLiteral{Type: &types.Float32Type{Nullability: types.NullabilityNullable}})
	argList, _ := literal.NewList(argValues, false)
	assert.Equal(t, argList, tc.AggregateArgs[0].Argument.Value)

	tc = testFile.TestCases[2]
	assert.Equal(t, "sum", tc.FuncName)
	assert.Equal(t, testFile.TestCases[1].GroupDesc, "basic")
	assert.Equal(t, testFile.TestCases[1].BaseURI, "extension:io.substrait:functions_arithmetic")
	assert.Len(t, testFile.TestCases[1].Args, 0)
	assert.Len(t, testFile.TestCases[1].AggregateArgs, 1)
	assert.Equal(t, AggregateFuncType, tc.FuncType)
	assert.Equal(t, "i64", tc.AggregateArgs[0].ColumnType.String())
	assert.Equal(t, newInt64List(9223372036854775806, 1, 1, 1, 1, 10000000000), tc.AggregateArgs[0].Argument.Value)
	assert.Equal(t, "ERROR", tc.Options["overflow"])
	assert.Equal(t, testStrings[2], tc.String())

	_, err = tc.GetScalarFunctionInvocation(nil, nil)
	require.Error(t, err)
	assert.Equal(t, extensions.FunctionID{URN: arithUrn, Name: "sum:i64"}, tc.ID())
	assert.Equal(t, "sum:i64", tc.CompoundFunctionName())
	aggregateFunc, err1 = tc.GetAggregateFunctionInvocation(&reg, funcRegistry)
	require.NoError(t, err1)
	assert.Equal(t, tc.FuncName, aggregateFunc.Name())
	require.Equal(t, 1, aggregateFunc.NArgs())
	aggArg, ok = aggregateFunc.Arg(0).(*expr.FieldReference)
	require.True(t, ok)
	assert.Equal(t, &types.Int64Type{Nullability: types.NullabilityRequired}, aggArg.GetType())
	assert.Equal(t, ".field(0) => i64", aggArg.String())
	assert.Equal(t, []types.Type{&types.Int64Type{Nullability: types.NullabilityRequired}}, tc.GetArgTypes())
}

func TestParseAggregateFuncDecimalPrecision(t *testing.T) {
	header := makeAggregateTestHeader("v1.0", "extension:io.substrait:functions_arithmetic_decimal")
	tests := `# basic
max((20, -3, 1, -10, 0, 5)::dec<2, 0>) = 20::dec<2, 0>`

	testFile, err := ParseTestCasesFromString(header + tests)
	require.NoError(t, err)
	require.Len(t, testFile.TestCases, 1)

	tc := testFile.TestCases[0]
	require.Len(t, tc.AggregateArgs, 1)

	listLiteral, ok := tc.AggregateArgs[0].Argument.Value.(*expr.NestedLiteral[expr.ListLiteralValue])
	require.True(t, ok)

	dec2x0 := &types.DecimalType{Precision: 2, Scale: 0, Nullability: types.NullabilityRequired}
	for i, elem := range listLiteral.Value {
		assert.Equal(t, dec2x0, elem.GetType(), "element %d has wrong type", i)
	}
}

func newInt64List(values ...int64) interface{} {
	list, _ := literal.NewList(newInt64Values(values...), false)
	return list
}

func newInt64Values(values ...int64) []expr.Literal {
	literals := make([]expr.Literal, len(values))
	for i, v := range values {
		literals[i] = literal.NewInt64(v, false)
	}
	return literals
}

func newFloat32List(values ...float32) expr.Literal {
	list, _ := literal.NewList(newFloat32Values(false, values...), false)
	return list
}

func newFloat32Values(nullable bool, values ...float32) []expr.Literal {
	literals := make([]expr.Literal, len(values))
	for i, v := range values {
		literals[i] = literal.NewFloat32(v, nullable)
	}
	return literals
}

func TestParseAggregateFuncCompact(t *testing.T) {
	header := makeAggregateTestHeader("v1.0", "extension:io.substrait:functions_arithmetic")
	tests := `# basic
((20, 20), (-3, -3), (1, 1), (10,10), (5,5)) corr(col0::fp32, col1::fp32) = 1::fp64
((20, 20), (-3, -3), (1, 1), (10,10), (5,5)) corr(col0::fp32, col1::fp32?) = 1::fp64?
`

	testString := "((20, 20), (-3, -3), (1, 1), (10, 10), (5, 5)) corr(col0::fp32, col1::fp32) = 1::fp64"
	testFile, err := ParseTestCasesFromString(header + tests)
	require.NoError(t, err)
	require.NotNil(t, testFile)
	assert.Len(t, testFile.TestCases, 2)
	tc := testFile.TestCases[0]
	assert.Equal(t, "corr", tc.FuncName)
	assert.Equal(t, tc.GroupDesc, "basic")
	assert.Equal(t, tc.BaseURI, "extension:io.substrait:functions_arithmetic")
	assert.Len(t, tc.Args, 0)
	assert.Len(t, tc.AggregateArgs, 2)
	assert.Equal(t, newFloat32Values(false, 20, -3, 1, 10, 5), tc.Columns[0])
	assert.Equal(t, newFloat32Values(false, 20, -3, 1, 10, 5), tc.Columns[1])
	f32Type := &types.Float32Type{Nullability: types.NullabilityRequired}
	args := []*AggregateArgument{
		createAggregateArg(t, "", "col0", f32Type),
		createAggregateArg(t, "", "col1", f32Type),
	}
	assert.Equal(t, args, tc.AggregateArgs)
	assert.Equal(t, "fp64", resultLiteral(t, tc.Result).Type.String())
	assert.Equal(t, literal.NewFloat64(1, false), resultLiteral(t, tc.Result).Value)
	assert.Equal(t, testString, tc.String())

	tc = testFile.TestCases[1]
	args[1] = createAggregateArg(t, "", "col1", f32Type.WithNullability(types.NullabilityNullable))
	assert.Equal(t, args, tc.AggregateArgs)
	assert.Equal(t, "fp64?", resultLiteral(t, tc.Result).Type.String())
}

func createAggregateArg(t *testing.T, tableName, columnName string, columnType types.Type) *AggregateArgument {
	arg, err := newAggregateArgument(tableName, columnName, columnType)
	require.NoError(t, err)
	return arg
}

func TestParseAggregateFuncWithMultipleArgs(t *testing.T) {
	header := makeAggregateTestHeader("v1.0", "extension:io.substrait:functions_arithmetic")
	tests := `#  basic 
DEFINE t1(fp32, fp32) = ((20, 20), (-3, -3), (1, 1), (10,10), (5,5.5))
corr(t1.col0, t1.col1) = 1::fp64
DEFINE t1(i64, fp32) = ((20, 20), (-3, -3), (1, 1), (10,10), (5,5.5))
corr(t1.col1, t1.col0) = 1::fp64
`

	testStrings := []string{
		"((20, 20), (-3, -3), (1, 1), (10, 10), (5, 5.5)) corr(col0::fp32, col1::fp32) = 1::fp64",
		"((20, 20), (-3, -3), (1, 1), (10, 10), (5, 5.5)) corr(col1::fp32, col0::i64) = 1::fp64",
	}
	testFile, err := ParseTestCasesFromString(header + tests)
	require.NoError(t, err)
	require.NotNil(t, testFile)
	assert.Len(t, testFile.TestCases, 2)
	assert.Equal(t, "corr", testFile.TestCases[0].FuncName)
	assert.Equal(t, testFile.TestCases[0].GroupDesc, "basic")
	assert.Equal(t, testFile.TestCases[0].BaseURI, "extension:io.substrait:functions_arithmetic")
	assert.Len(t, testFile.TestCases[0].Args, 0)
	assert.Len(t, testFile.TestCases[0].AggregateArgs, 2)
	assert.Equal(t, newFloat32Values(false, 20, -3, 1, 10, 5), testFile.TestCases[0].Columns[0])
	assert.Equal(t, newFloat32Values(false, 20, -3, 1, 10, 5.5), testFile.TestCases[0].Columns[1])
	assert.Equal(t, "col0", testFile.TestCases[0].AggregateArgs[0].ColumnName)
	assert.Equal(t, "col1", testFile.TestCases[0].AggregateArgs[1].ColumnName)
	assert.Equal(t, testStrings[0], testFile.TestCases[0].String())

	assert.Equal(t, "corr", testFile.TestCases[1].FuncName)
	assert.Equal(t, testFile.TestCases[1].GroupDesc, "basic")
	assert.Equal(t, testFile.TestCases[1].BaseURI, "extension:io.substrait:functions_arithmetic")
	assert.Len(t, testFile.TestCases[1].Args, 0)
	assert.Len(t, testFile.TestCases[1].AggregateArgs, 2)
	assert.Equal(t, newInt64Values(20, -3, 1, 10, 5), testFile.TestCases[1].Columns[0])
	assert.Equal(t, newFloat32Values(false, 20, -3, 1, 10, 5.5), testFile.TestCases[1].Columns[1])
	assert.Equal(t, "col1", testFile.TestCases[1].AggregateArgs[0].ColumnName)
	assert.Equal(t, "col0", testFile.TestCases[1].AggregateArgs[1].ColumnName)
	assert.Equal(t, testStrings[1], testFile.TestCases[1].String())
}

func TestParseAggregateFuncWithVariousTypes(t *testing.T) {
	header := makeAggregateTestHeader("v1.0", "extension:io.substrait:functions_arithmetic")
	header += "# basic\n"

	tests := []struct {
		testCaseStr string
	}{
		{"avg((1,2,3)::i8) = 2::fp64"},
	}
	for _, test := range tests {
		t.Run(test.testCaseStr, func(t *testing.T) {
			testFile, err := ParseTestCasesFromString(header + test.testCaseStr)
			require.NoError(t, err)
			require.NotNil(t, testFile)
			assert.Len(t, testFile.TestCases, 1)
		})
	}
}

func TestParseAggregateFuncAllFormats(t *testing.T) {
	header := makeAggregateTestHeader("v1.0", "extension:io.substrait:functions_arithmetic")
	header += "# basic\n"

	tests := []struct {
		testCaseStr string
		wantData    [][]expr.Literal
	}{
		{"avg((1,2,3)::i64) = 2::fp64", [][]expr.Literal{newInt64Values(1, 2, 3)}},
		{"((1), (2), (3)) avg(col0::i64) = 2::fp64", [][]expr.Literal{newInt64Values(1, 2, 3)}},
		{"DEFINE t1(i64) = ((1), (2), (3))\navg(t1.col0) = 2::fp64", [][]expr.Literal{newInt64Values(1, 2, 3)}},

		// tests with empty input data
		{"avg(()::i64) = 2::fp64", [][]expr.Literal{{}}},
		{"DEFINE t1(i64) = ()\navg(t1.col0) = 2::fp64", [][]expr.Literal{{}}},

		//tests with multiple columns
		{"((20, 20), (-3, -3), (1, 1), (10,10), (5,5)) corr(col0::fp32, col1::fp32?) = 1::fp64?", [][]expr.Literal{newFloat32Values(false, 20, -3, 1, 10, 5), newFloat32Values(true, 20, -3, 1, 10, 5)}},
		{"DEFINE t1(fp32, fp32?) = ((20, 20), (-3, -3), (1, 1), (10,10), (5,5))\ncorr(t1.col0, t1.col1) = 1::fp64?", [][]expr.Literal{newFloat32Values(false, 20, -3, 1, 10, 5), newFloat32Values(true, 20, -3, 1, 10, 5)}},
	}
	for _, test := range tests {
		t.Run(test.testCaseStr, func(t *testing.T) {
			testFile, err := ParseTestCasesFromString(header + test.testCaseStr)
			require.NoError(t, err)
			require.NotNil(t, testFile)
			assert.Len(t, testFile.TestCases, 1)
			tc := testFile.TestCases[0]
			assert.Contains(t, test.testCaseStr, tc.FuncName)
			assert.Equal(t, tc.GroupDesc, "basic")
			assert.Equal(t, tc.BaseURI, "extension:io.substrait:functions_arithmetic")
			assert.Len(t, tc.Args, 0)

			// check that the types are correct
			argTypes := tc.GetArgTypes()
			assert.Len(t, argTypes, len(test.wantData))
			if len(test.wantData[0]) > 0 {
				for i, argType := range argTypes {
					assert.Equal(t, argType, test.wantData[i][0].GetType())
				}
			} else {
				// check that the type is correct for empty input data
				assert.Equal(t, &types.Int64Type{Nullability: types.NullabilityRequired}, argTypes[0])
			}

			assert.Equal(t, AggregateFuncType, tc.FuncType)
			_, err = tc.GetScalarFunctionInvocation(nil, nil)
			require.Error(t, err)

			reg := expr.NewEmptyExtensionRegistry(extensions.GetDefaultCollectionWithNoError())
			testGetFunctionInvocation(t, tc, &reg, nil)
			data, err := tc.GetAggregateColumnsData()
			require.NoError(t, err)

			// check that the data is correct
			assert.Len(t, data, len(test.wantData))
			assert.Equal(t, test.wantData, data)
		})
	}
}

func TestBadInputsToGetAggregateColumnsData(t *testing.T) {
	tests := []struct {
		name          string
		testCase      *TestCase
		expectedError error
	}{
		{
			name:          "invalid function type",
			testCase:      &TestCase{FuncType: ScalarFuncType},
			expectedError: fmt.Errorf("expected function type %v, but got %v", AggregateFuncType, ScalarFuncType),
		},
		{
			name: "invalid argument type",
			testCase: &TestCase{
				FuncType:      AggregateFuncType,
				AggregateArgs: []*AggregateArgument{{Argument: &CaseLiteral{Value: expr.NewNullLiteral(&types.Float32Type{})}}},
			},
			expectedError: fmt.Errorf("column 0: expected NestedLiteral[ListLiteralValue], but got %T", expr.NewNullLiteral(&types.Float32Type{})),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.testCase.GetAggregateColumnsData()
			assert.Error(t, err)
			assert.Equal(t, tt.expectedError.Error(), err.Error())
		})
	}
}

func TestParseAggregateFuncWithMixedArgs(t *testing.T) {
	header := makeAggregateTestHeader("v1.0", "extension:io.substrait:functions_arithmetic")
	tests := `# basic
((20), (-3), (1), (10)) LIST_AGG(col0::fp32, ','::string) = 1::fp64
DEFINE t1(fp32) = ((20), (-3), (1), (10))
LIST_AGG(t1.col0, ','::string) = 1::fp64
`

	testString := "((20), (-3), (1), (10)) LIST_AGG(col0::fp32, ','::string) = 1::fp64"
	testFile, err := ParseTestCasesFromString(header + tests)
	require.NoError(t, err)
	require.NotNil(t, testFile)
	assert.Len(t, testFile.TestCases, 2)
	expectedArgTypes := []types.Type{&types.Float32Type{Nullability: types.NullabilityRequired}, &types.StringType{Nullability: types.NullabilityRequired}}
	for i, tc := range testFile.TestCases {
		assert.Equal(t, AggregateFuncType, tc.FuncType)
		assert.Equal(t, expectedArgTypes, tc.GetArgTypes(), "unexpected arg types in test case %d", i)
		assert.Equal(t, "LIST_AGG:fp32_str", tc.ID().Name)
		assert.Equal(t, testString, tc.String(), "unexpected string in test case %d", i)
	}

	header = makeAggregateTestHeader("v1.0", "extension:io.substrait:functions_string")
	tests = `# basic
(('ant'), ('bat'), ('cat')) string_agg(col0::str, ','::str) = 'ant,bat,cat'::str
`
	testFile, err = ParseTestCasesFromString(header + tests)
	require.NoError(t, err)
	require.NotNil(t, testFile)
	assert.Len(t, testFile.TestCases, 1)
	assert.Equal(t, AggregateFuncType, testFile.TestCases[0].FuncType)
	reg := expr.NewEmptyExtensionRegistry(extensions.GetDefaultCollectionWithNoError())
	aggFun, err := testFile.TestCases[0].GetAggregateFunctionInvocation(&reg, nil)
	require.NoError(t, err)
	assert.Equal(t, "string_agg", aggFun.Name())
	testString = "(('ant'), ('bat'), ('cat')) string_agg(col0::string, ','::string) = 'ant,bat,cat'::string"
	assert.Equal(t, testString, testFile.TestCases[0].String())
}

func TestParseTestWithBadScalarTests(t *testing.T) {
	header := makeHeader("v1.0", "extension:io.substrait:functions_arithmetic_decimal") + "# basic \n"
	tests := []struct {
		testCaseStr string
		position    int
		errorMsg    string
	}{
		{"add(-12::i8, +5::i8) = -7.0::i8", 29, "no viable alternative at input '-7.0::i8'"},
		{"add(123.5::i8, 5::i8) = 125::i8", 11, "no viable alternative at input '123.5::i8'"},
		{"add(123.5::i16, 5.5::i16) = 125::i16", 11, "no viable alternative at input '123.5::i16'"},
		{"add(123.5::i32, 5.5::i32) = 125::i32", 21, "no viable alternative at input '5.5::i32'"},
		{"add(123f::i64, 5.5::i64) = 125::i64", 7, "no viable alternative at input '123f'"},
		{"add(123::i64, 5_000::i64) = 5123::i64", 15, "no viable alternative at input '5_000'"},
		{"add(123::dec<38,10>, 5.0E::dec<38,10>) = 123::dec<38,10>", 24, "no viable alternative at input '5.0E'"},
		{"add(123::dec<38,10>, 1a.2::dec<38,10>) = 123::fp32", 22, "no viable alternative at input '1a'"},
		{"add(123::dec<38,10>, 1.2.3::dec<38,10>) = 123::fp32", 24, "no viable alternative at input '1.2.'"},
		{"add(123::dec<38,10>, +-12.3::dec<38,10>) = 123::i64", 21, "extraneous input '+'"},
		{"add(123::fp32, .5E2::fp32) = 123::fp32", 15, "extraneous input '.'"},
		{"add(123::fp32, 4.1::fp32) = ++123::fp32", 28, "extraneous input '+'"},
		{"add(123::fp32, 2.5E::fp32) = 123::fp32", 18, "no viable alternative at input '2.5E'"},
		{"add(123::fp32, 1.4E+::fp32) = 123::fp32", 18, "no viable alternative at input '1.4E'"},
		{"add(123::fp32, 3.E.5::fp32) = 123::fp32", 17, "no viable alternative at input '3.E'"},
		{"f1((1, 2, 3, 4)::i64) = 10::fp64", 0, "expected scalar testcase based on test file header, but got aggregate function testcase"},
		{"add(4.53::dec<1, 0>, 0.25::dec<2, 2>) = 0.78::dec<5, 2>", 0, "Visit error at line 5: invalid argument number 4.53"},
		{"f1(null::str) = null::str?", 0, "null literal must use a nullable type, got string"},
	}
	for _, test := range tests {
		t.Run(test.testCaseStr, func(t *testing.T) {
			_, err := ParseTestCasesFromString(header + test.testCaseStr)
			require.Error(t, err)
			expectedErrorMsg := test.errorMsg
			if test.position > 0 {
				expectedErrorMsg = fmt.Sprintf("Syntax error at line 5:%d: %s", test.position, test.errorMsg)
			}
			assert.Contains(t, err.Error(), expectedErrorMsg)
		})
	}
}

func TestParseTestWithBadAggregateTests(t *testing.T) {
	header := makeAggregateTestHeader("v1.0", "extension:io.substrait:functions_arithmetic_decimal") + "# basic \n"
	tests := []struct {
		testCaseStr string
		errorMsg    string
	}{
		{"max((-12, +5)::i8) = -7.0::i8", "no viable alternative at input '-7.0::i8'"},
		{"max((-12, 'arg')::i32) = -7::i8", "invalid int arg"},
		{"max((4.53, 2.2)::dec<38, 1>) = 4.0::dec<38, 1>", "invalid decimal arg"},
		{
			`DEFINE t1(fp32, fp32) = ((20, 20), (-3, -3), (1, 1), (10,10), (5,5))
corr(t1.col0, t2.col1) = 1::fp64`,
			"table name in argument t2, does not match the table name in the function call t1",
		},
		{"((20, 20), (-3, -3), (1, 1), (10,10), (5,5)) corr(my_col::fp32, col0::fp32) = 1::fp64", "mismatched input 'fp32' expecting 'enum'"},
		{"((20, 20), (-3, -3), (1, 1), (10,10), (5,5)) corr(col0::fp32, column1::fp32) = 1::fp64", "mismatched input 'fp32' expecting 'enum'"},
		{"f8(1991-01-01::date) = 123::i32", "expected aggregate testcase based on test file header, but got scalar function testcase"},
	}
	for _, test := range tests {
		t.Run(test.testCaseStr, func(t *testing.T) {
			_, err := ParseTestCasesFromString(header + test.testCaseStr)
			require.Error(t, err)
			assert.Contains(t, err.Error(), test.errorMsg)
		})
	}
}

func TestParseAggregateTestWithVariousTypes(t *testing.T) {
	header := makeAggregateTestHeader("v1.0", "extension:io.substrait:functions_arithmetic_decimal") + "# basic \n"
	tests := []struct {
		testCaseStr string
		expTestStr  string
	}{
		{testCaseStr: "f1((1, 2, 3, 4)::i64) = 10::fp64"},
		{testCaseStr: "f1((1, 2, 3, 4)::i16) = 10.0::fp32", expTestStr: "f1((1, 2, 3, 4)::i16) = 10::fp32"},
		{testCaseStr: "f1((1, 2, 3, 4)::i32) = 10::i64"},
		{testCaseStr: "f1((1, 2, 3, 4)::i32?) = 10::i64?"},
		{testCaseStr: "f3(('a', 'b')::string) = 'c'::str", expTestStr: "f3(('a', 'b')::string) = 'c'::string"},
		{testCaseStr: "f3(('a', 'b')::string?) = 'c'::str?", expTestStr: "f3(('a', 'b')::string?) = 'c'::string?"},
		{testCaseStr: "f4((false, true)::boolean) = false::bool", expTestStr: "f4((false, true)::boolean) = false::boolean"},
		{testCaseStr: "f4((false, true)::boolean?) = false::bool?", expTestStr: "f4((false, true)::boolean?) = false::boolean?"},
		{testCaseStr: "f5((1.1, 2.2)::fp32) = 3.3::fp32"},
		{testCaseStr: "f5((1.1, 2.2)::fp64) = 3.3::fp64"},
		{testCaseStr: "f5((1.1, 2.2)::fp64?) = 3.3::fp64?"},
		{testCaseStr: "f5((1, 2)::decimal) = 3::dec", expTestStr: "f5((1, 2)::decimal<38,0>) = 3::decimal<38,0>"},
		{testCaseStr: "f5((1.1, 2.2)::dec<38,1>) = 3.3::dec<38,1>", expTestStr: "f5((1.1, 2.2)::decimal<38,1>) = 3.3::decimal<38,1>"},
		{testCaseStr: "f6((1.1, 2.2)::dec<38,10>) = 3.3::dec<38,10>", expTestStr: "f6((1.1000000000, 2.2000000000)::decimal<38,10>) = 3.3000000000::decimal<38,10>"},
		{testCaseStr: "f7((1.0, 2)::decimal<38,0>) = 3::decimal<38,0>", expTestStr: "f7((1, 2)::decimal<38,0>) = 3::decimal<38,0>"},
		{testCaseStr: "f7((1.0, 2)::decimal?<38,0>) = 3::decimal?<38,0>", expTestStr: "f7((1, 2)::decimal?<38,0>) = 3::decimal?<38,0>"},
		{testCaseStr: "f6((1.1, 2.2, null)::dec?<38,10>) = 3.3::dec<38,10>", expTestStr: "f6((1.1000000000, 2.2000000000, null)::decimal?<38,10>) = 3.3000000000::decimal<38,10>"},
		{testCaseStr: "f8((1991-01-01, 1991-02-02)::date) = 2001-01-01::date"},
		{testCaseStr: "f8((1991-01-01, 1991-02-02)::date?) = 2001-01-01::date?"},
		{testCaseStr: "f10((P10Y5M, P11Y5M)::interval_year) = P21Y10M::interval_year"},
		{testCaseStr: "f10((P10Y5M, null)::interval_year?) = null::interval_year?"},
		{testCaseStr: "f10((P10Y2M, P10Y7M)::iyear) = P20Y9M::iyear", expTestStr: "f10((P10Y2M, P10Y7M)::interval_year) = P20Y9M::interval_year"},
		{testCaseStr: "f11((P10DT5H6M7S, P10DT6M7S)::interval_day) = P20DT11H6M7S::interval_day", expTestStr: "f11((P10DT5H6M7S, P10DT6M7S)::interval_day<0>) = P20DT11H6M7S::interval_day<0>"},
		{testCaseStr: "f11((P10DT5H6M7S, P10DT6M7S)::iday?) = P20DT11H6M7S::iday", expTestStr: "f11((P10DT5H6M7S, P10DT6M7S)::interval_day?<0>) = P20DT11H6M7S::interval_day<0>"},
		{testCaseStr: "f11((P10DT5H6M7S, P10DT6M7S)::iday?<6>) = P20DT11H6M7S::iday", expTestStr: "f11((P10DT5H6M7S, P10DT6M7S)::interval_day?<6>) = P20DT11H6M7S::interval_day<0>"},
		{testCaseStr: "((20, 20), (-3, -3), (1, 1), (10,10), (5,5)) count_star() = 1::fp64", expTestStr: "(('20', '20'), ('-3', '-3'), ('1', '1'), ('10', '10'), ('5', '5')) count_star() = 1::fp64"}, // no type specified for columns
		{testCaseStr: "((20), (3), (1), (10), (5)) count_star() = 1::fp64", expTestStr: "(('20'), ('3'), ('1'), ('10'), ('5')) count_star() = 1::fp64"},                                               // no type specified for columns in the test case
		{testCaseStr: `DEFINE t1(fp32, fp32) = ((20, 20), (-3, -3), (1, 1), (10,10), (5,5))
count_star() = 1::fp64`, expTestStr: "((20, 20), (-3, -3), (1, 1), (10, 10), (5, 5)) count_star() = 1::fp64"},
		{testCaseStr: `DEFINE t1(varchar?<5>) = (('cat'), ('bat'), ('rat'), (null))
count_star() = 1::fp64`, expTestStr: "(('cat'), ('bat'), ('rat'), (null)) count_star() = 1::fp64"}, // no arguments, so no type info in the output format
		{testCaseStr: `DEFINE t1(varchar?<5>) = (('cat'), ('bat'), ('rat'), (null))
count(t1.col0) = 4::fp64`, expTestStr: "(('cat'), ('bat'), ('rat'), (null)) count(col0::varchar?<5>) = 4::fp64"},
		{testCaseStr: "f20(('abcd', 'ef')::fchar?<9>) = Null::fchar?<9>", expTestStr: "f20(('abcd', 'ef')::fixedchar?<9>) = null::fixedchar?<9>"},
		{testCaseStr: "f20(('abcd', 'ef')::fixedchar<9>) = Null::fchar?<9>", expTestStr: "f20(('abcd', 'ef')::fixedchar<9>) = null::fixedchar?<9>"},
		{testCaseStr: "f20(('abcd', null)::fixedchar?<9>) = Null::fchar?<9>", expTestStr: "f20(('abcd', null)::fixedchar?<9>) = null::fixedchar?<9>"},
		{testCaseStr: "f20(('abcd', 'ef', null)::vchar?<9>) = Null::vchar?<9>", expTestStr: "f20(('abcd', 'ef', null)::varchar?<9>) = null::varchar?<9>"},
		{testCaseStr: "f20(('abcd', 'ef')::varchar<9>) = Null::vchar?<9>", expTestStr: "f20(('abcd', 'ef')::varchar<9>) = null::varchar?<9>"},
		{testCaseStr: "f20(('abcd', 'ef')::fbin<9>) = Null::fbin?<9>", expTestStr: "f20(('0x61626364', '0x6566')::fixedbinary<9>) = null::fixedbinary?<9>"},
		{testCaseStr: "f20(('abcd', 'ef')::varchar?<9>) = 'abcdef'::varchar<9>", expTestStr: "f20(('abcd', 'ef')::varchar?<9>) = 'abcdef'::varchar<9>"},
		{testCaseStr: "f20(('abcd', null)::fixedchar?<9>) = Null::fixedchar?<9>", expTestStr: "f20(('abcd', null)::fixedchar?<9>) = null::fixedchar?<9>"},
		{testCaseStr: "f20(('abcd', 'ef')::fixedbinary?<9>) = Null::fixedbinary?<9>", expTestStr: "f20(('0x61626364', '0x6566')::fixedbinary?<9>) = null::fixedbinary?<9>"},
		{testCaseStr: "f20(('abcd', null)::fixedbinary?<9>) = Null::fixedbinary?<9>", expTestStr: "f20(('0x61626364', null)::fixedbinary?<9>) = null::fixedbinary?<9>"},
		{testCaseStr: "f3(('13:01:01', '1991-01-01T01:02:03')::string) = 'c'::str", expTestStr: "f3(('13:01:01', '1991-01-01T01:02:03')::string) = 'c'::string"},
		{testCaseStr: "f8((13:01:01.234, 14:01:01.333)::pt<3>) = 123456::i64", expTestStr: "f8((13:01:01.234, 14:01:01.333)::precision_time<3>) = 123456::i64"},
		{testCaseStr: "f35((1991-01-01T01:02:03.456)::pts?<3>) = 1991-01-01T01:02:30.123123::precision_timestamp<3>",
			expTestStr: "f35((1991-01-01T01:02:03.456)::precision_timestamp?<3>) = 1991-01-01T01:02:30.123::precision_timestamp<3>"},
		{testCaseStr: "f36((1991-01-01T01:02:03.456, 1991-01-01T01:02:30.123123)::precision_timestamp<3>) = 123456::i64",
			expTestStr: "f36((1991-01-01T01:02:03.456, 1991-01-01T01:02:30.123)::precision_timestamp<3>) = 123456::i64"},
		{testCaseStr: "f37((1991-01-01T01:02:03.123456, 1991-01-01T04:05:06.456)::precision_timestamp<6>) = 123456::i64"},
		{testCaseStr: "f38((1991-01-01T01:02:03.456+05:30)::ptstz?<3>) = 1991-01-01T00:00:00+15:30::precision_timestamp_tz<3>",
			expTestStr: "f38((1990-12-31T19:32:03.456+00:00)::precision_timestamp_tz?<3>) = 1990-12-31T08:30:00+00:00::precision_timestamp_tz<3>"},
		{testCaseStr: "f39((1991-01-01T01:02:03.456+05:30, 1991-01-01T01:02:03.123456+05:30)::ptstz<6>) = 1991-01-01T00:00:00+15:30::ptstz<6>",
			expTestStr: "f39((1990-12-31T19:32:03.456+00:00, 1990-12-31T19:32:03.123456+00:00)::precision_timestamp_tz<6>) = 1990-12-31T08:30:00+00:00::precision_timestamp_tz<6>"},
		{testCaseStr: "((1.0), (2.0), (3.0)) std_dev(SAMPLE::enum, col0::fp32) = 1.0::fp32?",
			expTestStr: "((1), (2), (3)) std_dev(SAMPLE::enum, col0::fp32) = 1::fp32?"},
	}
	for _, test := range tests {
		t.Run(test.testCaseStr, func(t *testing.T) {
			testFile, err := ParseTestCasesFromString(header + test.testCaseStr)
			require.NoError(t, err)
			require.NotNil(t, testFile)
			assert.Len(t, testFile.TestCases, 1)
			if test.expTestStr == "" {
				test.expTestStr = test.testCaseStr
			}
			assert.Equal(t, test.expTestStr, testFile.TestCases[0].String())
		})
	}
}

func TestParseTestCaseFile(t *testing.T) {
	fs := substrait.GetSubstraitTestsFS()
	testFile, err := ParseTestCaseFileFromFS(fs, "tests/cases/arithmetic/add.test")
	require.NoError(t, err)
	require.NotNil(t, testFile)
	assert.Len(t, testFile.TestCases, 15)

	testFile, err = ParseTestCaseFileFromFS(fs, "tests/cases/arithmetic/max.test")
	require.NoError(t, err)
	require.NotNil(t, testFile)
	assert.Len(t, testFile.TestCases, 12)

	testFile, err = ParseTestCaseFileFromFS(fs, "tests/cases/arithmetic_decimal/power.test")
	require.NoError(t, err)
	require.NotNil(t, testFile)
	assert.Len(t, testFile.TestCases, 9)

	testFile, err = ParseTestCaseFileFromFS(fs, "tests/cases/datetime/lt_datetime.test")
	require.NoError(t, err)
	require.NotNil(t, testFile)
	assert.Len(t, testFile.TestCases, 13)
}

func TestParseEnumArg(t *testing.T) {
	header := makeHeader("v1.0", "extension:io.substrait:functions_datetime")
	testFile, err := ParseTestCasesFromString(header + "# timestamps\nextract(YEAR::enum, 2016-12-31T13:30:15::pts<0>) = 2016::i64\n")
	require.NoError(t, err)
	require.Len(t, testFile.TestCases, 1)

	tc := testFile.TestCases[0]
	assert.Equal(t, types.CommonEnumType, tc.Args[0].Type)
	assert.Equal(t, "extract(YEAR::enum, 2016-12-31T13:30:15::precision_timestamp<0>) = 2016::i64", tc.String())

	reg, funcRegistry := functions.NewExtensionAndFunctionRegistries(extensions.GetDefaultCollectionWithNoError())
	invocation, err := tc.GetScalarFunctionInvocation(&reg, funcRegistry)
	require.NoError(t, err)
	assert.Equal(t, []types.Type{types.CommonEnumType, &types.PrecisionTimestampType{Nullability: types.NullabilityRequired, Precision: types.PrecisionSeconds}}, invocation.GetArgTypes())
}

func TestLoadAllSubstraitTestFiles(t *testing.T) {
	got := substrait.GetSubstraitTestsFS()
	filePaths, err := listFiles(got, ".")
	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(filePaths), 107)

	for _, filePath := range filePaths {
		t.Run(filePath, func(t *testing.T) {
			switch filePath {
			case "tests/cases/arithmetic_unsigned/add.test",
				"tests/cases/arithmetic_unsigned/divide.test",
				"tests/cases/arithmetic_unsigned/max.test",
				"tests/cases/arithmetic_unsigned/min.test",
				"tests/cases/arithmetic_unsigned/multiply.test",
				"tests/cases/arithmetic_unsigned/subtract.test",
				"tests/cases/arithmetic_unsigned/sum.test":
				t.Skip("User-defined literal parsing is not implemented")
			case "tests/cases/window/lag.test",
				"tests/cases/window/row_number.test":
				t.Skip("Window test parsing is not implemented")
			case "tests/cases/list/all_match.test",
				"tests/cases/list/any_match.test",
				"tests/cases/list/filter.test",
				"tests/cases/list/transform.test":
				// TODO(#211): implement lambda argument parsing
				t.Skip("Skipping tests that require lambda support")
			}

			testFile, err := ParseTestCaseFileFromFS(got, filePath)
			require.NoError(t, err)
			require.NotNil(t, testFile)
			reg, funcRegistry := functions.NewExtensionAndFunctionRegistries(extensions.GetDefaultCollectionWithNoError())
			for _, tc := range testFile.TestCases {
				if filePath == "tests/cases/datetime/subtract_datetime.test" && tc.CompoundFunctionName() == "subtract:pts_iday" {
					// The YAML declares both arguments with the same precision parameter P.
					// https://github.com/substrait-io/substrait/issues/1356
					continue
				}
				testGetFunctionInvocation(t, tc, &reg, funcRegistry)
			}
		})
	}
}

func testGetFunctionInvocation(t *testing.T, tc *TestCase, reg *expr.ExtensionRegistry, registry functions.FunctionRegistry) {
	switch tc.FuncType {
	case ScalarFuncType:
		invocation, err := tc.GetScalarFunctionInvocation(reg, registry)
		require.NoError(t, err, "GetScalarFunctionInvocation failed with error in test case: %s", tc.CompoundFunctionName())
		require.Equal(t, tc.ID().URN, invocation.ID().URN)
		argTypes := invocation.GetArgTypes()
		require.Equal(t, tc.GetArgTypes(), argTypes, "unexpected arg types in test case: %s", tc.CompoundFunctionName())
	case AggregateFuncType:
		invocation, err := tc.GetAggregateFunctionInvocation(reg, registry)
		require.NoError(t, err, "GetAggregateFunctionInvocation failed with error in test case: %s", tc.CompoundFunctionName())
		require.Equal(t, tc.ID().URN, invocation.ID().URN)
		argTypes := invocation.GetArgTypes()
		require.Equal(t, tc.GetArgTypes(), argTypes, "unexpected arg types in test case: %s", tc.CompoundFunctionName())
	}
}

func listFiles(embedFs embed.FS, root string) ([]string, error) {
	var files []string
	err := fs.WalkDir(embedFs, root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			files = append(files, path)
		}
		return nil
	})
	return files, err
}

func TestAggregateEmptyCompactTable(t *testing.T) {
	for _, input := range []string{"()", "(())"} {
		t.Run(input, func(t *testing.T) {
			header := makeAggregateTestHeader("v1.0", "extension:io.substrait:functions_arithmetic")
			file, err := ParseTestCasesFromString(header + input + " std_dev(SAMPLE::enum, col0::fp32) = Null::fp32?\n")
			require.NoError(t, err)
			columns, err := file.TestCases[0].GetAggregateColumnsData()
			require.NoError(t, err)
			require.Len(t, columns, 1)
			require.Empty(t, columns[0])
		})
	}
}

func TestAggregateCompactTableInconsistentRowWidths(t *testing.T) {
	header := makeAggregateTestHeader("v1.0", "extension:io.substrait:functions_arithmetic")
	for _, input := range []string{"((), (7))", "((7), ())", "((), (), (7))"} {
		t.Run(input, func(t *testing.T) {
			_, err := ParseTestCasesFromString(header + input + " sum(col0::i64) = 0::i64\n")
			require.ErrorContains(t, err, "inconsistent row width")
		})
	}
}

func TestAggregateNullInNullableColumn(t *testing.T) {
	header := makeAggregateTestHeader("v1.0", "extension:io.substrait:functions_aggregate_generic")
	tests := []struct {
		name  string
		input string
	}{
		{name: "compact", input: "((1), (null)) count(col0::i32?) = 1::i64"},
		{name: "define", input: "DEFINE t1(i32?) = ((1), (null))\ncount(t1.col0) = 1::i64"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file, err := ParseTestCasesFromString(header + tt.input)
			require.NoError(t, err)
			testCase := file.TestCases[0]
			expectedTypes := []types.Type{&types.Int32Type{Nullability: types.NullabilityNullable}}
			require.Equal(t, expectedTypes, testCase.ColumnTypes)
			require.Equal(t, expectedTypes, testCase.GetArgTypes())
		})
	}
}

func TestAggregateNullInRequiredColumn(t *testing.T) {
	header := makeAggregateTestHeader("v1.0", "extension:io.substrait:functions_aggregate_generic")
	tests := []struct {
		name  string
		input string
	}{
		{name: "compact", input: "((1), (null)) count(col0::i32) = 1::i64"},
		{name: "define", input: "DEFINE t1(i32) = ((1), (null))\ncount(t1.col0) = 1::i64"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseTestCasesFromString(header + tt.input)
			require.ErrorContains(t, err, "null literal must use a nullable type")
		})
	}
}

func TestParseAggregateTemporalColumns(t *testing.T) {
	header := makeAggregateTestHeader("v1.0", "extension:io.substrait:functions_arithmetic_decimal") + "# temporal \n"
	expected, err := literal.NewPrecisionTimestampFromString(types.PrecisionMicroSeconds, "1991-01-01T01:02:03.456", false)
	require.NoError(t, err)

	for name, testCase := range map[string]string{
		"compact": "((1991-01-01T01:02:03.456)) count(col0::pts<6>) = 1::i64",
		"define":  "DEFINE t1(pts<6>) = ((1991-01-01T01:02:03.456))\ncount(t1.col0) = 1::i64",
	} {
		t.Run(name, func(t *testing.T) {
			testFile, err := ParseTestCasesFromString(header + testCase)
			require.NoError(t, err)
			require.Len(t, testFile.TestCases, 1)
			require.Len(t, testFile.TestCases[0].Columns, 1)
			require.Len(t, testFile.TestCases[0].Columns[0], 1)
			assert.Equal(t, expected, testFile.TestCases[0].Columns[0][0])
		})
	}
}

func TestParseClockInTimeAndStringColumns(t *testing.T) {
	header := makeAggregateTestHeader("v1.0", "extension:io.substrait:functions_aggregate_generic")
	timeValue, err := literal.NewPrecisionTimeFromString(types.PrecisionMilliSeconds, "13:01:01", false)
	require.NoError(t, err)
	stringValue := literal.NewString("13:01:01", false)
	tests := []struct {
		name     string
		input    string
		expected expr.Literal
	}{
		{name: "single time", input: "count((13:01:01)::pt<3>) = 1::i64", expected: timeValue},
		{name: "compact time", input: "((13:01:01)) count(col0::pt<3>) = 1::i64", expected: timeValue},
		{name: "define time", input: "DEFINE t1(pt<3>) = ((13:01:01))\ncount(t1.col0) = 1::i64", expected: timeValue},
		{name: "single string", input: "count((13:01:01)::str) = 1::i64", expected: stringValue},
		{name: "compact string", input: "((13:01:01)) count(col0::str) = 1::i64", expected: stringValue},
		{name: "define string", input: "DEFINE t1(str) = ((13:01:01))\ncount(t1.col0) = 1::i64", expected: stringValue},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file, err := ParseTestCasesFromString(header + tt.input)
			require.NoError(t, err)
			columns, err := file.TestCases[0].GetAggregateColumnsData()
			require.NoError(t, err)
			require.Equal(t, tt.expected, columns[0][0])
		})
	}
}

func TestParseTimeOnlyTimestampColumns(t *testing.T) {
	header := makeAggregateTestHeader("v1.0", "extension:io.substrait:functions_aggregate_generic")
	tests := []struct {
		name  string
		input string
	}{
		{name: "single column", input: "count((13:01:01)::pts<3>) = 1::i64"},
		{name: "compact", input: "((13:01:01)) count(col0::pts<3>) = 1::i64"},
		{name: "define", input: "DEFINE t1(pts<3>) = ((13:01:01))\ncount(t1.col0) = 1::i64"},
		{name: "timestamp with timezone", input: "count((13:01:01)::ptstz<3>) = 1::i64"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseTestCasesFromString(header + tt.input)
			require.ErrorContains(t, err, "timestamp literal requires a date and time")
		})
	}
}

func TestParseInvalidTemporalLiterals(t *testing.T) {
	header := makeAggregateTestHeader("v1.0", "extension:io.substrait:functions_arithmetic_decimal") + "# temporal \n"
	for _, testCase := range []string{
		"f8((25:01:01)::pt<3>) = 1::i64",
		"f8((1991-02-30T13:01:01)::pts<3>) = 1::i64",
		"f8((1991-02-30T13:01:01+00:00)::ptstz<3>) = 1::i64",
		"((25:01:01)) f8(col0::pt<3>) = 1::i64",
	} {
		t.Run(testCase, func(t *testing.T) {
			_, err := ParseTestCasesFromString(header + testCase)
			require.ErrorContains(t, err, "invalid precision")
		})
	}
}
