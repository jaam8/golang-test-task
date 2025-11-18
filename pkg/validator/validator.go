package validator

import (
	"github.com/go-playground/validator/v10"

	"sync"
)

var (
	v    *validator.Validate
	once sync.Once
)

func Init() error {
	var err error
	once.Do(func() {
		v = validator.New()

		// register custom tags here
	})
	return err
}

func Struct(s any) error {
	return v.Struct(s)
}

func Var(field any, tag string) error {
	return v.Var(field, tag)
}
