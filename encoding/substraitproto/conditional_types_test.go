// SPDX-License-Identifier: Apache-2.0

package substraitproto

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/substrait-io/substrait-go/v9/expr"
	"github.com/substrait-io/substrait-go/v9/types"
)

func TestDecodedConditionalTypeFindsKnownBranch(t *testing.T) {
	value := expr.NewPrimitiveLiteral(int32(1), false)
	condition := expr.NewPrimitiveLiteral(true, false)
	outerRef := expr.NewFieldReference(expr.OuterReference(1), expr.NewStructFieldRef(0), nil)
	ifThen := expr.NewIfThenFromParts([]expr.IfThenPair{{If: condition, Then: value}}, outerRef)
	switchExpr := expr.NewSwitchExprFromParts(value, []struct {
		If   expr.Literal
		Then expr.Expression
	}{{If: value, Then: ifThen}}, outerRef)

	require.Equal(t, value.GetType(), decodedConditionalType(ifThen))
	require.Equal(t, value.GetType(), decodedConditionalType(switchExpr))
}

func TestDecodedConditionalTypeDefersIncompleteComposite(t *testing.T) {
	outerRef := expr.NewFieldReference(expr.OuterReference(1), expr.NewStructFieldRef(0), nil)
	lambdaRef := expr.NewFieldReference(expr.LambdaParameterReference{}, expr.NewStructFieldRef(0), nil)
	key := expr.NewPrimitiveLiteral("key", false)
	results := map[string]expr.Expression{
		"struct with a list": &expr.StructExpr{
			Fields: []expr.Expression{expr.NewListExpr(false, outerRef)},
		},
		"map": &expr.MapExpr{
			KeyValues: []struct{ Key, Value expr.Expression }{{Key: key, Value: outerRef}},
		},
		"lambda": &expr.Lambda{
			Parameters: &types.StructType{Nullability: types.NullabilityRequired, Types: []types.Type{key.GetType()}},
			Body:       lambdaRef,
		},
	}

	for name, result := range results {
		t.Run(name, func(t *testing.T) {
			require.Nil(t, decodedConditionalType(result))
		})
	}
}

func TestDecodedConditionalTypeUsesKnownComposite(t *testing.T) {
	value := expr.NewPrimitiveLiteral(int32(1), false)
	key := expr.NewPrimitiveLiteral("key", false)
	results := map[string]expr.Expression{
		"struct with a list": &expr.StructExpr{
			Nullable:         true,
			TypeVariationRef: 4,
			Fields:           []expr.Expression{expr.NewListExpr(false, value)},
		},
		"map": &expr.MapExpr{
			Nullable:         true,
			TypeVariationRef: 4,
			KeyValues:        []struct{ Key, Value expr.Expression }{{Key: key, Value: value}},
		},
		"lambda": &expr.Lambda{
			Parameters: &types.StructType{Nullability: types.NullabilityRequired, Types: []types.Type{key.GetType()}},
			Body:       value,
		},
	}

	for name, result := range results {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, result.GetType(), decodedConditionalType(result))
		})
	}
}

func TestIsCompleteTypeChecksNestedParameters(t *testing.T) {
	list := &types.ListType{Type: &types.StructType{Types: []types.Type{nil}}}

	require.False(t, isCompleteType(list))
}

func TestIsCompleteTypeChecksUserDefinedTypeParameters(t *testing.T) {
	param := &types.DataTypeParameter{Type: &types.ListType{}}
	userType := &types.UserDefinedType{TypeReference: 1, TypeParameters: []types.TypeParam{param}}

	require.False(t, isCompleteType(userType))
}
