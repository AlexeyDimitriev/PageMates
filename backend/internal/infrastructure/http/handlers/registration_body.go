package handlers

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"sort"
	"unicode/utf8"

	"pagemates/backend/internal/infrastructure/http/generated"
)

func ValidateRegistrationBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 16*1024))
		if err != nil {
			WriteError(w, http.StatusBadRequest, NewError(generated.INVALIDARGUMENT, "Не удалось прочитать тело запроса или превышен лимит 16 КиБ."))
			return
		}
		if !utf8.Valid(body) || !json.Valid(body) {
			WriteError(w, http.StatusBadRequest, NewError(generated.INVALIDJSON, "Некорректный JSON."))
			return
		}
		var object map[string]json.RawMessage
		if err := json.Unmarshal(body, &object); err != nil || object == nil {
			WriteError(w, http.StatusUnprocessableEntity, NewError(generated.VALIDATIONFAILED, "Тело запроса должно быть объектом JSON."))
			return
		}
		var fields []generated.FieldError
		for _, name := range []string{"login", "password", "display_name", "age"} {
			value, ok := object[name]
			if !ok || bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
				fields = append(fields, generated.FieldError{Field: "body." + name, Message: "Обязательное поле."})
				continue
			}
			if name == "age" {
				var age int
				if err := json.Unmarshal(value, &age); err != nil {
					fields = append(fields, generated.FieldError{Field: "body.age", Message: "Ожидается целое число."})
				}
			} else {
				var text string
				if err := json.Unmarshal(value, &text); err != nil {
					fields = append(fields, generated.FieldError{Field: "body." + name, Message: "Ожидается строка."})
				}
			}
		}
		for name := range object {
			switch name {
			case "login", "password", "display_name", "age":
			default:
				fields = append(fields, generated.FieldError{Field: "body." + name, Message: "Неизвестное поле."})
			}
		}
		if len(fields) > 0 {
			sort.Slice(fields, func(i, j int) bool { return fields[i].Field < fields[j].Field })
			WriteError(w, http.StatusUnprocessableEntity, NewError(generated.VALIDATIONFAILED, "Проверьте поля запроса.", fields...))
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
		next.ServeHTTP(w, r)
	})
}
