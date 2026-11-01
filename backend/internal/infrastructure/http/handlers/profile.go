package handlers

import (
	"context"
	"errors"

	"pagemates/backend/internal/application"
	"pagemates/backend/internal/domain"
	"pagemates/backend/internal/infrastructure/http/generated"
)

func (h *API) GetMe(ctx context.Context, _ generated.GetMeRequestObject) (generated.GetMeResponseObject, error) {
	userID, ok := ctx.Value(userIDKey{}).(string)
	if !ok {
		return generated.GetMe401JSONResponse{UnauthorizedJSONResponse: unauthorizedResponse()}, nil
	}
	user, err := h.profile.Get(ctx, userID)
	if errors.Is(err, domain.ErrUserNotFound) {
		return generated.GetMe401JSONResponse{UnauthorizedJSONResponse: unauthorizedResponse()}, nil
	}
	if err != nil {
		return nil, err
	}
	profile, err := profileResponse(user)
	if err != nil {
		return nil, err
	}
	return generated.GetMe200JSONResponse(profile), nil
}

func (h *API) UpdateMe(ctx context.Context, request generated.UpdateMeRequestObject) (generated.UpdateMeResponseObject, error) {
	userID, ok := ctx.Value(userIDKey{}).(string)
	if !ok {
		return generated.UpdateMe401JSONResponse{UnauthorizedJSONResponse: unauthorizedResponse()}, nil
	}
	if request.Body == nil {
		return generated.UpdateMe422JSONResponse{ValidationErrorJSONResponse: generated.ValidationErrorJSONResponse(NewError(generated.VALIDATIONFAILED, "Укажите поля профиля."))}, nil
	}
	body := request.Body
	changes := domain.ProfileChanges{DisplayName: body.DisplayName, Bio: body.Bio, AvatarSet: body.AvatarUrl.IsSpecified()}
	if changes.AvatarSet && !body.AvatarUrl.IsNull() {
		value, err := body.AvatarUrl.Get()
		if err != nil {
			return nil, err
		}
		changes.AvatarURL = &value
	}
	user, err := h.profile.Update(ctx, userID, changes)
	if err != nil {
		var invalid *application.ValidationError
		if errors.As(err, &invalid) {
			return generated.UpdateMe422JSONResponse{ValidationErrorJSONResponse: validationResponse(invalid)}, nil
		}
		if errors.Is(err, domain.ErrUserNotFound) {
			return generated.UpdateMe401JSONResponse{UnauthorizedJSONResponse: unauthorizedResponse()}, nil
		}
		return nil, err
	}
	profile, err := profileResponse(user)
	if err != nil {
		return nil, err
	}
	return generated.UpdateMe200JSONResponse(profile), nil
}
