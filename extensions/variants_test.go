// SPDX-License-Identifier: Apache-2.0

package extensions_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/substrait-io/substrait"
	"github.com/substrait-io/substrait-go/v9/extensions"
	"github.com/substrait-io/substrait-go/v9/functions"
	parser2 "github.com/substrait-io/substrait-go/v9/testcases/parser"
	"github.com/substrait-io/substrait-go/v9/types"
	"github.com/substrait-io/substrait-go/v9/types/integer_parameters"
	"github.com/substrait-io/substrait-go/v9/types/parser"
)

func TestEvaluateTypeExpression(t *testing.T) {
	var (
		// Function definition argument type shortcuts.
		i64Null, _      = parser.ParseType("i64?")
		i64NonNull, _   = parser.ParseType("i64")
		strNull, _      = parser.ParseType("string?")
		strNonNull, _   = parser.ParseType("string")
		any1NonNull, _  = parser.ParseType("any1")
		any1Nullable, _ = parser.ParseType("any1?")
		any1listNonNull = mkFuncArgList(any1NonNull)

		// Few shortcut type definitions.
		i64TypeReq     = &types.Int64Type{Nullability: types.NullabilityRequired}
		strTypeReq     = &types.StringType{Nullability: types.NullabilityRequired}
		i64listNonNull = mkList(i64TypeReq)
	)

	tests := []struct {
		name      string
		nulls     extensions.NullabilityHandling
		ret       types.FuncDefArgType
		extArgs   extensions.FuncParameterList
		args      []types.Type
		expected  types.Type
		expectErr string
	}{
		{
			name:     "defaults",
			nulls:    extensions.MirrorNullability,
			ret:      i64NonNull,
			extArgs:  extensions.FuncParameterList{valArg(i64Null)},
			args:     []types.Type{&types.Int64Type{Nullability: types.NullabilityNullable}},
			expected: &types.Int64Type{Nullability: types.NullabilityNullable},
		},
		{
			name:      "arg mismatch",
			nulls:     extensions.MirrorNullability,
			ret:       strNull,
			extArgs:   extensions.FuncParameterList{valArg(strNull)},
			args:      []types.Type{},
			expectErr: "invalid expression: mismatch in number of arguments provided. got 0, expected 1",
		},
		{
			name:      "missing enum arg",
			nulls:     extensions.MirrorNullability,
			ret:       i64Null,
			extArgs:   extensions.FuncParameterList{valArg(i64NonNull), extensions.EnumArg{Name: "foo"}},
			args:      []types.Type{&types.Int64Type{}, &types.Int64Type{}},
			expectErr: "invalid type: arg #1 (foo) should be an enum"},
		{
			name:      "discrete null handling",
			nulls:     extensions.DiscreteNullability,
			ret:       strNull,
			extArgs:   extensions.FuncParameterList{valArg(strNull)},
			args:      []types.Type{&types.StringType{Nullability: types.NullabilityRequired}},
			expectErr: "invalid type: discrete nullability did not match for arg #0",
		},
		{
			name:     "mirror",
			nulls:    extensions.MirrorNullability,
			ret:      strNull,
			extArgs:  extensions.FuncParameterList{valArg(i64NonNull), valArg(i64Null)},
			args:     []types.Type{i64TypeReq, i64TypeReq},
			expected: strTypeReq,
		},
		{
			name:     "nullif(any1, any1) -> any1",
			nulls:    extensions.MirrorNullability,
			ret:      any1NonNull,
			extArgs:  extensions.FuncParameterList{valArg(any1NonNull), valArg(any1NonNull)},
			args:     []types.Type{i64TypeReq, i64TypeReq},
			expected: i64TypeReq,
		},
		{
			// nullif with DECLARED_OUTPUT: return type is any1? (nullable).
			// Even when both arguments are non-nullable, the result must be
			// nullable because NULLIF returns NULL when args are equal.
			name:     "nullif(any1, any1) -> any1? [DECLARED_OUTPUT]",
			nulls:    extensions.DeclaredOutputNullability,
			ret:      any1Nullable,
			extArgs:  extensions.FuncParameterList{valArg(any1NonNull), valArg(any1NonNull)},
			args:     []types.Type{i64TypeReq, i64TypeReq},
			expected: &types.Int64Type{Nullability: types.NullabilityNullable},
		},
		{
			name:     "element_at(list<any1>, i64) -> any1",
			nulls:    extensions.DeclaredOutputNullability,
			ret:      any1NonNull,
			extArgs:  extensions.FuncParameterList{valArg(any1listNonNull), valArg(i64NonNull)},
			args:     []types.Type{i64listNonNull, i64TypeReq},
			expected: i64TypeReq,
		},
		{
			name:  "deeply nested element_at(list<list<list<any1>>>, i64, i64, i64) -> any1",
			nulls: extensions.DeclaredOutputNullability,
			ret:   any1NonNull,
			extArgs: extensions.FuncParameterList{
				valArg(mkFuncArgList(mkFuncArgList(mkFuncArgList(any1NonNull)))),
				valArg(i64NonNull), valArg(i64NonNull), valArg(i64NonNull),
			},
			args:     []types.Type{mkList(mkList(i64listNonNull)), i64TypeReq, i64TypeReq, i64TypeReq},
			expected: i64TypeReq,
		},
		{
			name:  "map_element_at(map<string, map<string, list<any1>>>, string, string, i64) -> any1",
			nulls: extensions.DeclaredOutputNullability,
			ret:   any1NonNull,
			extArgs: extensions.FuncParameterList{
				// map string -> map string -> list<any1>
				valArg(mkFuncArgMap(strTypeReq, mkFuncArgMap(strTypeReq, mkFuncArgList(any1NonNull)))),
				valArg(strNonNull), valArg(strNonNull), valArg(i64NonNull),
			},
			args: []types.Type{
				mkMap(strTypeReq, mkMap(strTypeReq, mkList(i64TypeReq))),
				strTypeReq, strTypeReq, i64TypeReq,
			},
			expected: i64TypeReq,
		},
		{
			name:  "get_any(struct<string?, any1>) -> any1",
			nulls: extensions.DeclaredOutputNullability,
			ret:   any1NonNull,
			extArgs: extensions.FuncParameterList{
				valArg(&types.ParameterizedStructType{
					Nullability: types.NullabilityRequired,
					Types:       []types.FuncDefArgType{strNull, any1NonNull},
				}),
			},
			args: []types.Type{
				&types.StructType{
					Nullability: types.NullabilityRequired,
					Types: []types.Type{
						&types.StringType{Nullability: types.NullabilityNullable},
						strTypeReq,
					},
				},
			},
			expected: strTypeReq,
		},
		{
			name:     "declared output",
			nulls:    extensions.DeclaredOutputNullability,
			ret:      strNull,
			extArgs:  extensions.FuncParameterList{valArg(strNull)},
			args:     []types.Type{strTypeReq},
			expected: &types.StringType{Nullability: types.NullabilityNullable},
		},
		{
			name:     "user defined type",
			nulls:    extensions.MirrorNullability,
			ret:      &types.ParameterizedUserDefinedType{Nullability: types.NullabilityRequired, Name: "test_type"},
			extArgs:  nil,
			args:     nil,
			expected: &types.UserDefinedType{Nullability: types.NullabilityRequired, TypeReference: 1},
		},
		{
			name:     "any1 returning UDT with TypeReference set",
			nulls:    extensions.MirrorNullability,
			ret:      any1NonNull,
			extArgs:  extensions.FuncParameterList{valArg(any1NonNull)},
			args:     []types.Type{&types.UserDefinedType{Nullability: types.NullabilityRequired, TypeReference: 5}},
			expected: &types.UserDefinedType{Nullability: types.NullabilityRequired, TypeReference: 5},
		},
		{
			name:     "any1 returning UDT with TypeReference zero",
			nulls:    extensions.MirrorNullability,
			ret:      any1NonNull,
			extArgs:  extensions.FuncParameterList{valArg(any1NonNull)},
			args:     []types.Type{&types.UserDefinedType{Nullability: types.NullabilityRequired, TypeReference: 0}},
			expected: &types.UserDefinedType{Nullability: types.NullabilityRequired, TypeReference: 0},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := extensions.EvaluateTypeExpression("extension:org:item", tt.nulls, tt.ret, tt.extArgs, nil, tt.args, extensions.NewSet())
			if tt.expectErr == "" {
				require.NoError(t, err)
				require.Truef(t, tt.expected.Equals(result),
					"expected: %s\ngot: %s", tt.expected, result)
			} else {
				require.EqualError(t, err, tt.expectErr)
			}
		})
	}
}

