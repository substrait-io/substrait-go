// SPDX-License-Identifier: Apache-2.0

package plan_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	substraitgo "github.com/substrait-io/substrait-go/v9"
	"github.com/substrait-io/substrait-go/v9/plan"
	"github.com/substrait-io/substrait-go/v9/types"
)

func setScan(fields ...types.Type) plan.Rel {
	names := make([]string, len(fields))
	for i := range names {
		names[i] = "field"
	}
	return plan.NewBuilderDefault().NamedScan([]string{"table"}, types.NamedStruct{
		Names:  names,
		Struct: types.StructType{Nullability: types.NullabilityRequired, Types: fields},
	})
}

func TestSetOutputNullability(t *testing.T) {
	r := &types.Int64Type{Nullability: types.NullabilityRequired}
	n := &types.Int64Type{Nullability: types.NullabilityNullable}

	// Each column is one combination from the spec's three-input example.
	inputs := []plan.Rel{
		setScan(r, r, r, r, n, n, n, n),
		setScan(r, r, n, n, r, r, n, n),
		setScan(r, n, r, n, r, n, r, n),
	}
	for _, tc := range []struct {
		op   plan.SetOp
		want []types.Type
	}{
		{op: plan.SetOpMinusPrimary, want: []types.Type{r, r, r, r, n, n, n, n}},
		{op: plan.SetOpMinusPrimaryAll, want: []types.Type{r, r, r, r, n, n, n, n}},
		{op: plan.SetOpMinusMultiset, want: []types.Type{r, r, r, r, n, n, n, n}},
		{op: plan.SetOpIntersectionPrimary, want: []types.Type{r, r, r, r, r, n, n, n}},
		{op: plan.SetOpIntersectionMultiset, want: []types.Type{r, r, r, r, r, r, r, n}},
		{op: plan.SetOpIntersectionMultisetAll, want: []types.Type{r, r, r, r, r, r, r, n}},
		{op: plan.SetOpUnionDistinct, want: []types.Type{r, n, n, n, n, n, n, n}},
		{op: plan.SetOpUnionAll, want: []types.Type{r, n, n, n, n, n, n, n}},
	} {
		t.Run(tc.op.String(), func(t *testing.T) {
			rel, err := plan.NewBuilderDefault().Set(tc.op, inputs...)
			require.NoError(t, err)
			assert.Equal(t, tc.want, rel.RecordType().Types())
		})
	}
}

func TestSetOutputWithUnresolvedFields(t *testing.T) {
	required := &types.Int64Type{Nullability: types.NullabilityRequired}
	nullable := &types.Int64Type{Nullability: types.NullabilityNullable}
	for _, tc := range []struct {
		op     plan.SetOp
		inputs []plan.Rel
		want   []types.Type
	}{
		{
			op:     plan.SetOpUnionAll,
			inputs: []plan.Rel{setScan(nil, required), setScan(nullable, nullable)},
			want:   []types.Type{nil, nullable},
		},
		{
			op:     plan.SetOpIntersectionMultiset,
			inputs: []plan.Rel{setScan(nullable, nullable), setScan(nil, required)},
			want:   []types.Type{nullable, required},
		},
	} {
		t.Run(tc.op.String(), func(t *testing.T) {
			rel := plan.NewSetRel(tc.inputs, tc.op, plan.RelCommon{}, nil)
			assert.Equal(t, tc.want, rel.RecordType().Types())
		})
	}
}

func TestUnionNullabilityWithUndecodedExtension(t *testing.T) {
	required := &types.Int64Type{Nullability: types.NullabilityRequired}
	nullable := &types.Int64Type{Nullability: types.NullabilityNullable}
	extension := plan.NewExtensionLeafRel(plan.NewUndecodedExtension(nil), plan.RelCommon{})
	inputs := []plan.Rel{setScan(required, required), extension, setScan(nullable, required)}

	for _, op := range []plan.SetOp{plan.SetOpUnionAll, plan.SetOpUnionDistinct} {
		t.Run(op.String(), func(t *testing.T) {
			rel := plan.NewSetRel(inputs, op, plan.RelCommon{}, nil)
			assert.Equal(t, []types.Type{nullable, required}, rel.RecordType().Types())
		})
	}
}

func TestSetRemapsDerivedSchema(t *testing.T) {
	r := &types.Int64Type{Nullability: types.NullabilityRequired}
	n := &types.Int64Type{Nullability: types.NullabilityNullable}
	primary := setScan(r, r)
	rel := plan.NewSetRel([]plan.Rel{primary, setScan(r, n)}, plan.SetOpUnionAll, plan.RelCommon{}, nil)

	remapped, err := rel.Remap(1, 0)
	require.NoError(t, err)
	assert.Equal(t, []types.Type{n, r}, remapped.RecordType().Types())
	assert.Equal(t, []types.Type{r, r}, primary.RecordType().Types())
}

func TestSetInputTypeCompatibility(t *testing.T) {
	r := types.NullabilityRequired
	n := types.NullabilityNullable
	for _, tc := range []struct {
		name        string
		left, right []types.Type
	}{
		{"different kinds", []types.Type{&types.Int64Type{Nullability: r}}, []types.Type{&types.Int32Type{Nullability: n}}},
		{"different widths", []types.Type{&types.Int64Type{Nullability: r}}, nil},
		{"different variations", []types.Type{&types.Int64Type{Nullability: r, TypeVariationRef: 1}}, []types.Type{&types.Int64Type{Nullability: n, TypeVariationRef: 2}}},
		{"different decimal precision", []types.Type{&types.DecimalType{Precision: 10, Scale: 2, Nullability: r}}, []types.Type{&types.DecimalType{Precision: 11, Scale: 2, Nullability: n}}},
		{"different nested fields", []types.Type{&types.ListType{Type: &types.Int64Type{Nullability: r}, Nullability: r}}, []types.Type{&types.ListType{Type: &types.Int64Type{Nullability: n}, Nullability: n}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := plan.NewBuilderDefault().Set(plan.SetOpUnionAll, setScan(tc.left...), setScan(tc.right...))
			assert.ErrorIs(t, err, substraitgo.ErrInvalidRel)
		})
	}
}

func TestSetPreservesNestedFields(t *testing.T) {
	child := &types.Int64Type{Nullability: types.NullabilityRequired}
	field := &types.StructType{Nullability: types.NullabilityRequired, Types: []types.Type{child}}
	rel, err := plan.NewBuilderDefault().Set(plan.SetOpUnionAll,
		setScan(field), setScan(field.WithNullability(types.NullabilityNullable)))
	require.NoError(t, err)
	assert.Equal(t, field.WithNullability(types.NullabilityNullable), rel.RecordType().Types()[0])
	assert.Equal(t, types.NullabilityRequired, field.Nullability)
	assert.Equal(t, types.NullabilityRequired, child.Nullability)
}
