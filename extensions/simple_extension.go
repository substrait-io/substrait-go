// SPDX-License-Identifier: Apache-2.0

package extensions

import (
	"fmt"
	"strings"

	"github.com/substrait-io/substrait-go/v10/types"
	"github.com/substrait-io/substrait-go/v10/types/parser"
)

type ParamType string

const (
	ParamDataType ParamType = "dataType"
	ParamBool     ParamType = "boolean"
	ParamInteger  ParamType = "integer"
	ParamEnum     ParamType = "enumeration"
	ParamString   ParamType = "string"
)

type TypeParamDef struct {
	Name        string
	Description string
	Type        ParamType
	Min         int
	Max         int
	Options     []string
	Optional    bool
}

// should be either a string or map[string]any
type TypeDef any

type Type struct {
	Name       string
	Variadic   bool
	Structure  TypeDef `yaml:",omitempty"`
	Parameters []TypeParamDef
	Metadata   map[string]any `yaml:"metadata,omitempty"`
}

type TypeVariationFunctions string

const (
	TypeVariationInheritsFuncs TypeVariationFunctions = "INHERITS"
	TypeVariationSeparateFuncs TypeVariationFunctions = "SEPARATE"
	EnumTypeString                                    = "req"
)

type TypeVariation struct {
	Name        string
	Parent      string
	Description string
	Functions   TypeVariationFunctions
}

// FuncParameter is an argument of a function in its function definition
type FuncParameter interface {
	toTypeString() string
	argumentMarker() // unexported marker method
	GetTypeExpression() types.FuncDefArgType
}

type EnumArg struct {
	Name        string `yaml:",omitempty"`
	Description string `yaml:",omitempty"`
	Options     []string
}

func (EnumArg) toTypeString() string {
	return EnumTypeString
}

func (v EnumArg) argumentMarker() {}

func (v EnumArg) GetTypeExpression() types.FuncDefArgType {
	return &types.EnumType{Name: v.Name, Options: v.Options}
}

type ValueArg struct {
	Name        string `yaml:",omitempty"`
	Description string `yaml:",omitempty"`
	Value       *parser.TypeExpression
	Constant    bool `yaml:",omitempty"`
}

func (v ValueArg) toTypeString() string {
	return v.Value.ValueType.ShortString()
}

func (v ValueArg) argumentMarker() {}

func (v ValueArg) GetTypeExpression() types.FuncDefArgType {
	return v.Value.ValueType
}

type TypeArg struct {
	Name        string `yaml:",omitempty"`
	Description string `yaml:",omitempty"`
	Type        *parser.TypeExpression
}

func (TypeArg) toTypeString() string { return "type" }

func (v TypeArg) argumentMarker() {}

func (v TypeArg) GetTypeExpression() types.FuncDefArgType {
	return v.Type.ValueType
}

type FuncParameterList []FuncParameter

func (a *FuncParameterList) UnmarshalYAML(fn func(interface{}) error) error {
	var args []map[string]any
	if err := fn(&args); err != nil {
		return err
	}

	*a = make(FuncParameterList, len(args))
	for i, arg := range args {
		var (
			name, desc string
		)
		if n, ok := arg["name"]; ok {
			name, ok = n.(string)
			if !ok {
				return fmt.Errorf("args[%d].name: expected string, got %T", i, n)
			}
		}
		if d, ok := arg["description"]; ok {
			desc, ok = d.(string)
			if !ok {
				return fmt.Errorf("args[%d].description: expected string, got %T", i, d)
			}
		}

		if opt, ok := arg["options"]; ok {
			vals, ok := opt.([]any)
			if !ok {
				return fmt.Errorf("args[%d].options: expected list, got %T", i, opt)
			}
			if len(vals) == 0 {
				return fmt.Errorf("args[%d].options: expected at least one option", i)
			}
			values := make([]string, len(vals))
			for j, v := range vals {
				values[j], ok = v.(string)
				if !ok {
					return fmt.Errorf("args[%d].options[%d]: expected string, got %T", i, j, v)
				}
			}
			(*a)[i] = EnumArg{
				Name:        name,
				Description: desc,
				Options:     values,
			}
		} else if val, ok := arg["value"]; ok {
			var constant bool
			if c, ok := arg["constant"]; ok {
				constant, ok = c.(bool)
				if !ok {
					return fmt.Errorf("args[%d].constant: expected bool, got %T", i, c)
				}
			}

			value, ok := val.(string)
			if !ok {
				return fmt.Errorf("args[%d].value: expected string, got %T", i, val)
			}
			valueType, err := parser.ParseType(value)
			if err != nil {
				return fmt.Errorf("args[%d].value: %w", i, err)
			}
			(*a)[i] = ValueArg{
				Name:        name,
				Description: desc,
				Value:       &parser.TypeExpression{ValueType: valueType},
				Constant:    constant,
			}

		} else if typ, ok := arg["type"]; ok {
			typeString, ok := typ.(string)
			if !ok {
				return fmt.Errorf("args[%d].type: expected string, got %T", i, typ)
			}
			valueType, err := parser.ParseType(typeString)
			if err != nil {
				return fmt.Errorf("args[%d].type: %w", i, err)
			}
			(*a)[i] = TypeArg{
				Name:        name,
				Description: desc,
				Type:        &parser.TypeExpression{ValueType: valueType},
			}
		} else {
			return fmt.Errorf("args[%d]: expected one of options, value or type", i)
		}
	}

	return nil
}