func TestVariantWithVariadic(t *testing.T) {
	var (
		i64Null, _     = parser.ParseType("i64?")
		i64NonNull, _  = parser.ParseType("i64")
		varcharNull, _ = parser.ParseType("varchar?<20>")
	)

	tests := []struct {
		name     string
		nulls    extensions.NullabilityHandling
		ret      types.FuncDefArgType
		extArgs  extensions.FuncParameterList
		args     []types.Type
		expected types.Type
		variadic extensions.VariadicBehavior
		err      string
	}{
		{"1param2args", extensions.MirrorNullability, i64NonNull, extensions.FuncParameterList{
			extensions.ValueArg{Value: &parser.TypeExpression{ValueType: i64Null}}},
			[]types.Type{&types.Int64Type{Nullability: types.NullabilityNullable},
				&types.Int64Type{Nullability: types.NullabilityNullable}},
			&types.Int64Type{Nullability: types.NullabilityNullable},
			extensions.VariadicBehavior{
				Min: 0, ParameterConsistency: extensions.ConsistentParams}, ""},
		{"1param1arg", extensions.MirrorNullability, i64NonNull, extensions.FuncParameterList{
			extensions.ValueArg{Value: &parser.TypeExpression{ValueType: i64Null}}},
			[]types.Type{&types.Int64Type{Nullability: types.NullabilityNullable}},
			&types.Int64Type{Nullability: types.NullabilityNullable},
			extensions.VariadicBehavior{
				Min: 0, ParameterConsistency: extensions.ConsistentParams}, ""},
		{"1param0args", extensions.MirrorNullability, i64NonNull, extensions.FuncParameterList{
			extensions.ValueArg{Value: &parser.TypeExpression{ValueType: i64Null}}},
			[]types.Type{},
			&types.Int64Type{Nullability: types.NullabilityRequired},
			extensions.VariadicBehavior{
				Min: 0, ParameterConsistency: extensions.ConsistentParams}, ""},
		{"2params3args", extensions.MirrorNullability, i64NonNull, extensions.FuncParameterList{
			extensions.ValueArg{Value: &parser.TypeExpression{ValueType: varcharNull}},
			extensions.ValueArg{Value: &parser.TypeExpression{ValueType: i64Null}}},
			[]types.Type{&types.VarCharType{Nullability: types.NullabilityNullable, Length: 20},
				&types.Int64Type{Nullability: types.NullabilityNullable},
				&types.Int64Type{Nullability: types.NullabilityNullable}},
			&types.Int64Type{Nullability: types.NullabilityNullable},
			extensions.VariadicBehavior{
				Min: 0, ParameterConsistency: extensions.ConsistentParams}, ""},
		{"2params2args", extensions.MirrorNullability, i64NonNull, extensions.FuncParameterList{
			extensions.ValueArg{Value: &parser.TypeExpression{ValueType: varcharNull}},
			extensions.ValueArg{Value: &parser.TypeExpression{ValueType: i64Null}}},
			[]types.Type{&types.VarCharType{Nullability: types.NullabilityNullable, Length: 20},
				&types.Int64Type{Nullability: types.NullabilityNullable}},
			&types.Int64Type{Nullability: types.NullabilityNullable},
			extensions.VariadicBehavior{
				Min: 0, ParameterConsistency: extensions.ConsistentParams}, ""},
		{"2params1arg", extensions.MirrorNullability, i64NonNull, extensions.FuncParameterList{
			extensions.ValueArg{Value: &parser.TypeExpression{ValueType: varcharNull}},
			extensions.ValueArg{Value: &parser.TypeExpression{ValueType: i64Null}}},
			[]types.Type{&types.VarCharType{Nullability: types.NullabilityNullable, Length: 20}},
			&types.Int64Type{Nullability: types.NullabilityNullable},
			extensions.VariadicBehavior{
				Min: 0, ParameterConsistency: extensions.ConsistentParams}, ""},
		{"2params1argBad", extensions.MirrorNullability, i64NonNull, extensions.FuncParameterList{
			extensions.ValueArg{Value: &parser.TypeExpression{ValueType: varcharNull}},
			extensions.ValueArg{Value: &parser.TypeExpression{ValueType: i64Null}}},
			[]types.Type{&types.Int64Type{Nullability: types.NullabilityNullable}},
			&types.Int64Type{Nullability: types.NullabilityNullable},
			extensions.VariadicBehavior{
				Min: 0, ParameterConsistency: extensions.ConsistentParams}, "invalid type: argument types did not match"},
		{"2params0argsBad", extensions.MirrorNullability, i64NonNull, extensions.FuncParameterList{
			extensions.ValueArg{Value: &parser.TypeExpression{ValueType: varcharNull}},
			extensions.ValueArg{Value: &parser.TypeExpression{ValueType: i64Null}}},
			[]types.Type{},
			&types.Int64Type{Nullability: types.NullabilityRequired},
			extensions.VariadicBehavior{
				Min: 0, ParameterConsistency: extensions.ConsistentParams}, "invalid expression: mismatch in number of arguments provided. got 0, expected at least 1"},
		{"min2Variadic1ArgBad", extensions.MirrorNullability, i64NonNull, extensions.FuncParameterList{
			extensions.ValueArg{Value: &parser.TypeExpression{ValueType: i64Null}}},
			[]types.Type{&types.Int64Type{Nullability: types.NullabilityNullable}},
			nil, extensions.VariadicBehavior{
				Min: 2, ParameterConsistency: extensions.ConsistentParams},
			"invalid expression: mismatch in number of arguments provided, invalid number of variadic params. got 1 total"},
		{"min2Variadic1ArgBad", extensions.MirrorNullability, i64NonNull, extensions.FuncParameterList{
			extensions.ValueArg{Value: &parser.TypeExpression{ValueType: i64Null}}},
			[]types.Type{},
			nil, extensions.VariadicBehavior{
				Min: 2, ParameterConsistency: extensions.ConsistentParams},
			"invalid expression: mismatch in number of arguments provided, invalid number of variadic params. got 0 total"},
		{"inconsistent1param2argsSameType", extensions.MirrorNullability, i64NonNull, extensions.FuncParameterList{
			extensions.ValueArg{Value: &parser.TypeExpression{ValueType: i64Null}}},
			[]types.Type{
				&types.Int64Type{Nullability: types.NullabilityNullable},
				&types.Int64Type{Nullability: types.NullabilityNullable},
			},
			&types.Int64Type{Nullability: types.NullabilityNullable},
			extensions.VariadicBehavior{
				Min: 0, ParameterConsistency: extensions.InconsistentParams}, ""},
		{"inconsistent1param3argsSameType", extensions.MirrorNullability, i64NonNull,
			extensions.FuncParameterList{
				extensions.ValueArg{Value: &parser.TypeExpression{ValueType: i64Null}},
			},
			[]types.Type{
				&types.Int64Type{Nullability: types.NullabilityNullable},
				&types.Int64Type{Nullability: types.NullabilityNullable},
				&types.Int64Type{Nullability: types.NullabilityNullable}},
			&types.Int64Type{Nullability: types.NullabilityNullable},
			extensions.VariadicBehavior{
				Min: 0, ParameterConsistency: extensions.InconsistentParams}, ""},
		{"inconsistent2params3args", extensions.MirrorNullability, i64NonNull,
			extensions.FuncParameterList{
				extensions.ValueArg{Value: &parser.TypeExpression{ValueType: varcharNull}},
				extensions.ValueArg{Value: &parser.TypeExpression{ValueType: i64Null}},
			},
			[]types.Type{
				&types.VarCharType{Nullability: types.NullabilityNullable, Length: 20},
				&types.Int64Type{Nullability: types.NullabilityNullable},
				&types.Int64Type{Nullability: types.NullabilityNullable},
			},
			&types.Int64Type{Nullability: types.NullabilityNullable},
			extensions.VariadicBehavior{
				Min: 0, ParameterConsistency: extensions.InconsistentParams}, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := extensions.EvaluateTypeExpression("extension:org:item", tt.nulls, tt.ret, tt.extArgs, &tt.variadic, tt.args, extensions.NewSet())
			if tt.err == "" {
				require.NoError(t, err)
				assert.Truef(t, tt.expected.Equals(result), "expected: %s\ngot: %s", tt.expected, result)
			} else {
				assert.EqualError(t, err, tt.err)
			}
		})
	}
}

