package plan

import (
	"testing"

	"github.com/stretchr/testify/assert"
	substraitgo "github.com/substrait-io/substrait-go/v10"
	"github.com/substrait-io/substrait-go/v10/types"
)

func TestRejectsMismatchedRootNames(t *testing.T) {
	b := NewBuilderDefault()
	scan := b.NamedScan([]string{"test"}, types.NamedStruct{
		Names: []string{"a", "b"},
		Struct: types.StructType{
			Nullability: types.NullabilityRequired,
			Types:       []types.Type{&types.Int64Type{}, &types.StringType{}},
		},
	})
	_, err := b.Plan(scan, []string{"only_one"})
	assert.ErrorIs(t, err, substraitgo.ErrInvalidRel)
	assert.ErrorContains(t, err, "1 output name(s) but the output schema requires 2")
}
