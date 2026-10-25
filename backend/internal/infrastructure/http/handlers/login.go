package handlers

import (
	"context"
	"errors"

	"pagemates/backend/internal/application"
	"pagemates/backend/internal/domain"
	"pagemates/backend/internal/infrastructure/http/generated"
)

func (h *API) Login(ctx context.Context, request generated.LoginRequestObject) (generated.LoginResponseObject, error) {
	if request.Body == nil || request.Body.Password == nil {
		return generated.Login422JSONResponse{ValidationErrorJSONResponse: generated.ValidationErrorJSONResponse(NewError(generated.VALIDATIONFAILED, "Не заполнены обязательные поля."))}, nil
	}
	session, err := h.login.Execute(ctx, request.Body.Login, *request.Body.Password)
	if err != nil {
		var invalid *application.ValidationError
		if errors.As(err, &invalid) {
			return generated.Login422JSONResponse{ValidationErrorJSONResponse: validationResponse(invalid)}, nil
		}
		if errors.Is(err, domain.ErrInvalidCredentials) {
			return generated.Login401JSONResponse{InvalidCredentialsJSONResponse: generated.InvalidCredentialsJSONResponse(NewError(generated.INVALIDCREDENTIALS, "Неверный логин или пароль."))}, nil
		}
		return nil, err
	}
	return generated.Login200JSONResponse{AccessToken: session.AccessToken, TokenType: generated.Bearer, ExpiresIn: session.ExpiresIn}, nil
}