const boundedVariadicYAML = `---
urn: extension:test:variadic
scalar_functions:
  - name: fixed_prefix
    impls:
      - args:
          - name: start
            value: i64
          - name: stop
            value: i64
          - name: extras
            value: i64
        variadic: {min: 1, max: 3}
        return: i64
  - name: no_prefix
    impls:
      - args:
          - name: values
            value: i64
        variadic: {min: 1, max: 3}
        return: i64
  - name: consistent
    impls:
      - args:
          - name: start
            value: i64
          - name: stop
            value: i64
          - name: extras
            value: any
        variadic: {min: 3, max: 3, parameterConsistency: CONSISTENT}
        return: i64
  - name: consistent_i64
    impls:
      - args:
          - name: values
            value: i64
        variadic: {min: 2, parameterConsistency: CONSISTENT}
        return: i64
  - name: discrete
    impls:
      - args:
          - name: start
            value: i64
          - name: stop
            value: i64
          - name: extras
            value: i64
        variadic: {min: 1, max: 3}
        nullability: DISCRETE
        return: i64
  - name: inconsistent_any1
    impls:
      - args:
          - name: start
            value: i64
          - name: stop
            value: i64
          - name: extras
            value: any1
        variadic: {min: 1, max: 3, parameterConsistency: INCONSISTENT}
        return: i64
  - name: not_variadic
    impls:
      - args:
          - name: value
            value: i64
        return: i64
`

func TestVariadicMaxExcludesFixedArguments(t *testing.T) {
	var c extensions.Collection
	require.NoError(t, c.Load(strings.NewReader(boundedVariadicYAML)))
	variant, ok := c.GetScalarFunc(extensions.FunctionID{URN: "extension:test:variadic", Name: "fixed_prefix:i64_i64_i64"})
	require.True(t, ok)

	// Two fixed arguments and three repetitions.
	i64 := &types.Int64Type{Nullability: types.NullabilityRequired}
	match, err := variant.Match([]types.Type{i64, i64, i64, i64, i64})
	require.NoError(t, err)
	assert.True(t, match)
}

func TestMatchAtRejectsPositionPastVariadicMax(t *testing.T) {
	var c extensions.Collection
	require.NoError(t, c.Load(strings.NewReader(boundedVariadicYAML)))
	variant, ok := c.GetScalarFunc(extensions.FunctionID{URN: "extension:test:variadic", Name: "no_prefix:i64"})
	require.True(t, ok)

	// Positions 0 to 2 hold the three permitted repetitions.
	match, err := variant.MatchAt(&types.Int64Type{Nullability: types.NullabilityRequired}, 3)
	require.NoError(t, err)
	assert.False(t, match)
}

