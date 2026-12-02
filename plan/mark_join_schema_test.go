// SPDX-License-Identifier: Apache-2.0

package plan

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/substrait-io/substrait-go/v10/expr"
	"github.com/substrait-io/substrait-go/v10/types"
)

func TestMarkJoinOutputSchema(t *testing.T) {
	requiredInt := &types.Int64Type{Nullability: types.NullabilityRequired}
	nullableInt := &types.Int64Type{Nullability: types.NullabilityNullable}
	requiredString := &types.StringType{Nullability: types.NullabilityRequired}
	nullableString := &types.StringType{Nullability: types.NullabilityNullable}
	mark := &types.BooleanType{Nullability: types.NullabilityNullable}
	builder := NewBuilderDefault()
	left := builder.NamedScan([]string{"left"}, types.NamedStruct{
		Names: []string{"number", "text"},
		Struct: types.StructType{
			Nullability: types.NullabilityRequired,
			Types:       []types.Type{requiredInt, nullableString},
		},
	})
	right := builder.NamedScan([]string{"right"}, types.NamedStruct{
		Names: []string{"number", "text"},
		Struct: types.StructType{
			Nullability: types.NullabilityRequired,
			Types:       []types.Type{nullableInt, requiredString},
		},
	})

	for _, tc := range []struct {
		name     string
		joinType JoinType
		want     []types.Type
	}{
		{"left mark retains left fields", JoinTypeLeftMark, []types.Type{requiredInt, nullableString, mark}},
		{"right mark retains right fields", JoinTypeRightMark, []types.Type{nullableInt, requiredString, mark}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			join := NewJoinRel(left, right, tc.joinType, expr.NewPrimitiveLiteral(true, false), nil, RelCommon{}, nil)
			assert.Equal(t, tc.want, join.RecordType().Types())
		})
	}
}

func TestMarkJoinEmitSelectsMarkBeforeInputField(t *testing.T) {
	requiredInt := &types.Int64Type{Nullability: types.NullabilityRequired}
	requiredString := &types.StringType{Nullability: types.NullabilityRequired}
	mark := &types.BooleanType{Nullability: types.NullabilityNullable}
	builder := NewBuilderDefault()
	left := builder.NamedScan([]string{"left"}, types.NamedStruct{
		Names: []string{"number", "text"},
		Struct: types.StructType{
			Nullability: types.NullabilityRequired,
			Types:       []types.Type{requiredInt, requiredString},
		},
	})
	right := builder.NamedScan([]string{"right"}, types.NamedStruct{
		Names: []string{"text", "number"},
		Struct: types.StructType{
			Nullability: types.NullabilityRequired,
			Types:       []types.Type{requiredString, requiredInt},
		},
	})
	const firstInputField, markField = 0, 2
	common := NewRelCommon(nil, []int32{markField, firstInputField}, nil)

	for _, tc := range []struct {
		name       string
		joinType   JoinType
		wantDirect []types.Type
		wantEmit   []types.Type
	}{
		{
			name:       "left mark",
			joinType:   JoinTypeLeftMark,
			wantDirect: []types.Type{requiredInt, requiredString, mark},
			wantEmit:   []types.Type{mark, requiredInt},
		},
		{
			name:       "right mark",
			joinType:   JoinTypeRightMark,
			wantDirect: []types.Type{requiredString, requiredInt, mark},
			wantEmit:   []types.Type{mark, requiredString},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			join := NewJoinRel(left, right, tc.joinType, expr.NewPrimitiveLiteral(true, false), nil, common, nil)
			assert.Equal(t, tc.wantDirect, join.DirectOutputSchema().Types())
			assert.Equal(t, tc.wantEmit, join.RecordType().Types())
		})
	}
}

func TestMarkJoinDoesNotOverwriteInputBackingArray(t *testing.T) {
	child := &types.Int64Type{Nullability: types.NullabilityRequired}
	nested := &types.StructType{Nullability: types.NullabilityRequired, Types: []types.Type{child}}
	unusedField := &types.StringType{Nullability: types.NullabilityRequired}
	mark := &types.BooleanType{Nullability: types.NullabilityNullable}

	for _, joinType := range []JoinType{JoinTypeLeftMark, JoinTypeRightMark} {
		t.Run(joinType.String(), func(t *testing.T) {
			backingArray := []types.Type{nested, unusedField}
			// Appending in place to this input would overwrite unusedField.
			inputFields := backingArray[:1]
			input := &fakeRel{outputType: *types.NewRecordTypeFromTypes(inputFields)}
			join := NewJoinRel(input, input, joinType, expr.NewPrimitiveLiteral(true, false), nil, RelCommon{}, nil)

			assert.Equal(t, []types.Type{nested, mark}, join.RecordType().Types())
			assert.Equal(t, []types.Type{nested, unusedField}, backingArray)
			assert.Equal(t, types.NullabilityRequired, nested.Nullability)
			assert.Equal(t, types.NullabilityRequired, child.Nullability)
		})
	}
}

func TestOuterJoinPreservesUnresolvedFields(t *testing.T) {
	requiredInt := &types.Int64Type{Nullability: types.NullabilityRequired}
	nullableInt := &types.Int64Type{Nullability: types.NullabilityNullable}
	requiredString := &types.StringType{Nullability: types.NullabilityRequired}
	nullableString := &types.StringType{Nullability: types.NullabilityNullable}
	left := &fakeRel{outputType: *types.NewRecordTypeFromTypes([]types.Type{nil, requiredInt})}
	right := &fakeRel{outputType: *types.NewRecordTypeFromTypes([]types.Type{requiredString, nil})}

	for _, tc := range []struct {
		name     string
		joinType JoinType
		want     []types.Type
	}{
		{"left join", JoinTypeLeft, []types.Type{nil, requiredInt, nullableString, nil}},
		{"right join", JoinTypeRight, []types.Type{nil, nullableInt, requiredString, nil}},
		{"full outer join", JoinTypeOuter, []types.Type{nil, nullableInt, nullableString, nil}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			join := NewJoinRel(left, right, tc.joinType, expr.NewPrimitiveLiteral(true, false), nil, RelCommon{}, nil)

			assert.Equal(t, tc.want, join.DirectOutputSchema().Types())
			assert.Equal(t, []types.Type{nil, requiredInt}, left.RecordType().Types())
			assert.Equal(t, []types.Type{requiredString, nil}, right.RecordType().Types())
		})
	}
}
