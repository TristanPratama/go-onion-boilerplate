package utils

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go-onion-boilerplate/pkg/utils/helper"
	"io"
	"net/url"
	"reflect"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
)

var tagCache = sync.Map{}

type Binder struct {
	validator  *validator.Validate
	translator ut.Translator
}

func NewBinder(v *Validator) *Binder {
	return &Binder{
		validator:  v.Validate,
		translator: v.Translator,
	}
}

func (b *Binder) FormatBindingError(err error) *BindingError {
	return FormatBindingError(err, b.translator)
}

func (b *Binder) FormatBindingErrorSimple(err error) map[string]string {
	return FormatBindingErrorSimple(err, b.translator)
}

func GetAllowedFields(obj interface{}, tagKey string) map[string]bool {
	t := reflect.TypeOf(obj)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	cacheKey := fmt.Sprintf("%s:%s", t.String(), tagKey)
	if val, ok := tagCache.Load(cacheKey); ok {
		return val.(map[string]bool)
	}

	allowed := make(map[string]bool)
	for i := 0; i < t.NumField(); i++ {
		tag := t.Field(i).Tag.Get(tagKey)
		if tag != "" {
			cleanTag := strings.Split(tag, ",")[0]
			allowed[cleanTag] = true
		}
	}
	tagCache.Store(cacheKey, allowed)
	return allowed
}

func StrictBodyBinding(c *gin.Context, obj interface{}) error {
	allowed := GetAllowedFields(obj, "json")
	body, err := c.GetRawData()
	if err != nil {
		return err
	}

	c.Request.Body = io.NopCloser(bytes.NewBuffer(body))

	var data map[string]interface{}
	if err := json.Unmarshal(body, &data); err != nil {
		return err
	}

	for key := range data {
		if !allowed[key] {
			return errors.New("unknown_field_" + key)
		}
	}

	return nil
}

func StrictQueryBinding(c *gin.Context, obj interface{}) error {
	allowed := GetAllowedFields(obj, "form")

	rawQuery := c.Request.URL.RawQuery
	if rawQuery == "" {
		return nil
	}

	parsedQuery, err := url.ParseQuery(rawQuery)
	if err != nil {
		return errors.New("invalid_query_format")
	}

	for key := range parsedQuery {
		if !allowed[key] {
			return errors.New("unknown_field_" + key)
		}
	}

	return nil
}

func StrictFormBinding(c *gin.Context, obj interface{}) error {
	allowed := GetAllowedFields(obj, "form")

	if err := c.Request.ParseForm(); err == nil {
		if err := validateAllowedKeys(c.Request.PostForm, allowed); err != nil {
			return err
		}
	}

	if c.ContentType() == "multipart/form-data" {
		form, err := c.MultipartForm()
		if err == nil {
			if err := validateAllowedKeys(form.Value, allowed); err != nil {
				return err
			}
			if err := validateAllowedKeys(form.File, allowed); err != nil {
				return err
			}
		}
	}

	return nil
}

func validateAllowedKeys[T any](values map[string]T, allowed map[string]bool) error {
	for key := range values {
		if !allowed[key] {
			return errors.New("unknown_field_" + key)
		}
	}

	return nil
}

func (b *Binder) BindQuery(c *gin.Context, obj interface{}) error {
	if err := StrictQueryBinding(c, obj); err != nil {
		return err
	}

	if err := c.ShouldBindQuery(obj); err != nil {
		return err
	}

	val := reflect.ValueOf(obj)
	if val.Kind() != reflect.Ptr || val.Elem().Kind() != reflect.Struct {
		return errors.New("binding_target_must_be_struct_pointer")
	}

	helper.RecursiveSanitize(val.Elem())

	if err := b.validator.Struct(obj); err != nil {
		return err
	}

	return nil
}

func (b *Binder) BindJSON(c *gin.Context, obj interface{}) error {
	if err := StrictBodyBinding(c, obj); err != nil {
		return err
	}

	if err := c.ShouldBindJSON(obj); err != nil {
		return err
	}

	val := reflect.ValueOf(obj)
	if val.Kind() != reflect.Ptr || val.Elem().Kind() != reflect.Struct {
		return errors.New("binding_target_must_be_struct_pointer")
	}

	helper.RecursiveSanitize(val.Elem())

	if err := b.validator.Struct(obj); err != nil {
		return err
	}

	return nil
}

func (b *Binder) BindForm(c *gin.Context, obj interface{}) error {
	if err := StrictFormBinding(c, obj); err != nil {
		return err
	}

	if err := c.ShouldBind(obj); err != nil {
		return err
	}

	val := reflect.ValueOf(obj)
	if val.Kind() != reflect.Ptr || val.Elem().Kind() != reflect.Struct {
		return errors.New("binding_target_must_be_struct_pointer")
	}

	helper.RecursiveSanitize(val.Elem())

	if err := b.validator.Struct(obj); err != nil {
		return err
	}

	return nil
}

func (b *Binder) BindUri(c *gin.Context, obj interface{}) error {
	if err := c.ShouldBindUri(obj); err != nil {
		return err
	}

	val := reflect.ValueOf(obj)
	if val.Kind() != reflect.Ptr || val.Elem().Kind() != reflect.Struct {
		return errors.New("binding_target_must_be_struct_pointer")
	}

	helper.RecursiveSanitize(val.Elem())

	if err := b.validator.Struct(obj); err != nil {
		return err
	}

	return nil
}
