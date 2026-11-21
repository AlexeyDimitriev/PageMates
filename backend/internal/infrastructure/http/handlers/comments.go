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

func commentQuery(ctx context.Context, threadID uuid.UUID, protection *bool, progress *float64) (application.CommentQuery, bool) {
	userID, ok := ctx.Value(userIDKey{}).(string)
	query := application.CommentQuery{UserID: userID, ThreadID: threadID.String(), Protection: true, Limit: 20}
	if protection != nil {
		query.Protection = *protection
	}
	if progress != nil {
		query.Progress = *progress
	}
	return query, ok
}

func (h *API) CreateComment(ctx context.Context, request generated.CreateCommentRequestObject) (generated.CreateCommentResponseObject, error) {
	query, ok := commentQuery(ctx, request.ThreadId, request.Params.SpoilerProtection, request.Params.ReadingProgress)
	if !ok {
		return generated.CreateComment401JSONResponse{UnauthorizedJSONResponse: unauthorizedResponse()}, nil
	}
	body := ""
	if request.Body != nil {
		body = request.Body.Body
	}
	comment, err := h.comments.Create(ctx, query, body)
	if err != nil {
		return createCommentError(err)
	}
	response, err := commentResponse(comment)
	if err != nil {
		return nil, err
	}
	return generated.CreateComment201JSONResponse(response), nil
}

func (h *API) ListComments(ctx context.Context, request generated.ListCommentsRequestObject) (generated.ListCommentsResponseObject, error) {
	query, ok := commentQuery(ctx, request.ThreadId, request.Params.SpoilerProtection, request.Params.ReadingProgress)
	if !ok {
		return generated.ListComments401JSONResponse{UnauthorizedJSONResponse: unauthorizedResponse()}, nil
	}
	if request.Params.Limit != nil {
		query.Limit = *request.Params.Limit
	}
	page, err := h.comments.List(ctx, query, request.Params.Cursor)
	if err != nil {
		return listCommentsError(err)
	}
	response := generated.CommentPage{Items: make([]generated.Comment, 0, len(page.Items)), NextCursor: nullable.NewNullNullable[string]()}
	for _, item := range page.Items {
		comment, err := commentResponse(item)
		if err != nil {
			return nil, err
		}
		response.Items = append(response.Items, comment)
	}
	if page.NextCursor != nil {
		response.NextCursor.Set(*page.NextCursor)
	}
	return generated.ListComments200JSONResponse(response), nil
}

func commentResponse(comment domain.Comment) (generated.Comment, error) {
	id, err := uuid.Parse(comment.ID)
	if err != nil {
		return generated.Comment{}, err
	}
	threadID, err := uuid.Parse(comment.ThreadID)
	if err != nil {
		return generated.Comment{}, err
	}
	authorID, err := uuid.Parse(comment.Author.ID)
	if err != nil {
		return generated.Comment{}, err
	}
	author := generated.UserSummary{Id: authorID, DisplayName: comment.Author.DisplayName, AvatarUrl: nullable.NewNullNullable[string]()}
	if comment.Author.AvatarURL != nil {
		author.AvatarUrl.Set(*comment.Author.AvatarURL)
	}
	return generated.Comment{Id: id, ThreadId: threadID, Author: author, Body: comment.Body, CreatedAt: comment.CreatedAt, UpdatedAt: comment.UpdatedAt}, nil
}

func queryValidationError(invalid *application.ValidationError) generated.BadRequestJSONResponse {
	fields := make([]generated.FieldError, 0, len(invalid.Fields))
	for _, field := range invalid.Fields {
		fields = append(fields, generated.FieldError{Field: "query." + field.Field, Message: field.Message})
	}
	return generated.BadRequestJSONResponse(NewError(generated.INVALIDARGUMENT, "Проверьте параметры запроса.", fields...))
}

func createCommentError(err error) (generated.CreateCommentResponseObject, error) {
	var invalid *application.ValidationError
	switch {
	case errors.Is(err, domain.ErrUserNotFound):
		return generated.CreateComment401JSONResponse{UnauthorizedJSONResponse: unauthorizedResponse()}, nil
	case errors.Is(err, domain.ErrThreadNotFound):
		return generated.CreateComment404JSONResponse{NotFoundJSONResponse: generated.NotFoundJSONResponse(NewError(generated.NOTFOUND, "Обсуждение не найдено."))}, nil
	case errors.Is(err, domain.ErrSpoilerBlocked):
		return generated.CreateComment403JSONResponse{SpoilerBlockedJSONResponse: generated.SpoilerBlockedJSONResponse(NewError(generated.SPOILERBLOCKED, "Обсуждение недоступно при текущем прогрессе чтения."))}, nil
	case errors.As(err, &invalid):
		if len(invalid.Fields) > 0 && invalid.Fields[0].Field == "body" {
			return generated.CreateComment422JSONResponse{ValidationErrorJSONResponse: validationResponse(invalid)}, nil
		}
		return generated.CreateComment400JSONResponse{BadRequestJSONResponse: queryValidationError(invalid)}, nil
	default:
		return nil, err
	}
}

func listCommentsError(err error) (generated.ListCommentsResponseObject, error) {
	var invalid *application.ValidationError
	switch {
	case errors.Is(err, domain.ErrUserNotFound):
		return generated.ListComments401JSONResponse{UnauthorizedJSONResponse: unauthorizedResponse()}, nil
	case errors.Is(err, domain.ErrThreadNotFound):
		return generated.ListComments404JSONResponse{NotFoundJSONResponse: generated.NotFoundJSONResponse(NewError(generated.NOTFOUND, "Обсуждение не найдено."))}, nil
	case errors.Is(err, domain.ErrSpoilerBlocked):
		return generated.ListComments403JSONResponse{SpoilerBlockedJSONResponse: generated.SpoilerBlockedJSONResponse(NewError(generated.SPOILERBLOCKED, "Обсуждение недоступно при текущем прогрессе чтения."))}, nil
	case errors.Is(err, domain.ErrInvalidCursor):
		return generated.ListComments400JSONResponse{BadRequestJSONResponse: generated.BadRequestJSONResponse(NewError(generated.INVALIDCURSOR, "Некорректный или просроченный курсор."))}, nil
	case errors.As(err, &invalid):
		return generated.ListComments400JSONResponse{BadRequestJSONResponse: queryValidationError(invalid)}, nil
	default:
		return nil, err
	}
}