type Option struct {
	Description string `yaml:",omitempty"`
	Values      []string
}

type ParameterConsistency string

const (
	ConsistentParams   ParameterConsistency = "CONSISTENT"
	InconsistentParams ParameterConsistency = "INCONSISTENT"
)

type NullabilityHandling string

const (
	MirrorNullability         NullabilityHandling = "MIRROR"
	DeclaredOutputNullability NullabilityHandling = "DECLARED_OUTPUT"
	DiscreteNullability       NullabilityHandling = "DISCRETE"
)

type VariadicBehavior struct {
	Min                  int                  `yaml:",omitempty"`
	Max                  int                  `yaml:",omitempty"`
	ParameterConsistency ParameterConsistency `yaml:"parameterConsistency,omitempty" default:"CONSISTENT"`
}

func (v *VariadicBehavior) IsValidArgumentCount(count int) bool {
	return v != nil && count >= v.Min && (count <= v.Max || v.Max == 0)
}

func (v *VariadicBehavior) IsValidArgumentPosition(index int) bool {
	return v != nil && index >= 0 && (index <= v.Max || v.Max == 0)
}

type Function interface {
	ResolveURN(urn string) []FunctionVariant
}

type ScalarFunctionImpl struct {
	Args             FuncParameterList      `yaml:",omitempty"`
	Options          map[string]Option      `yaml:",omitempty"`
	Variadic         *VariadicBehavior      `yaml:",omitempty"`
	SessionDependent bool                   `yaml:"sessionDependent,omitempty"`
	Deterministic    bool                   `yaml:",omitempty"`
	Nullability      NullabilityHandling    `yaml:",omitempty" default:"MIRROR"`
	Return           *parser.TypeExpression `yaml:",omitempty"`
	Implementation   map[string]string      `yaml:",omitempty"`
}

func (s *ScalarFunctionImpl) signatureKey() string {
	return signatureKey(s.Args)
}

func signatureKey(args FuncParameterList) string {
	var b strings.Builder
	for i, a := range args {
		if i != 0 {
			b.WriteByte('_')
		}
		b.WriteString(a.toTypeString())
	}
	return b.String()
}

type ScalarFunction struct {
	Name        string               `yaml:",omitempty"`
	Description string               `yaml:",omitempty,flow"`
	Impls       []ScalarFunctionImpl `yaml:",omitempty"`
	Metadata    map[string]any       `yaml:"metadata,omitempty"`
}

// UnmarshalYAML decodes a ScalarFunction and applies the Substrait default
// for omitted deterministic values.
func (s *ScalarFunction) UnmarshalYAML(fn func(interface{}) error) error {
	type rawImpl struct {
		ScalarFunctionImpl `yaml:",inline"`
		Deterministic      *bool `yaml:"deterministic,omitempty"`
	}
	type rawFn struct {
		Name        string         `yaml:",omitempty"`
		Description string         `yaml:",omitempty,flow"`
		Impls       []rawImpl      `yaml:",omitempty"`
		Metadata    map[string]any `yaml:"metadata,omitempty"`
	}
	var aux rawFn
	if err := fn(&aux); err != nil {
		return err
	}
	s.Name = aux.Name
	s.Description = aux.Description
	s.Metadata = aux.Metadata
	s.Impls = make([]ScalarFunctionImpl, len(aux.Impls))
	for i, ri := range aux.Impls {
		s.Impls[i] = ri.ScalarFunctionImpl
		if ri.Deterministic != nil {
			s.Impls[i].Deterministic = *ri.Deterministic
		} else {
			s.Impls[i].Deterministic = true
		}
	}
	return nil
}

