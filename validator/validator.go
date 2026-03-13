package validator

import (
	"github.com/cirius-go/common"
	"github.com/cirius-go/common/apperror"
	"github.com/go-playground/validator/v10"
)

// Validator provides validation functions for the reservation service.
type Validator struct {
	v *validator.Validate
}

// Struct implements common.Validator.
func (v *Validator) Struct(s any) common.ValidatorErrors[*apperror.DetailError] {
	if err := v.v.Struct(s); err != nil {
		return ParseError(err)
	}
	return nil
}

// Var implements common.Validator.
func (v *Validator) Var(s any, tag string) common.ValidatorErrors[*apperror.DetailError] {
	if err := v.v.Var(s, tag); err != nil {
		return ParseError(err)
	}
	return nil
}

// RegisterValidation implements common.Validator.
func (v *Validator) RegisterValidation(tag string, fn validator.Func, callValidationEvenIfNull ...bool) error {
	return v.v.RegisterValidation(tag, fn, callValidationEvenIfNull...)
}

var _ common.Validator[*apperror.DetailError] = (*Validator)(nil)

// New creates a new instance of Validator.
func New() *Validator {
	return &Validator{
		v: validator.New(),
	}
}

// ParseError parses a validation error into a slice of DetailError.
func ParseError(err error) common.ValidatorErrors[*apperror.DetailError] {
	if err == nil {
		return nil
	}

	switch v := err.(type) {
	case validator.ValidationErrors:
		res := common.ValidatorErrors[*apperror.DetailError]{}
		for _, fe := range v {
			res = append(res, &apperror.DetailError{
				Code:     "error:validation:" + fe.Tag(),
				Location: fe.StructNamespace(),
				Value:    fe.Value(),
			})
		}
		return res
	default:
		return common.ValidatorErrors[*apperror.DetailError]{}
	}
}
