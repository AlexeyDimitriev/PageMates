package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"unicode/utf8"

	"pagemates/backend/internal/infrastructure/http/generated"
)

type bodyField struct {
	required bool
	nullable bool
	integer  bool
	boolean  bool
	number   bool
	items    map[string]bodyField
}

func ValidateRequestBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var rules map[string]bodyField
		switch r.Method + " " + r.URL.Path {
		case "POST /api/v1/auth/register":
			rules = map[string]bodyField{"login": {required: true}, "password": {required: true}, "display_name": {required: true}, "age": {required: true, integer: true}}
		case "POST /api/v1/auth/login":
			rules = map[string]bodyField{"login": {required: true}, "password": {required: true}}
		case "PATCH /api/v1/me":
			rules = map[string]bodyField{"display_name": {}, "bio": {}, "avatar_url": {nullable: true}}
		case "POST /api/v1/threads/search":
			rules = map[string]bodyField{
				"book_title": {}, "book_author": {}, "author_id": {},
				"followed_only": {boolean: true}, "spoiler_protection": {boolean: true},
				"limit": {integer: true}, "cursor": {},
				"reading_contexts": {items: map[string]bodyField{"book_title": {required: true}, "book_author": {required: true}, "reading_progress": {required: true, number: true}}},
			}
		case "POST /api/v1/threads":
			rules = map[string]bodyField{
				"book_title": {required: true}, "book_author": {required: true},
				"title": {required: true}, "body": {required: true},
				"total_pages": {required: true, integer: true}, "required_pages": {required: true, integer: true},
			}
		default:
			if r.Method == http.MethodPost && r.Pattern == "POST /api/v1/threads/{thread_id}/comments" {
				rules = map[string]bodyField{"body": {required: true}}
			} else {
				next.ServeHTTP(w, r)
				return
			}
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64*1024))
		if err != nil {
			WriteError(w, http.StatusBadRequest, NewError(generated.INVALIDARGUMENT, "Не удалось прочитать тело запроса или превышен лимит 64 КиБ."))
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
		fields := validateBodyFields(object, rules, "body")
		if r.Method == http.MethodPatch && len(object) == 0 {
			fields = append(fields, generated.FieldError{Field: "body", Message: "Укажите хотя бы одно поле профиля."})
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

func validateBodyFields(object map[string]json.RawMessage, rules map[string]bodyField, prefix string) []generated.FieldError {
	var fields []generated.FieldError
	for name, rule := range rules {
		value, ok := object[name]
		if !ok {
			if rule.required {
				fields = append(fields, generated.FieldError{Field: prefix + "." + name, Message: "Обязательное поле."})
			}
			continue
		}
		if bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
			if !rule.nullable {
				fields = append(fields, generated.FieldError{Field: prefix + "." + name, Message: "Значение null недопустимо."})
			}
			continue
		}
		if rule.items != nil {
			var items []json.RawMessage
			if err := json.Unmarshal(value, &items); err != nil {
				fields = append(fields, generated.FieldError{Field: prefix + "." + name, Message: "Ожидается массив."})
			} else {
				for i, item := range items {
					field := fmt.Sprintf("%s.%s[%d]", prefix, name, i)
					var object map[string]json.RawMessage
					if err := json.Unmarshal(item, &object); err != nil || object == nil {
						fields = append(fields, generated.FieldError{Field: field, Message: "Ожидается объект."})
					} else {
						fields = append(fields, validateBodyFields(object, rule.items, field)...)
					}
				}
			}
		} else if rule.boolean {
			var boolean bool
			if err := json.Unmarshal(value, &boolean); err != nil {
				fields = append(fields, generated.FieldError{Field: prefix + "." + name, Message: "Ожидается логическое значение."})
			}
		} else if rule.number {
			var number float64
			if err := json.Unmarshal(value, &number); err != nil {
				fields = append(fields, generated.FieldError{Field: prefix + "." + name, Message: "Ожидается число."})
			}
		} else if rule.integer {
			var number int
			if err := json.Unmarshal(value, &number); err != nil {
				fields = append(fields, generated.FieldError{Field: prefix + "." + name, Message: "Ожидается целое число."})
			}
		} else {
			var text string
			if err := json.Unmarshal(value, &text); err != nil {
				fields = append(fields, generated.FieldError{Field: prefix + "." + name, Message: "Ожидается строка."})
			}
		}
	}
	for name := range object {
		if _, ok := rules[name]; !ok {
			fields = append(fields, generated.FieldError{Field: prefix + "." + name, Message: "Неизвестное поле."})
		}
	}

	return fields
}
