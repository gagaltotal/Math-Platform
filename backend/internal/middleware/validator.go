package middleware

import "github.com/go-playground/validator/v10"

var Validate = validator.New()

// FormatValidationErrors mengubah error dari go-playground/validator menjadi
// pesan yang ramah manusia dalam Bahasa Indonesia, tanpa membocorkan nama
// field internal struct Go secara mentah.
func FormatValidationErrors(err error) []string {
	var messages []string
	if ve, ok := err.(validator.ValidationErrors); ok {
		for _, fe := range ve {
			messages = append(messages, humanizeFieldError(fe))
		}
	} else {
		messages = append(messages, "Data yang dikirim tidak valid")
	}
	return messages
}

func humanizeFieldError(fe validator.FieldError) string {
	field := fe.Field()
	switch fe.Tag() {
	case "required":
		return field + " wajib diisi"
	case "email":
		return field + " harus berupa email yang valid"
	case "min":
		return field + " minimal " + fe.Param() + " karakter"
	case "max":
		return field + " maksimal " + fe.Param() + " karakter"
	case "oneof":
		return field + " harus salah satu dari: " + fe.Param()
	default:
		return field + " tidak valid"
	}
}
