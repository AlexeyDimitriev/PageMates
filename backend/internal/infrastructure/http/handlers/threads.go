package handlers

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/oapi-codegen/nullable"

	"pagemates/backend/internal/application"
	"pagemates/backend/internal/domain"
	"pagemates/backend/internal/infrastructure/http/generated"
)

func (h *API) CreateThread(ctx context.Context, request generated.CreateThreadRequestObject) (generated.CreateThreadResponseObject, error) {
	userID, ok := ctx.Value(userIDKey{}).(string)
	if !ok {
		return generated.CreateThread401JSONResponse{UnauthorizedJSONResponse: unauthorizedResponse()}, nil
	}
	if request.Body == nil {
		return generated.CreateThread422JSONResponse{ValidationErrorJSONResponse: validationResponse(&application.ValidationError{Fields: []application.FieldViolation{{Field: "", Message: "Укажите данные обсуждения."}}})}, nil
	}
	body := request.Body
	thread, err := h.createThread.Execute(ctx, userID, application.CreateThreadInput{
		BookTitle: body.BookTitle, BookAuthor: body.BookAuthor, Title: body.Title, Body: body.Body,
		TotalPages: body.TotalPages, RequiredPages: body.RequiredPages,
	})
	if err != nil {
		var invalid *application.ValidationError
		switch {
		case errors.Is(err, domain.ErrUserNotFound):
			return generated.CreateThread401JSONResponse{UnauthorizedJSONResponse: unauthorizedResponse()}, nil
		case errors.Is(err, domain.ErrPremiumRequired):
			return generated.CreateThread403JSONResponse{PremiumRequiredJSONResponse: generated.PremiumRequiredJSONResponse(NewError(generated.PREMIUMREQUIRED, "Для создания обсуждения нужен Premium."))}, nil
		case errors.As(err, &invalid):
			return generated.CreateThread422JSONResponse{ValidationErrorJSONResponse: validationResponse(invalid)}, nil
		default:
			return nil, err
		}
	}
	id, err := uuid.Parse(thread.ID)
	if err != nil {
		return nil, err
	}
	authorID, err := uuid.Parse(thread.Author.ID)
	if err != nil {
		return nil, err
	}
	author := generated.UserSummary{Id: authorID, DisplayName: thread.Author.DisplayName, AvatarUrl: nullable.NewNullNullable[string]()}
	if thread.Author.AvatarURL != nil {
		author.AvatarUrl.Set(*thread.Author.AvatarURL)
	}
	level := float32(thread.SpoilerLevel())
	location := "/api/v1/threads/" + thread.ID
	return generated.CreateThread201JSONResponse{
		Headers: generated.CreateThread201ResponseHeaders{Location: &location},
		Body: generated.Thread{
			Id: id, Author: author, BookTitle: thread.BookTitle, BookAuthor: thread.BookAuthor,
			Title: thread.Title, Body: thread.Body, TotalPages: thread.TotalPages, RequiredPages: thread.RequiredPages,
			SpoilerLevel: &level, CreatedAt: thread.CreatedAt, UpdatedAt: thread.UpdatedAt,
		},
	}, nil
}
