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
	result := &expr.StructExpr{Fields: []expr.Expression{expr.NewListExpr(false, outerRef)}}

	require.Nil(t, decodedConditionalType(result))
}

func TestDecodedConditionalTypeUsesKnownComposite(t *testing.T) {
	value := expr.NewPrimitiveLiteral(int32(1), false)
	result := &expr.StructExpr{
		Nullable:         true,
		TypeVariationRef: 4,
		Fields:           []expr.Expression{expr.NewListExpr(false, value)},
	}

	require.Equal(t, result.GetType(), decodedConditionalType(result))
}

func TestIsCompleteTypeChecksNestedParameters(t *testing.T) {
	list := &types.ListType{Type: &types.StructType{Types: []types.Type{nil}}}

	require.False(t, isCompleteType(list))
}