func TestMatchAtRejectsPositionPastLastArgument(t *testing.T) {
	var c extensions.Collection
	require.NoError(t, c.Load(strings.NewReader(boundedVariadicYAML)))
	variant, ok := c.GetScalarFunc(extensions.FunctionID{URN: "extension:test:variadic", Name: "not_variadic:i64"})
	require.True(t, ok)

	match, err := variant.MatchAt(&types.Int64Type{Nullability: types.NullabilityRequired}, 1)
	require.NoError(t, err)
	assert.False(t, match)
}

func TestConsistentVariadicChecksAllRepetitions(t *testing.T) {
	var c extensions.Collection
	require.NoError(t, c.Load(strings.NewReader(boundedVariadicYAML)))
	variant, ok := c.GetScalarFunc(extensions.FunctionID{URN: "extension:test:variadic", Name: "consistent:i64_i64_any"})
	require.True(t, ok)

	i64 := &types.Int64Type{Nullability: types.NullabilityRequired}
	str := &types.StringType{Nullability: types.NullabilityRequired}
	for _, tt := range []struct {
		name        string
		repetitions []types.Type
	}{
		{"first differs", []types.Type{str, i64, i64}},
		{"last differs", []types.Type{i64, i64, str}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			match, err := variant.Match(append([]types.Type{i64, i64}, tt.repetitions...))
			require.NoError(t, err)
			assert.False(t, match)
		})
	}
}

func TestConsistentVariadicRejectsNilRepetitions(t *testing.T) {
	var c extensions.Collection
	require.NoError(t, c.Load(strings.NewReader(boundedVariadicYAML)))
	variant, ok := c.GetScalarFunc(extensions.FunctionID{URN: "extension:test:variadic", Name: "consistent_i64:i64"})
	require.True(t, ok)

	i64 := &types.Int64Type{Nullability: types.NullabilityRequired}
	for _, tt := range []struct {
		name        string
		repetitions []types.Type
	}{
		{"first nil", []types.Type{nil, i64}},
		{"last nil", []types.Type{i64, nil}},
		{"all nil", []types.Type{nil, nil}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			match, err := variant.Match(tt.repetitions)
			require.NoError(t, err)
			assert.False(t, match)
		})
	}
}

func TestMatchAtRejectsNil(t *testing.T) {
	var c extensions.Collection
	require.NoError(t, c.Load(strings.NewReader(boundedVariadicYAML)))
	variant, ok := c.GetScalarFunc(extensions.FunctionID{URN: "extension:test:variadic", Name: "discrete:i64_i64_i64"})
	require.True(t, ok)

	for _, tt := range []struct {
		name string
		pos  int
	}{
		{"fixed argument", 0},
		{"first repetition", 2},
		{"last repetition", 4},
	} {
		t.Run(tt.name, func(t *testing.T) {
			match, err := variant.MatchAt(nil, tt.pos)
			require.NoError(t, err)
			assert.False(t, match)
		})
	}
}

func TestInconsistentVariadicRejectsNilRepetition(t *testing.T) {
	var c extensions.Collection
	require.NoError(t, c.Load(strings.NewReader(boundedVariadicYAML)))
	variant, ok := c.GetScalarFunc(extensions.FunctionID{URN: "extension:test:variadic", Name: "inconsistent_any1:i64_i64_any"})
	require.True(t, ok)

	i64 := &types.Int64Type{Nullability: types.NullabilityRequired}
	args := []types.Type{i64, i64, i64, i64, nil}
	t.Run("Match", func(t *testing.T) {
		match, err := variant.Match(args)
		require.NoError(t, err)
		assert.False(t, match)
	})
	t.Run("ResolveType", func(t *testing.T) {
		_, err := variant.ResolveType(args, extensions.NewSet())
		require.ErrorContains(t, err, "argument types did not match")
	})
}

func TestConsistentVariadicIgnoresFixedArgumentTypes(t *testing.T) {
	var c extensions.Collection
	require.NoError(t, c.Load(strings.NewReader(boundedVariadicYAML)))
	variant, ok := c.GetScalarFunc(extensions.FunctionID{URN: "extension:test:variadic", Name: "consistent:i64_i64_any"})
	require.True(t, ok)

	i64 := &types.Int64Type{Nullability: types.NullabilityRequired}
	str := &types.StringType{Nullability: types.NullabilityRequired}
	match, err := variant.Match([]types.Type{i64, i64, str, str, str})
	require.NoError(t, err)
	assert.True(t, match)
}

func TestHasSyncParams(t *testing.T) {

	apt_P := integer_parameters.NewVariableIntParam("P")
	apt_Q := integer_parameters.NewVariableIntParam("Q")
	cpt_38 := integer_parameters.NewConcreteIntParam(38)

	fct_P := &types.ParameterizedFixedCharType{IntegerOption: apt_P}
	fct_Q := &types.ParameterizedFixedCharType{IntegerOption: apt_Q}
	decimal_PQ := &types.ParameterizedDecimalType{Precision: apt_P, Scale: apt_Q}
	decimal_38_Q := &types.ParameterizedDecimalType{Precision: cpt_38, Scale: apt_Q}
	list_decimal_38_Q := &types.ParameterizedListType{Type: decimal_38_Q}
	map_fctQ_decimal38Q := &types.ParameterizedMapType{Key: fct_Q, Value: decimal_38_Q}
	struct_fctQ_ListDecimal38Q := &types.ParameterizedStructType{Types: []types.FuncDefArgType{fct_Q, list_decimal_38_Q}}
	for _, td := range []struct {
		name                  string
		params                []types.FuncDefArgType
		expectedHasSyncParams bool
	}{
		{"No Abstract Type", []types.FuncDefArgType{&types.Int64Type{}}, false},
		{"No Sync Param P, Q", []types.FuncDefArgType{fct_P, fct_Q}, false},
		{"Sync Params P, P", []types.FuncDefArgType{fct_P, fct_P}, true},
		{"Sync Params P, <P, Q>", []types.FuncDefArgType{fct_P, decimal_PQ}, true},
		{"No Sync Params P, <38, Q>", []types.FuncDefArgType{fct_P, decimal_38_Q}, false},
		{"Sync Params P, List<Decimal<P, Q>>", []types.FuncDefArgType{fct_P, list_decimal_38_Q}, false},
		{"No Sync Params fct<P>, Map<fct<Q>, decimal<38,Q>>", []types.FuncDefArgType{fct_P, map_fctQ_decimal38Q}, false},
		{"Sync Params fct<Q>, Map<fct<Q>, decimal<38,Q>>", []types.FuncDefArgType{fct_Q, map_fctQ_decimal38Q}, true},
		{"No Sync Params fct<P>, struct<fct<Q>, list<38,Q>>", []types.FuncDefArgType{fct_P, struct_fctQ_ListDecimal38Q}, false},
		{"Sync Params fct<Q>, struct<fct<Q>, list<38,Q>>", []types.FuncDefArgType{fct_Q, struct_fctQ_ListDecimal38Q}, true},
	} {
		t.Run(td.name, func(t *testing.T) {
			if td.expectedHasSyncParams {
				require.True(t, extensions.HasSyncParams(td.params))
			} else {
				require.False(t, extensions.HasSyncParams(td.params))
			}
		})
	}
}

