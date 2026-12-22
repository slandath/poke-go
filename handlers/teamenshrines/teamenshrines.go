package teamenshrines

import (
	"context"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/pokeapi"
)

// canEnshrine requires at least one mon. Pure for testing.
func canEnshrine(memberCount int) error {
	if memberCount == 0 {
		return errors.New("Team is empty.")
	}

	return nil
}

type enshrineForm struct {
	Version string `json:"version"`
	Title   string `json:"title"`
	Notes   string `json:"notes"`
}

func (f *enshrineForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Version, rule.Required),
		rule.Field(&f.Title, rule.Max(100)),
		rule.Field(&f.Notes, rule.Max(2000)),
	)
}

// Store freezes the active roster into an enshrined memorial and starts a
// fresh active team for the same version.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[enshrineForm]()
	if err != nil {
		return web.Fail(err)
	}

	version := pokeapi.NormalizeVersion(form.Version)
	if version == "" {
		return web.Redirect("/teams").With("error", "Unknown game version.")
	}

	user := models.CurrentUser(r)
	team, err := model.Query[models.Team]().
		WhereEq("user_id", user.ID).
		WhereEq("version", version).
		WhereEq("status", models.TeamActive).
		First(r)
	if db.IsNotFound(err) {
		return web.Redirect("/teams?version="+version).With("error", "Team is empty.")
	}
	if err != nil {
		return web.Fail(err)
	}

	count, err := model.Query[models.TeamPokemon]().
		WhereEq("team_id", team.ID).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := canEnshrine(int(count)); err != nil {
		return web.Redirect("/teams?version="+version).With("error", err.Error())
	}

	now := date.Now(r)
	values := db.Values{"status": models.TeamEnshrined, "enshrined_at": now}
	if form.Title != "" {
		values["title"] = form.Title
	}
	if form.Notes != "" {
		values["notes"] = form.Notes
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &team, values); err != nil {
			return err
		}

		fresh := models.Team{UserID: user.ID, Version: version, Status: models.TeamActive}
		return model.Create(ctx, &fresh)
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/hall-of-fame?version=" + version)
}