func (s *ScalarFunction) GetVariants(urn string) []*ScalarFunctionVariant {
	out := make([]*ScalarFunctionVariant, len(s.Impls))
	for i, impl := range s.Impls {
		out[i] = &ScalarFunctionVariant{
			name:        s.Name,
			description: s.Description,
			urn:         urn,
			impl:        impl,
			metadata:    s.Metadata,
		}
	}
	return out
}

func (s *ScalarFunction) ResolveURN(urn string) []FunctionVariant {
	out := make([]FunctionVariant, len(s.Impls))
	for i, impl := range s.Impls {
		out[i] = &ScalarFunctionVariant{
			name:        s.Name,
			description: s.Description,
			urn:         urn,
			impl:        impl,
			metadata:    s.Metadata,
		}
	}
	return out
}

type DecomposeType string

const (
	DecomposeNone DecomposeType = "NONE"
	DecomposeOne  DecomposeType = "ONE"
	DecomposeMany DecomposeType = "MANY"
)

type AggregateFunctionImpl struct {
	ScalarFunctionImpl `yaml:",inline"`
	Intermediate       parser.TypeExpression
	Ordered            bool
	MaxSet             int
	Decomposable       DecomposeType
}

type AggregateFunction struct {
	Name        string
	Description string
	Impls       []AggregateFunctionImpl
	Metadata    map[string]any `yaml:"metadata,omitempty"`
}

// UnmarshalYAML decodes an AggregateFunction and applies the Substrait default
// for omitted deterministic values.
func (s *AggregateFunction) UnmarshalYAML(fn func(interface{}) error) error {
	type rawImpl struct {
		AggregateFunctionImpl `yaml:",inline"`
		Deterministic         *bool `yaml:"deterministic,omitempty"`
	}
	type rawFn struct {
		Name        string         `yaml:",omitempty"`
		Description string         `yaml:",omitempty,flow"`
		Impls       []rawImpl      `yaml:",omitempty"`
		Metadata    map[string]any `yaml:"metadata,omitempty"`
	}
	var aux rawFn
	if err := fn(&aux); err != nil {
		return err
	}
	s.Name = aux.Name
	s.Description = aux.Description
	s.Metadata = aux.Metadata
	s.Impls = make([]AggregateFunctionImpl, len(aux.Impls))
	for i, ri := range aux.Impls {
		s.Impls[i] = ri.AggregateFunctionImpl
		if ri.Deterministic != nil {
			s.Impls[i].Deterministic = *ri.Deterministic
		} else {
			s.Impls[i].Deterministic = true
		}
	}
	return nil
}

func (s *AggregateFunction) GetVariants(urn string) []*AggregateFunctionVariant {
	out := make([]*AggregateFunctionVariant, len(s.Impls))
	for i, impl := range s.Impls {
		if impl.Decomposable == "" {
			impl.Decomposable = DecomposeNone
		}
		out[i] = &AggregateFunctionVariant{
			name:        s.Name,
			description: s.Description,
			urn:         urn,
			impl:        impl,
			metadata:    s.Metadata,
		}
	}
	return out
}

func (s *AggregateFunction) ResolveURN(urn string) []FunctionVariant {
	out := make([]FunctionVariant, len(s.Impls))
	for i, impl := range s.Impls {
		out[i] = &AggregateFunctionVariant{
			name:        s.Name,
			description: s.Description,
			urn:         urn,
			impl:        impl,
			metadata:    s.Metadata,
		}
	}
	return out
}

type WindowType string

const (
	StreamingWindow WindowType = "STREAMING"
	PartitionWindow WindowType = "PARTITION"
)

type WindowFunctionImpl struct {
	AggregateFunctionImpl `yaml:",inline"`
	WindowType            WindowType `yaml:"window_type"`
}

type WindowFunction struct {
	Name        string
	Description string
	Impls       []WindowFunctionImpl
	Metadata    map[string]any `yaml:"metadata,omitempty"`
}