func TestMatchWithSyncParams(t *testing.T) {
	testFileInfos := []struct {
		path     string
		funcType parser2.TestFuncType
		numTests int
	}{
		{"tests/cases/arithmetic_decimal/bitwise_or.test", parser2.ScalarFuncType, 14},
		{"tests/cases/arithmetic_decimal/bitwise_xor.test", parser2.ScalarFuncType, 14},
		{"tests/cases/arithmetic_decimal/bitwise_and.test", parser2.ScalarFuncType, 14},
		{"tests/cases/arithmetic_decimal/sqrt_decimal.test", parser2.ScalarFuncType, 14},
		{"tests/cases/arithmetic_decimal/sum_decimal.test", parser2.ScalarFuncType, 8},
	}
	for _, testFileInfo := range testFileInfos {
		fs := substrait.GetSubstraitTestsFS()
		testFile, err := parser2.ParseTestCaseFileFromFS(fs, testFileInfo.path)
		require.NoError(t, err)
		require.NotNil(t, testFile)
		assert.Len(t, testFile.TestCases, testFileInfo.numTests)

		reg, funcRegistry := functions.NewExtensionAndFunctionRegistries(extensions.GetDefaultCollectionWithNoError())
		for _, tc := range testFile.TestCases {
			t.Run(tc.FuncName, func(t *testing.T) {
				switch tc.FuncType {
				case parser2.ScalarFuncType:
					invocation, err := tc.GetScalarFunctionInvocation(&reg, funcRegistry)
					require.NoError(t, err)
					require.Equal(t, tc.ID(), invocation.ID())
				case parser2.AggregateFuncType:
					invocation, err := tc.GetAggregateFunctionInvocation(&reg, funcRegistry)
					require.NoError(t, err)
					require.Equal(t, tc.ID(), invocation.ID())
				}
			})
		}
	}
}

func mkFuncArgList(typ types.FuncDefArgType) *types.ParameterizedListType {
	return &types.ParameterizedListType{Type: typ, Nullability: types.NullabilityRequired}
}

func mkList(typ types.Type) *types.ListType {
	return &types.ListType{Type: typ, Nullability: types.NullabilityRequired}
}

func mkFuncArgMap(kt, vt types.FuncDefArgType) *types.ParameterizedMapType {
	return &types.ParameterizedMapType{
		Nullability: types.NullabilityRequired,
		Key:         kt,
		Value:       vt,
	}
}

func mkMap(kt, vt types.Type) *types.MapType {
	return &types.MapType{
		Nullability: types.NullabilityRequired,
		Key:         kt,
		Value:       vt,
	}
}

func valArg(typ types.FuncDefArgType) extensions.ValueArg {
	return extensions.ValueArg{Value: &parser.TypeExpression{ValueType: typ}}
}

func TestFunctionVariantReturnType(t *testing.T) {
	const yaml = `---
urn: extension:x:test
scalar_functions:
  - name: "scalar"
    impls:
      - args:
          - name: key
            value: any1
          - name: value
            value: any2
        return: map<any1, any2>
aggregate_functions:
  - name: "aggregate"
    impls:
      - args:
          - name: value
            value: any1
        return: list<any1>
        decomposable: NONE
window_functions:
  - name: "window"
    impls:
      - args:
          - name: value
            value: any1
        return: struct<any1>
        decomposable: NONE
        window_type: PARTITION
`
	var collection extensions.Collection
	require.NoError(t, collection.Load(strings.NewReader(yaml)))

	scalar, ok := collection.GetScalarFunc(extensions.FunctionID{
		URN: "extension:x:test", Name: "scalar:any_any",
	})
	require.True(t, ok)
	require.Equal(t, "map<any1, any2>", scalar.ReturnType().String())

	aggregate, ok := collection.GetAggregateFunc(extensions.FunctionID{
		URN: "extension:x:test", Name: "aggregate:any",
	})
	require.True(t, ok)
	require.Equal(t, "list<any1>", aggregate.ReturnType().String())

	window, ok := collection.GetWindowFunc(extensions.FunctionID{
		URN: "extension:x:test", Name: "window:any",
	})
	require.True(t, ok)
	require.Equal(t, "struct<any1>", window.ReturnType().String())

	id := extensions.FunctionID{URN: "extension:x:test", Name: "f:any"}
	require.Nil(t, extensions.NewScalarFuncVariant(id).ReturnType())
	require.Nil(t, extensions.NewAggFuncVariant(id).ReturnType())
	require.Nil(t, extensions.NewWindowFuncVariant(id).ReturnType())
}

func TestResolveType(t *testing.T) {
	// Test TypeReference setting logic for user-defined types
	tests := []struct {
		name        string
		returnType  string
		expectedUDT bool
		urnAndType  string
	}{
		{
			name:        "user_defined_type_sets_reference",
			returnType:  "u!some_type",
			expectedUDT: true,
			urnAndType:  "some_type",
		},
		{
			name:        "regular_type_works_normally",
			returnType:  "i64",
			expectedUDT: false,
			urnAndType:  "",
		},
		{
			name:        "string_type_works_normally",
			returnType:  "string",
			expectedUDT: false,
			urnAndType:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// set up type registry
			returnType, err := parser.ParseType(tt.returnType)
			require.NoError(t, err)
			registry := extensions.NewSet()
			var expectedRef uint32
			if tt.expectedUDT {
				expectedRef = registry.GetTypeAnchor(extensions.TypeID{URN: "extension:org:item", Name: tt.urnAndType})
			}

			// call EvaluateTypeExpression to convert a FuncDefArgType to a Type
			result, err := extensions.EvaluateTypeExpression(
				"extension:org:item",
				extensions.MirrorNullability,
				returnType,
				extensions.FuncParameterList{},
				nil,
				[]types.Type{},
				registry,
			)
			require.NoError(t, err)

			// for UserDefinedType, check that the type reference matches
			if tt.expectedUDT {
				udResult, ok := result.(*types.UserDefinedType)
				require.True(t, ok, "Expected UserDefinedType")

				assert.Equal(t, expectedRef, udResult.TypeReference)
			} else {
				// otherwise, just check that the string matches
				assert.Equal(t, tt.returnType, result.String())
			}
		})
	}
}

