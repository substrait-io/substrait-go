// SPDX-License-Identifier: Apache-2.0

package plan

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/substrait-io/substrait-go/v10/types"
)

func TestNullableRecordTypePreservesNestedFields(t *testing.T) {
	child := &types.Int64Type{Nullability: types.NullabilityRequired}
	nested := &types.StructType{Nullability: types.NullabilityRequired, Types: []types.Type{child}}
	input := types.NewRecordTypeFromTypes([]types.Type{nested})
	want := []types.Type{&types.StructType{
		Nullability: types.NullabilityNullable,
		Types:       []types.Type{&types.Int64Type{Nullability: types.NullabilityRequired}},
	}}

	output := nullableRecordType(*input)

	assert.Equal(t, want, output.Types())
	assert.Equal(t, []types.Type{nested}, input.Types())
	assert.Equal(t, types.NullabilityRequired, nested.Nullability)
	assert.Equal(t, types.NullabilityRequired, child.Nullability)
}

func TestNullableRecordTypePreservesUnresolvedFields(t *testing.T) {
	requiredInt := &types.Int64Type{Nullability: types.NullabilityRequired}
	nullableInt := &types.Int64Type{Nullability: types.NullabilityNullable}
	input := types.NewRecordTypeFromTypes([]types.Type{nil, requiredInt, nil})

	output := nullableRecordType(*input)

	assert.Equal(t, []types.Type{nil, nullableInt, nil}, output.Types())
	assert.Equal(t, []types.Type{nil, requiredInt, nil}, input.Types())
}
