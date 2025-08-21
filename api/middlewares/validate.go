package middlewares

import (
	"context"
	"fmt"
	"net/http"
	"reflect"
	"regexp"
	"sync"

	"github.com/emicklei/go-restful/v3"
	"github.com/go-playground/validator/v10"

	"github.com/gorilla/schema"
)

var (
	patternRegexps sync.Map
)

type Validator struct {
	validator *validator.Validate
}

func buildRegexCompile(str string) *regexp.Regexp {
	v, ok := patternRegexps.Load(str)
	if ok {
		regex, _ := v.(*regexp.Regexp)
		return regex
	}

	regex := regexp.MustCompile(str)
	patternRegexps.Store(str, regex)
	return regex
}

func isPatternMatch(fl validator.FieldLevel) bool {
	field := fl.Field()
	param := fl.Param()

	regexp := buildRegexCompile(param)
	return regexp.MatchString(field.String())
}

func NewValidator(validator *validator.Validate) *Validator {
	validator.RegisterValidation("idpattern", isPatternMatch, false)
	validator.RegisterValidation("secretpattern", isPatternMatch, false)
	return &Validator{
		validator,
	}
}

type ContextKey int

const (
	IN ContextKey = iota
)

func (v *Validator) Validate(m any) restful.FilterFunction {
	return func(request *restful.Request, response *restful.Response, chain *restful.FilterChain) {
		typ := reflect.TypeOf(m)
		if typ.Kind() == reflect.Ptr {
			typ = typ.Elem()
		}

		// Create a new struct instance
		instance := reflect.New(typ).Interface()
		if err := request.ReadEntity(&instance); err != nil {
			response.WriteHeaderAndJson(http.StatusBadRequest, map[string]any{
				"code":   http.StatusText(http.StatusBadRequest),
				"detail": fmt.Sprintf("validate failed, err %v", err),
			}, "application/json")
			return

		}

		if err := v.validator.Struct(instance); err != nil {
			response.WriteHeaderAndJson(http.StatusBadRequest, map[string]any{
				"code":   http.StatusText(http.StatusBadRequest),
				"detail": fmt.Sprintf("validate failed, err %v", err),
			}, "application/json")
			return
		}

		ctx := context.WithValue(request.Request.Context(), IN, instance)
		request.Request = request.Request.WithContext(ctx)

		chain.ProcessFilter(request, response)
	}
}

func (v *Validator) ValidateForm(m any) restful.FilterFunction {
	return func(request *restful.Request, response *restful.Response, chain *restful.FilterChain) {

		decoder := schema.NewDecoder()
		// Parse form data
		err := request.Request.ParseForm()
		if err != nil {
			response.WriteHeaderAndJson(http.StatusBadRequest, map[string]any{
				"code":   http.StatusText(http.StatusBadRequest),
				"detail": fmt.Sprintf("validate failed, err %v", err),
			}, "application/json")
			return
		}

		typ := reflect.TypeOf(m)
		if typ.Kind() == reflect.Ptr {
			typ = typ.Elem()
		}

		// Create a new struct instance
		instance := reflect.New(typ).Interface()
		// Decode form data to struct
		err = decoder.Decode(instance, request.Request.Form)
		if err != nil {
			response.WriteHeaderAndJson(http.StatusBadRequest, map[string]any{
				"code":   http.StatusText(http.StatusBadRequest),
				"detail": fmt.Sprintf("validate failed, err %v", err),
			}, "application/json")
			return
		}

		if err := v.validator.Struct(instance); err != nil {
			response.WriteHeaderAndJson(http.StatusBadRequest, map[string]any{
				"code":   http.StatusText(http.StatusBadRequest),
				"detail": fmt.Sprintf("validate failed, err %v", err),
			}, "application/json")
			return
		}

		ctx := context.WithValue(request.Request.Context(), IN, instance)
		request.Request = request.Request.WithContext(ctx)

		chain.ProcessFilter(request, response)
	}
}
