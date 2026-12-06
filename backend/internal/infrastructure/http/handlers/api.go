package handlers

import (
	"github.com/google/uuid"
	"github.com/oapi-codegen/nullable"

	"pagemates/backend/internal/application"
	"pagemates/backend/internal/domain"
	"pagemates/backend/internal/infrastructure/http/generated"
)

type API struct {
	register      *application.RegisterUser
	login         *application.LoginUser
	profile       *application.Profile
	createThread  *application.CreateThread
	getThread     *application.GetThread
	comments      *application.Comments
	searchThreads *application.SearchThreads
}

var _ generated.StrictServerInterface = (*API)(nil)

func NewAPI(register *application.RegisterUser, login *application.LoginUser, profile *application.Profile, createThread *application.CreateThread, getThread *application.GetThread, comments *application.Comments, searchThreads *application.SearchThreads) *API {
	return &API{register: register, login: login, profile: profile, createThread: createThread, getThread: getThread, comments: comments, searchThreads: searchThreads}
}

func profileResponse(user domain.User) (generated.SelfProfile, error) {
	id, err := uuid.Parse(user.ID)
	if err != nil {
		return generated.SelfProfile{}, err
	}
	profile := generated.SelfProfile{
		Id: id, Login: user.Login, DisplayName: user.DisplayName, Bio: user.Bio,
		CreatedAt: user.CreatedAt.UTC(), UpdatedAt: user.UpdatedAt.UTC(),
		AvatarUrl:    nullable.NewNullNullable[string](),
		PremiumUntil: nullable.NewNullNullable[generated.Timestamp](),
	}
	if user.AvatarURL != nil {
		profile.AvatarUrl.Set(*user.AvatarURL)
	}
	if user.PremiumUntil != nil {
		profile.PremiumUntil.Set(user.PremiumUntil.UTC())
	}
	return profile, nil
}

func validationResponse(err *application.ValidationError) generated.ValidationErrorJSONResponse {
	fields := make([]generated.FieldError, 0, len(err.Fields))
	for _, field := range err.Fields {
		name := "body"
		if field.Field != "" {
			name += "." + field.Field
		}
		fields = append(fields, generated.FieldError{Field: name, Message: field.Message})
	}
	return generated.ValidationErrorJSONResponse(NewError(generated.VALIDATIONFAILED, "Проверьте поля запроса.", fields...))
}
