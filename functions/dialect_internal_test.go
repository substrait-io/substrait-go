// SPDX-License-Identifier: Apache-2.0

package functions

import (
	"testing"

	"github.com/stretchr/testify/assert"
	substraitgo "github.com/substrait-io/substrait-go/v9"
	"github.com/substrait-io/substrait-go/v9/extensions"
)

func TestLocalizeFunctionVariantsRejectsMissingVariant(t *testing.T) {
	id := extensions.FunctionID{Name: "missing:i64"}
	functionInfos := map[extensions.FunctionID]*dialectFunctionInfo{
		id: {ID: id, Name: "missing", LocalName: "missing"},
	}

	_, err := makeLocalFunctionVariantMapAndSlice(functionInfos,
		func(string) []*extensions.ScalarFunctionVariant { return nil },
		newLocalScalarFunctionVariant)

	assert.ErrorIs(t, err, substraitgo.ErrInvalidDialect)
	assert.ErrorContains(t, err, "no scalar function variant found")
}

func TestLocalizeFunctionVariantsRejectsUnprocessedCachedName(t *testing.T) {
	first := extensions.FunctionID{Name: "first:i64"}
	second := extensions.FunctionID{Name: "second:i64"}
	functionInfos := map[extensions.FunctionID]*dialectFunctionInfo{
		first:  {ID: first, Name: "first", LocalName: "second"},
		second: {ID: second, Name: "second", LocalName: "first"},
	}

	_, err := makeLocalFunctionVariantMapAndSlice(functionInfos,
		func(name string) []*extensions.ScalarFunctionVariant {
			return []*extensions.ScalarFunctionVariant{
				extensions.NewScalarFuncVariant(extensions.FunctionID{Name: name + ":i64"}),
			}
		}, newLocalScalarFunctionVariant)

	assert.ErrorIs(t, err, substraitgo.ErrInvalidDialect)
	assert.ErrorContains(t, err, "no scalar function variant found")
}
