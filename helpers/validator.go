package helpers

import (
	"fmt"

	"github.com/go-playground/validator/v10"
)

// TranslateErrorMessage menangani error validasi dan database menjadi map yang lebih ramah
func TranslateErrorMessage(err error) map[string]string {
	errorsMap := make(map[string]string)

	// Handle validasi dari validator.v10
	if validationErrors, ok := err.(validator.ValidationErrors); ok {
			for _, fieldError := range validationErrors {
				field := fieldError.Field()
				switch fieldError.Tag() {
				case "required":
					errorsMap[field] = fmt.Sprintf("%s is required", field)
				case "email":
					errorsMap[field] = "Invalid email format"
				case "unique":
					errorsMap[field] = fmt.Sprintf("%s already exists", field)
				case "min":
					errorsMap[field] = fmt.Sprintf("%s must be at least %s characters", field, fieldError.Param())
				case "max":
					errorsMap[field] = fmt.Sprintf("%s must be at most %s characters", field, fieldError.Param())
				case "numeric":
					errorsMap[field] = fmt.Sprintf("%s must be a number", field)
				default:
					errorsMap[field] = "Invalid value"
				}
			}
}