func TestResolveTypeErrorHandling(t *testing.T) {
	// Test error propagation from EvaluateTypeExpression
	returnType, _ := parser.ParseType("u!custom_type")
	argType, _ := parser.ParseType("i64")

	// Create function parameter list that expects one argument
	funcParams := extensions.FuncParameterList{valArg(argType)}

	// Test with wrong number of arguments to trigger an error
	_, err := extensions.EvaluateTypeExpression(
		"extension:org:item",
		extensions.MirrorNullability,
		returnType,
		funcParams,
		nil,
		[]types.Type{}, // No arguments provided when one is expected
		extensions.NewSet(),
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "mismatch in number of arguments")
}

func TestValidateConstrainedAnyTypeConsistency(t *testing.T) {
	t.Run("non-variadic with matching types succeeds", func(t *testing.T) {
		// func(any1, any1) with (i32, i32)
		params := []types.FuncDefArgType{
			&types.AnyType{Name: "any1"},
			&types.AnyType{Name: "any1"},
		}
		args := []types.Type{
			&types.Int32Type{},
			&types.Int32Type{},
		}

		err := extensions.ValidateConstrainedAnyTypeConsistency(params, args, nil)
		require.NoError(t, err)
	})

	t.Run("non-variadic with mismatched types fails", func(t *testing.T) {
		// func(any1, any1) with (i32, i64)
		params := []types.FuncDefArgType{
			&types.AnyType{Name: "any1"},
			&types.AnyType{Name: "any1"},
		}
		args := []types.Type{
			&types.Int32Type{},
			&types.Int64Type{},
		}

		err := extensions.ValidateConstrainedAnyTypeConsistency(params, args, nil)
		require.Error(t, err)
		require.Contains(t, err.Error(), "type parameter any1 cannot be both i32 and i64")
	})

	t.Run("variadic with matching types succeeds", func(t *testing.T) {
		// func(any1, ...) with (i32, i32, i32)
		params := []types.FuncDefArgType{
			&types.AnyType{Name: "any1"},
		}
		args := []types.Type{
			&types.Int32Type{},
			&types.Int32Type{},
			&types.Int32Type{},
		}
		variadic := &extensions.VariadicBehavior{Min: 2}

		err := extensions.ValidateConstrainedAnyTypeConsistency(params, args, variadic)
		require.NoError(t, err)
	})

	t.Run("variadic with mismatched types fails", func(t *testing.T) {
		// func(any1, ...) with (i32, i64, i32)
		params := []types.FuncDefArgType{
			&types.AnyType{Name: "any1"},
		}
		args := []types.Type{
			&types.Int32Type{},
			&types.Int64Type{},
			&types.Int32Type{},
		}
		variadic := &extensions.VariadicBehavior{Min: 2}

		err := extensions.ValidateConstrainedAnyTypeConsistency(params, args, variadic)
		require.Error(t, err)
		require.Contains(t, err.Error(), "type parameter any1 cannot be both")
	})

	t.Run("variadic with multiple any parameters", func(t *testing.T) {
		// func(any1, any2, ...) with (i32, string, string, string)
		// any1 = i32, any2 (variadic) = string repeated
		params := []types.FuncDefArgType{
			&types.AnyType{Name: "any1"},
			&types.AnyType{Name: "any2"},
		}
		args := []types.Type{
			&types.Int32Type{},
			&types.StringType{},
			&types.StringType{},
			&types.StringType{},
		}
		variadic := &extensions.VariadicBehavior{Min: 2}

		err := extensions.ValidateConstrainedAnyTypeConsistency(params, args, variadic)
		require.NoError(t, err)
	})

	t.Run("multiple any parameters are independent", func(t *testing.T) {
		// func(any1, any2, any1, any2) with (i32, string, i32, string)
		params := []types.FuncDefArgType{
			&types.AnyType{Name: "any1"},
			&types.AnyType{Name: "any2"},
			&types.AnyType{Name: "any1"},
			&types.AnyType{Name: "any2"},
		}
		args := []types.Type{
			&types.Int32Type{},
			&types.StringType{},
			&types.Int32Type{},
			&types.StringType{},
		}

		err := extensions.ValidateConstrainedAnyTypeConsistency(params, args, nil)
		require.NoError(t, err)
	})

	t.Run("multiple any parameters can have different types", func(t *testing.T) {
		// func(any1, any2) with (i32, i64) - any1 != any2 is OK
		params := []types.FuncDefArgType{
			&types.AnyType{Name: "any1"},
			&types.AnyType{Name: "any2"},
		}
		args := []types.Type{
			&types.Int32Type{},
			&types.Int64Type{},
		}

		err := extensions.ValidateConstrainedAnyTypeConsistency(params, args, nil)
		require.NoError(t, err)
	})

	t.Run("multiple any parameters can have same concrete type", func(t *testing.T) {
		// func(any1, any2) with (i32, i32) - any1 and any2 both resolve to i32 is OK
		params := []types.FuncDefArgType{
			&types.AnyType{Name: "any1"},
			&types.AnyType{Name: "any2"},
		}
		args := []types.Type{
			&types.Int32Type{},
			&types.Int32Type{},
		}

		err := extensions.ValidateConstrainedAnyTypeConsistency(params, args, nil)
		require.NoError(t, err)
	})

	t.Run("nullability differences are ignored", func(t *testing.T) {
		// func(any1, any1) with (i32, i32?) - should match
		params := []types.FuncDefArgType{
			&types.AnyType{Name: "any1"},
			&types.AnyType{Name: "any1"},
		}
		args := []types.Type{
			&types.Int32Type{Nullability: types.NullabilityRequired},
			&types.Int32Type{Nullability: types.NullabilityNullable},
		}

		err := extensions.ValidateConstrainedAnyTypeConsistency(params, args, nil)
		require.NoError(t, err)
	})

	t.Run("nested list types with matching elements", func(t *testing.T) {
		// func(list<any1>, list<any1>) with (list<i32>, list<i32>)
		params := []types.FuncDefArgType{
			&types.ParameterizedListType{Type: &types.AnyType{Name: "any1"}},
			&types.ParameterizedListType{Type: &types.AnyType{Name: "any1"}},
		}
		args := []types.Type{
			&types.ListType{Type: &types.Int32Type{}},
			&types.ListType{Type: &types.Int32Type{}},
		}

		err := extensions.ValidateConstrainedAnyTypeConsistency(params, args, nil)
		require.NoError(t, err)
	})

	t.Run("nested list types with mismatched elements fails", func(t *testing.T) {
		// func(list<any1>, list<any1>) with (list<i32>, list<i64>)
		params := []types.FuncDefArgType{
			&types.ParameterizedListType{Type: &types.AnyType{Name: "any1"}},
			&types.ParameterizedListType{Type: &types.AnyType{Name: "any1"}},
		}
		args := []types.Type{
			&types.ListType{Type: &types.Int32Type{}},
			&types.ListType{Type: &types.Int64Type{}},
		}

		err := extensions.ValidateConstrainedAnyTypeConsistency(params, args, nil)
		require.Error(t, err)
		require.Contains(t, err.Error(), "type parameter any1 cannot be both i32 and i64")
	})

	t.Run("nested map types with matching key and value", func(t *testing.T) {
		// func(map<any1, any2>, map<any1, any2>) with (map<i32, string>, map<i32, string>)
		params := []types.FuncDefArgType{
			&types.ParameterizedMapType{
				Key:   &types.AnyType{Name: "any1"},
				Value: &types.AnyType{Name: "any2"},
			},
			&types.ParameterizedMapType{
				Key:   &types.AnyType{Name: "any1"},
				Value: &types.AnyType{Name: "any2"},
			},
		}
		args := []types.Type{
			&types.MapType{Key: &types.Int32Type{}, Value: &types.StringType{}},
			&types.MapType{Key: &types.Int32Type{}, Value: &types.StringType{}},
		}

		err := extensions.ValidateConstrainedAnyTypeConsistency(params, args, nil)
		require.NoError(t, err)
	})

	t.Run("nested map types with mismatched keys fails", func(t *testing.T) {
		// func(map<any1, any2>, map<any1, any2>) with (map<i32, string>, map<i64, string>)
		params := []types.FuncDefArgType{
			&types.ParameterizedMapType{
				Key:   &types.AnyType{Name: "any1"},
				Value: &types.AnyType{Name: "any2"},
			},
			&types.ParameterizedMapType{
				Key:   &types.AnyType{Name: "any1"},
				Value: &types.AnyType{Name: "any2"},
			},
		}
		args := []types.Type{
			&types.MapType{Key: &types.Int32Type{}, Value: &types.StringType{}},
			&types.MapType{Key: &types.Int64Type{}, Value: &types.StringType{}},
		}

		err := extensions.ValidateConstrainedAnyTypeConsistency(params, args, nil)
		require.Error(t, err)
		require.Contains(t, err.Error(), "type parameter any1 cannot be both i32 and i64")
	})

	t.Run("nested map types with mismatched values fails", func(t *testing.T) {
		// func(map<any1, any2>, map<any1, any2>) with (map<i32, string>, map<i32, i64>)
		params := []types.FuncDefArgType{
			&types.ParameterizedMapType{
				Key:   &types.AnyType{Name: "any1"},
				Value: &types.AnyType{Name: "any2"},
			},
			&types.ParameterizedMapType{
				Key:   &types.AnyType{Name: "any1"},
				Value: &types.AnyType{Name: "any2"},
			},
		}
		args := []types.Type{
			&types.MapType{Key: &types.Int32Type{}, Value: &types.StringType{}},
			&types.MapType{Key: &types.Int32Type{}, Value: &types.Int64Type{}},
		}

		err := extensions.ValidateConstrainedAnyTypeConsistency(params, args, nil)
		require.Error(t, err)
		require.Contains(t, err.Error(), "type parameter any2 cannot be both str and i64")
	})

	t.Run("nested struct types with matching fields", func(t *testing.T) {
		// func(struct<any1, any2>, struct<any1, any2>) with (struct<i32, string>, struct<i32, string>)
		params := []types.FuncDefArgType{
			&types.ParameterizedStructType{
				Types: []types.FuncDefArgType{
					&types.AnyType{Name: "any1"},
					&types.AnyType{Name: "any2"},
				},
			},
			&types.ParameterizedStructType{
				Types: []types.FuncDefArgType{
					&types.AnyType{Name: "any1"},
					&types.AnyType{Name: "any2"},
				},
			},
		}
		args := []types.Type{
			&types.StructType{Types: []types.Type{&types.Int32Type{}, &types.StringType{}}},
			&types.StructType{Types: []types.Type{&types.Int32Type{}, &types.StringType{}}},
		}

		err := extensions.ValidateConstrainedAnyTypeConsistency(params, args, nil)
		require.NoError(t, err)
	})

	t.Run("nested struct types with mismatched fields fails", func(t *testing.T) {
		// func(struct<any1, any2>, struct<any1, any2>) with (struct<i32, string>, struct<i64, string>)
		params := []types.FuncDefArgType{
			&types.ParameterizedStructType{
				Types: []types.FuncDefArgType{
					&types.AnyType{Name: "any1"},
					&types.AnyType{Name: "any2"},
				},
			},
			&types.ParameterizedStructType{
				Types: []types.FuncDefArgType{
					&types.AnyType{Name: "any1"},
					&types.AnyType{Name: "any2"},
				},
			},
		}
		args := []types.Type{
			&types.StructType{Types: []types.Type{&types.Int32Type{}, &types.StringType{}}},
			&types.StructType{Types: []types.Type{&types.Int64Type{}, &types.StringType{}}},
		}

		err := extensions.ValidateConstrainedAnyTypeConsistency(params, args, nil)
		require.Error(t, err)
		require.Contains(t, err.Error(), "type parameter any1 cannot be both i32 and i64")
	})

	t.Run("single any1 parameter is always valid", func(t *testing.T) {
		// func(any1) with (i32) - no constraint checking needed
		params := []types.FuncDefArgType{
			&types.AnyType{Name: "any1"},
		}
		args := []types.Type{
			&types.Int32Type{},
		}

		err := extensions.ValidateConstrainedAnyTypeConsistency(params, args, nil)
		require.NoError(t, err)
	})

	t.Run("no any parameters always succeeds", func(t *testing.T) {
		// func(i32, i64) with (i32, i64)
		params := []types.FuncDefArgType{
			&types.Int32Type{},
			&types.Int64Type{},
		}
		args := []types.Type{
			&types.Int32Type{},
			&types.Int64Type{},
		}

		err := extensions.ValidateConstrainedAnyTypeConsistency(params, args, nil)
		require.NoError(t, err)
	})

	t.Run("variadic with mixed types across non-variadic and variadic", func(t *testing.T) {
		// func(any1, any2, any1, ...) with (i32, string, i64, i32)
		// First any1=i32, any2=string, third any1=i64 (conflict!)
		params := []types.FuncDefArgType{
			&types.AnyType{Name: "any1"},
			&types.AnyType{Name: "any2"},
			&types.AnyType{Name: "any1"}, // This is the variadic param
		}
		args := []types.Type{
			&types.Int32Type{},
			&types.StringType{},
			&types.Int64Type{}, // Third arg tries to bind any1 to i64
			&types.Int32Type{}, // Fourth arg (variadic) tries to bind any1 to i32
		}
		variadic := &extensions.VariadicBehavior{Min: 1}

		err := extensions.ValidateConstrainedAnyTypeConsistency(params, args, variadic)
		require.Error(t, err)
		require.Contains(t, err.Error(), "type parameter any1 cannot be both")
	})

	t.Run("string vs int mismatch", func(t *testing.T) {
		// func(any1, any1) with (string, i32)
		params := []types.FuncDefArgType{
			&types.AnyType{Name: "any1"},
			&types.AnyType{Name: "any1"},
		}
		args := []types.Type{
			&types.StringType{},
			&types.Int32Type{},
		}

		err := extensions.ValidateConstrainedAnyTypeConsistency(params, args, nil)
		require.Error(t, err)
		require.Contains(t, err.Error(), "type parameter any1 cannot be both")
	})

	t.Run("plain any should allow different types", func(t *testing.T) {
		// func(any, any, any) with (i32, string, fp64)
		params := []types.FuncDefArgType{
			&types.AnyType{Name: "any"},
			&types.AnyType{Name: "any"},
			&types.AnyType{Name: "any"},
		}
		args := []types.Type{
			&types.Int32Type{},
			&types.StringType{},
			&types.Float64Type{},
		}

		err := extensions.ValidateConstrainedAnyTypeConsistency(params, args, nil)
		require.NoError(t, err, "plain 'any' should allow any combination of types")
	})

	t.Run("mixed any and any1 should be independent", func(t *testing.T) {
		// func(any, any1, any1) with (i32, string, string) - any is unconstrained, any1 must match
		params := []types.FuncDefArgType{
			&types.AnyType{Name: "any"},
			&types.AnyType{Name: "any1"},
			&types.AnyType{Name: "any1"},
		}
		args := []types.Type{
			&types.Int32Type{},
			&types.StringType{},
			&types.StringType{},
		}

		err := extensions.ValidateConstrainedAnyTypeConsistency(params, args, nil)
		require.NoError(t, err, "plain 'any' should be independent from any1")
	})

	t.Run("mixed any and any1 with any1 mismatch should fail", func(t *testing.T) {
		// func(any, any1, any1) with (i32, string, i64) - any1 mismatch should fail
		params := []types.FuncDefArgType{
			&types.AnyType{Name: "any"},
			&types.AnyType{Name: "any1"},
			&types.AnyType{Name: "any1"},
		}
		args := []types.Type{
			&types.Int32Type{},
			&types.StringType{},
			&types.Int64Type{},
		}

		err := extensions.ValidateConstrainedAnyTypeConsistency(params, args, nil)
		require.Error(t, err, "any1 should still enforce consistency")
		require.Contains(t, err.Error(), "type parameter any1 cannot be both")
	})

	t.Run("nested list<any> should be unconstrained", func(t *testing.T) {
		// func(list<any>, list<any>) with (list<i32>, list<string>)
		params := []types.FuncDefArgType{
			&types.ParameterizedListType{Type: &types.AnyType{Name: "any"}},
			&types.ParameterizedListType{Type: &types.AnyType{Name: "any"}},
		}
		args := []types.Type{
			&types.ListType{Type: &types.Int32Type{}},
			&types.ListType{Type: &types.StringType{}},
		}

		err := extensions.ValidateConstrainedAnyTypeConsistency(params, args, nil)
		require.NoError(t, err, "nested plain 'any' in lists should be unconstrained")
	})

	t.Run("variadic plain any should allow different types", func(t *testing.T) {
		// func(any, ...) with (i32, string, fp64)
		params := []types.FuncDefArgType{
			&types.AnyType{Name: "any"},
		}
		args := []types.Type{
			&types.Int32Type{},
			&types.StringType{},
			&types.Float64Type{},
		}
		variadic := &extensions.VariadicBehavior{Min: 1}

		err := extensions.ValidateConstrainedAnyTypeConsistency(params, args, variadic)
		require.NoError(t, err, "variadic plain 'any' should allow different types")
	})

	t.Run("complex mix with nested constraints", func(t *testing.T) {
		// func(list<any>,  any1,   map<any,  any2>, list<any1>,   any2) with
		//      (list<i32>, string, map<bool, fp64>, list<string>, fp64)
		// - any1 = string
		// - any2 = fp64
		params := []types.FuncDefArgType{
			&types.ParameterizedListType{Type: &types.AnyType{Name: "any"}},
			&types.AnyType{Name: "any1"},
			&types.ParameterizedMapType{
				Key:   &types.AnyType{Name: "any"},
				Value: &types.AnyType{Name: "any2"},
			},
			&types.ParameterizedListType{Type: &types.AnyType{Name: "any1"}},
			&types.AnyType{Name: "any2"},
		}
		args := []types.Type{
			&types.ListType{Type: &types.Int32Type{}},
			&types.StringType{},
			&types.MapType{Key: &types.BooleanType{}, Value: &types.Float64Type{}},
			&types.ListType{Type: &types.StringType{}},
			&types.Float64Type{},
		}

		err := extensions.ValidateConstrainedAnyTypeConsistency(params, args, nil)
		require.NoError(t, err, "nested plain 'any' should be independent while any1 and any2 enforce consistency")
	})

	t.Run("complex mix with nested any1 mismatch should fail", func(t *testing.T) {
		// func(list<any>, any1,   map<any,  any2>, list<any1>, any2) with
		//     (list<i32>, string, map<bool, fp64>, list<i64>,  fp64)
		// Should fail because list<any1> expects list<string> but got list<i64>
		params := []types.FuncDefArgType{
			&types.ParameterizedListType{Type: &types.AnyType{Name: "any"}},
			&types.AnyType{Name: "any1"},
			&types.ParameterizedMapType{
				Key:   &types.AnyType{Name: "any"},
				Value: &types.AnyType{Name: "any2"},
			},
			&types.ParameterizedListType{Type: &types.AnyType{Name: "any1"}},
			&types.AnyType{Name: "any2"},
		}
		args := []types.Type{
			&types.ListType{Type: &types.Int32Type{}},
			&types.StringType{},
			&types.MapType{Key: &types.BooleanType{}, Value: &types.Float64Type{}},
			&types.ListType{Type: &types.Int64Type{}}, // Mismatch: should be string
			&types.Float64Type{},
		}

		err := extensions.ValidateConstrainedAnyTypeConsistency(params, args, nil)
		require.Error(t, err, "nested any1 mismatch should fail")
		require.Contains(t, err.Error(), "type parameter any1 cannot be both")
	})
}
