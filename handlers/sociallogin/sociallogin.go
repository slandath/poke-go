package sociallogin

import (
	"cmp"
	"context"
	"errors"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Redirect(r *web.Request) *web.Response {
	return social.Redirect(r, social.Provider(r.PathValue("provider")))
}

func Callback(r *web.Request) *web.Response {
	profile, err := social.User(r, social.Provider(r.PathValue("provider")))
	if errors.Is(err, social.ErrDenied) {
		return web.Redirect("/login").With("error", "Login was cancelled.")
	}
	if err != nil {
		return web.Fail(err)
	}

	user, err := findOrCreateUser(r, profile)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return web.Redirect("/login").With("error", "We couldn't confirm your email address.")
	}

	if err := auth.Login(r, user, true); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntended("/teams")
}

func findOrCreateUser(ctx context.Context, profile *social.Profile) (*models.User, error) {
	linked, err := model.Query[models.User]().
		WhereEq("provider", profile.Provider).
		WhereEq("provider_id", profile.ID).
		First(ctx)
	if err == nil {
		return &linked, nil
	}
	if !db.IsNotFound(err) {
		return nil, err
	}

	email := profile.VerifiedEmail()
	if email == "" {
		return nil, nil
	}

	// Providers can report the same address with different casing.
	user, err := model.Query[models.User]().
		WhereRaw("lower(email) = ?", strings.ToLower(email)).
		OrderBy("id").
		First(ctx)
	if db.IsNotFound(err) {
		now := date.Now(ctx)
		user = models.User{
			Name:            cmp.Or(profile.Name, email),
			Email:           email,
			EmailVerifiedAt: &now,
			Provider:        &profile.Provider,
			ProviderID:      &profile.ID,
		}

		return &user, model.Create(ctx, &user)
	}
	if err != nil {
		return nil, err
	}

	if user.EmailVerifiedAt == nil {
		if err := model.Update(ctx, &user, db.Values{"password": nil, "email_verified_at": date.Now(ctx)}); err != nil {
			return nil, err
		}
	}
	if user.Provider == nil {
		if err := model.Update(ctx, &user, db.Values{"provider": profile.Provider, "provider_id": profile.ID}); err != nil {
			return nil, err
		}
	}

	return &user, nil
}
