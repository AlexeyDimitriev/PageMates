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
	response, err := threadResponse(thread)
	if err != nil {
		return nil, err
	}
	location := "/api/v1/threads/" + thread.ID
	return generated.CreateThread201JSONResponse{Headers: generated.CreateThread201ResponseHeaders{Location: &location}, Body: response}, nil
}

func threadResponse(thread domain.Thread) (generated.Thread, error) {
	id, err := uuid.Parse(thread.ID)
	if err != nil {
		return generated.Thread{}, err
	}
	authorID, err := uuid.Parse(thread.Author.ID)
	if err != nil {
		return generated.Thread{}, err
	}
	author := generated.UserSummary{Id: authorID, DisplayName: thread.Author.DisplayName, AvatarUrl: nullable.NewNullNullable[string]()}
	if thread.Author.AvatarURL != nil {
		author.AvatarUrl.Set(*thread.Author.AvatarURL)
	}
	level := float32(thread.SpoilerLevel())
	return generated.Thread{
		Id: id, Author: author, BookTitle: thread.BookTitle, BookAuthor: thread.BookAuthor,
		Title: thread.Title, Body: thread.Body, TotalPages: thread.TotalPages, RequiredPages: thread.RequiredPages,
		SpoilerLevel: &level, CreatedAt: thread.CreatedAt, UpdatedAt: thread.UpdatedAt,
	}, nil
}

func (h *API) GetThread(ctx context.Context, request generated.GetThreadRequestObject) (generated.GetThreadResponseObject, error) {
	userID, ok := ctx.Value(userIDKey{}).(string)
	if !ok {
		return generated.GetThread401JSONResponse{UnauthorizedJSONResponse: unauthorizedResponse()}, nil
	}
	protection, progress := true, float64(0)
	if request.Params.SpoilerProtection != nil {
		protection = *request.Params.SpoilerProtection
	}
	if request.Params.ReadingProgress != nil {
		progress = *request.Params.ReadingProgress
	}
	thread, err := h.getThread.Execute(ctx, userID, request.ThreadId.String(), protection, progress)
	if err != nil {
		var invalid *application.ValidationError
		switch {
		case errors.Is(err, domain.ErrUserNotFound):
			return generated.GetThread401JSONResponse{UnauthorizedJSONResponse: unauthorizedResponse()}, nil
		case errors.Is(err, domain.ErrThreadNotFound):
			return generated.GetThread404JSONResponse{NotFoundJSONResponse: generated.NotFoundJSONResponse(NewError(generated.NOTFOUND, "Обсуждение не найдено."))}, nil
		case errors.Is(err, domain.ErrSpoilerBlocked):
			return generated.GetThread403JSONResponse{SpoilerBlockedJSONResponse: generated.SpoilerBlockedJSONResponse(NewError(generated.SPOILERBLOCKED, "Обсуждение недоступно при текущем прогрессе чтения."))}, nil
		case errors.As(err, &invalid):
			return generated.GetThread400JSONResponse{BadRequestJSONResponse: generated.BadRequestJSONResponse(NewError(generated.INVALIDARGUMENT, "Укажите прогресс от 0 до 100.", generated.FieldError{Field: "query.reading_progress", Message: "Укажите число от 0 до 100."}))}, nil
		default:
			return nil, err
		}
	}
	response, err := threadResponse(thread)
	if err != nil {
		return nil, err
	}
	return generated.GetThread200JSONResponse(response), nil
}
