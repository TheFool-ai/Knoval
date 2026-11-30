package http

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

const invalidJSON = "invalid JSON request body"

func bindJSON[T any](c *gin.Context, target *T, validationMessage string) bool {
	const maxBody = 1 << 20
	reader := http.MaxBytesReader(c.Writer, c.Request.Body, maxBody)
	defer reader.Close()

	decoder := json.NewDecoder(reader)
	var object *T
	err := decoder.Decode(&object)
	if err == nil && object != nil {
		err = decoder.Decode(new(json.RawMessage))
		if errors.Is(err, io.EOF) {
			*target = *object
			return writeBindingResult(c, binding.Validator.ValidateStruct(target), invalidJSON, validationMessage)
		}
	}

	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		c.JSON(http.StatusRequestEntityTooLarge, errorResponse{Error: "request body too large"})
		return false
	}
	c.JSON(http.StatusBadRequest, errorResponse{Error: invalidJSON})
	return false
}

func bindQuery(c *gin.Context, target any, message string, nonEmptyFields ...string) bool {
	values, err := url.ParseQuery(c.Request.URL.RawQuery)
	if err == nil {
		// Gin's form decoder coerces a supplied empty number to zero.
		for _, field := range nonEmptyFields {
			if values.Has(field) && values.Get(field) == "" {
				c.JSON(http.StatusBadRequest, errorResponse{Error: message})
				return false
			}
		}
		err = binding.MapFormWithTag(target, values, "form")
	}
	if err == nil {
		err = binding.Validator.ValidateStruct(target)
	}
	return writeBindingResult(c, err, message, message)
}

func writeBindingResult(c *gin.Context, err error, decodeMessage, validationMessage string) bool {
	if err == nil {
		return true
	}
	var validationErrors validator.ValidationErrors
	if errors.As(err, &validationErrors) {
		decodeMessage = validationMessage
	}
	c.JSON(http.StatusBadRequest, errorResponse{Error: decodeMessage})
	return false
}
