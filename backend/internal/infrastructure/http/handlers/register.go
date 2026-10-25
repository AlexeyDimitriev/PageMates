package handlers

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"pagemates/backend/internal/application"
	"pagemates/backend/internal/domain"
	"pagemates/backend/internal/infrastructure/http/generated"
)

type Registration struct{ register *application.RegisterUser }

var _ generated.StrictServerInterface = (*Registration)(nil)

func NewRegistration(register *application.RegisterUser) *Registration {
	return &Registration{register: register}
}

func (h *Registration) Register(ctx context.Context, request generated.RegisterRequestObject) (generated.RegisterResponseObject, error) {
	if request.Body == nil || request.Body.Password == nil {
		return generated.Register422JSONResponse{ValidationErrorJSONResponse: generated.ValidationErrorJSONResponse(
			NewError(generated.VALIDATIONFAILED, "Не заполнены обязательные поля."),
		)}, nil
	}
	body := request.Body
	user, err := h.register.Execute(ctx, application.RegisterInput{
		Login:       body.Login,
		Password:    *body.Password,
		DisplayName: body.DisplayName,
		Age:         body.Age,
	})
	if err != nil {
		var validation *application.ValidationError
		switch {
		case errors.As(err, &validation):
			fields := make([]generated.FieldError, 0, len(validation.Fields))
			for _, field := range validation.Fields {
				fields = append(fields, generated.FieldError{Field: "body." + field.Field, Message: field.Message})
			}
			return generated.Register422JSONResponse{ValidationErrorJSONResponse: generated.ValidationErrorJSONResponse(
				NewError(generated.VALIDATIONFAILED, "Проверьте данные регистрации.", fields...),
			)}, nil
		case errors.Is(err, domain.ErrAgeRestricted):
			return generated.Register422JSONResponse{ValidationErrorJSONResponse: generated.ValidationErrorJSONResponse(
				NewError(generated.AGERESTRICTED, "Регистрация доступна с 18 лет.", generated.FieldError{Field: "body.age", Message: "Возраст должен быть не меньше 18 лет."}),
			)}, nil
		case errors.Is(err, domain.ErrLoginTaken):
			return generated.Register409JSONResponse{LoginTakenJSONResponse: generated.LoginTakenJSONResponse(
				NewError(generated.LOGINTAKEN, "Этот логин уже занят."),
			)}, nil
		default:
			return nil, err
		}
	}
	id, err := uuid.Parse(user.ID)
	if err != nil {
		return nil, err
	}
	location := "/api/v1/me"
	return generated.Register201JSONResponse{
		Headers: generated.Register201ResponseHeaders{Location: &location},
		Body: generated.SelfProfile{
			Id:           id,
			Login:        user.Login,
			DisplayName:  user.DisplayName,
			AvatarUrl:    user.AvatarURL,
			Bio:          user.Bio,
			PremiumUntil: user.PremiumUntil,
			CreatedAt:    user.CreatedAt.UTC(),
			UpdatedAt:    user.UpdatedAt.UTC(),
		},
	}, nil
}