// UnmarshalYAML decodes a WindowFunction and applies the Substrait default
// for omitted deterministic values.
func (s *WindowFunction) UnmarshalYAML(fn func(interface{}) error) error {
	type rawImpl struct {
		WindowFunctionImpl `yaml:",inline"`
		Deterministic      *bool `yaml:"deterministic,omitempty"`
	}
	type rawFn struct {
		Name        string         `yaml:",omitempty"`
		Description string         `yaml:",omitempty,flow"`
		Impls       []rawImpl      `yaml:",omitempty"`
		Metadata    map[string]any `yaml:"metadata,omitempty"`
	}
	var aux rawFn
	if err := fn(&aux); err != nil {
		return err
	}
	s.Name = aux.Name
	s.Description = aux.Description
	s.Metadata = aux.Metadata
	s.Impls = make([]WindowFunctionImpl, len(aux.Impls))
	for i, ri := range aux.Impls {
		s.Impls[i] = ri.WindowFunctionImpl
		if ri.Deterministic != nil {
			s.Impls[i].Deterministic = *ri.Deterministic
		} else {
			s.Impls[i].Deterministic = true
		}
	}
	return nil
}

func (s *WindowFunction) GetVariants(urn string) []*WindowFunctionVariant {
	out := make([]*WindowFunctionVariant, len(s.Impls))
	for i, impl := range s.Impls {
		if impl.Decomposable == "" {
			impl.Decomposable = DecomposeNone
		}
		if impl.WindowType == "" {
			impl.WindowType = PartitionWindow
		}
		out[i] = &WindowFunctionVariant{
			name:        s.Name,
			description: s.Description,
			urn:         urn,
			impl:        impl,
			metadata:    s.Metadata,
		}
	}
	return out
}

func (s *WindowFunction) ResolveURN(urn string) []FunctionVariant {
	out := make([]FunctionVariant, len(s.Impls))
	for i, impl := range s.Impls {
		out[i] = &WindowFunctionVariant{
			name:        s.Name,
			description: s.Description,
			urn:         urn,
			impl:        impl,
			metadata:    s.Metadata,
		}
	}
	return out
}

type TableFunctionImpl struct {
	Args     FuncParameterList `yaml:",omitempty"`
	Options  map[string]Option `yaml:",omitempty"`
	Variadic *VariadicBehavior `yaml:",omitempty"`
	// Schema is the output row type, a non-nullable struct. It is nil when
	// the output columns can't be derived from the argument types, in which
	// case the producer supplies the schema in each call.
	Schema *parser.TypeExpression `yaml:",omitempty"`
}

func (t *TableFunctionImpl) signatureKey() string {
	return signatureKey(t.Args)
}

// TableFunction is a function that produces a relation of zero or more rows.
type TableFunction struct {
	Name        string              `yaml:",omitempty"`
	Description string              `yaml:",omitempty,flow"`
	Impls       []TableFunctionImpl `yaml:",omitempty"`
	Metadata    map[string]any      `yaml:"metadata,omitempty"`
}

func (s *TableFunction) GetVariants(urn string) []*TableFunctionVariant {
	out := make([]*TableFunctionVariant, len(s.Impls))
	for i, impl := range s.Impls {
		out[i] = &TableFunctionVariant{
			name:        s.Name,
			description: s.Description,
			urn:         urn,
			impl:        impl,
			metadata:    s.Metadata,
		}
	}
	return out
}

func (s *TableFunction) ResolveURN(urn string) []FunctionVariant {
	out := make([]FunctionVariant, len(s.Impls))
	for i, v := range s.GetVariants(urn) {
		out[i] = v
	}
	return out
}

var _ Function = (*TableFunction)(nil)

type SimpleExtensionFile struct {
	Urn                string              `yaml:"urn"`
	Dependencies       map[string]string   `yaml:"dependencies,omitempty"`
	Metadata           map[string]any      `yaml:"metadata,omitempty"`
	Types              []Type              `yaml:"types,omitempty"`
	TypeVariations     []TypeVariation     `yaml:"type_variations,omitempty"`
	ScalarFunctions    []ScalarFunction    `yaml:"scalar_functions,omitempty"`
	AggregateFunctions []AggregateFunction `yaml:"aggregate_functions,omitempty"`
	WindowFunctions    []WindowFunction    `yaml:"window_functions,omitempty"`
	TableFunctions     []TableFunction     `yaml:"table_functions,omitempty"`
}
