package handlers

import (
	"context"
	"errors"

	"github.com/oapi-codegen/nullable"
	"pagemates/backend/internal/application"
	"pagemates/backend/internal/domain"
	"pagemates/backend/internal/infrastructure/http/generated"
)

func (h *API) SearchThreads(ctx context.Context, request generated.SearchThreadsRequestObject) (generated.SearchThreadsResponseObject, error) {
	userID, ok := ctx.Value(userIDKey{}).(string)
	if !ok {
		return generated.SearchThreads401JSONResponse{UnauthorizedJSONResponse: unauthorizedResponse()}, nil
	}
	if request.Body == nil {
		return generated.SearchThreads422JSONResponse{ValidationErrorJSONResponse: generated.ValidationErrorJSONResponse(NewError(generated.VALIDATIONFAILED, "Укажите параметры поиска."))}, nil
	}
	body := request.Body
	query := application.ThreadSearchQuery{UserID: userID, BookTitle: body.BookTitle, BookAuthor: body.BookAuthor, Protection: true, Limit: 20}
	if body.AuthorId != nil {
		id := body.AuthorId.String()
		query.AuthorID = &id
	}
	if body.FollowedOnly != nil {
		query.FollowedOnly = *body.FollowedOnly
	}
	if body.SpoilerProtection != nil {
		query.Protection = *body.SpoilerProtection
	}
	if body.Limit != nil {
		query.Limit = *body.Limit
	}
	if body.ReadingContexts != nil {
		for _, item := range *body.ReadingContexts {
			query.Contexts = append(query.Contexts, application.ReadingContext{BookTitle: item.BookTitle, BookAuthor: item.BookAuthor, Progress: item.ReadingProgress})
		}
	}
	page, err := h.searchThreads.Execute(ctx, query, body.Cursor)
	if err != nil {
		var invalid *application.ValidationError
		switch {
		case errors.Is(err, domain.ErrUserNotFound):
			return generated.SearchThreads401JSONResponse{UnauthorizedJSONResponse: unauthorizedResponse()}, nil
		case errors.Is(err, domain.ErrInvalidCursor):
			return generated.SearchThreads400JSONResponse{BadRequestJSONResponse: generated.BadRequestJSONResponse(NewError(generated.INVALIDCURSOR, "Некорректный или просроченный курсор."))}, nil
		case errors.Is(err, domain.ErrDuplicateReadingContext):
			return generated.SearchThreads422JSONResponse{ValidationErrorJSONResponse: generated.ValidationErrorJSONResponse(NewError(generated.DUPLICATEREADINGCONTEXT, "Для книги указан повторный контекст чтения."))}, nil
		case errors.As(err, &invalid):
			return generated.SearchThreads422JSONResponse{ValidationErrorJSONResponse: validationResponse(invalid)}, nil
		default:
			return nil, err
		}
	}
	response := generated.ThreadPage{Items: make([]generated.ThreadSummary, 0, len(page.Items)), NextCursor: nullable.NewNullNullable[string]()}
	for _, item := range page.Items {
		thread, err := threadResponse(item)
		if err != nil {
			return nil, err
		}
		response.Items = append(response.Items, generated.ThreadSummary{
			Id: thread.Id, Author: thread.Author, BookTitle: thread.BookTitle, BookAuthor: thread.BookAuthor, Title: thread.Title,
			TotalPages: thread.TotalPages, RequiredPages: thread.RequiredPages, SpoilerLevel: thread.SpoilerLevel,
			CreatedAt: thread.CreatedAt, UpdatedAt: thread.UpdatedAt,
		})
	}
	if page.NextCursor != nil {
		response.NextCursor.Set(*page.NextCursor)
	}
	return generated.SearchThreads200JSONResponse(response), nil
}
