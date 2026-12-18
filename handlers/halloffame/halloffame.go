package halloffame

import (
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/support/pokeapi"
)

type memorialView struct {
	ID          int64
	Version     string
	Title       string
	Notes       string
	EnshrinedAt string
	Members     []string
}

type indexPage struct {
	Version   string
	Versions  []string
	Memorials []memorialView
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	var filter struct {
		Version string `json:"version"`
	}
	if err := r.QueryInto(&filter); err != nil {
		return web.Fail(err)
	}
	version := ""
	if filter.Version != "" {
		version = pokeapi.NormalizeVersion(filter.Version)
		if version == "" {
			return web.Redirect("/hall-of-fame").With("status", "Unknown game version.")
		}
	}

	query := model.Query[models.Team]().
		WhereEq("user_id", user.ID).
		WhereEq("status", models.TeamEnshrined).
		OrderByDesc("enshrined_at").
		OrderByDesc("id")
	if version != "" {
		query = query.WhereEq("version", version)
	}

	memorials, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	page := indexPage{Version: version, Versions: pokeapi.GameVersions}
	for _, memorial := range memorials {
		members, err := model.Query[models.TeamPokemon]().
			WhereEq("team_id", memorial.ID).
			OrderBy("id").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}

		view := memorialView{
			ID:      memorial.ID,
			Version: memorial.Version,
		}
		if memorial.Title != nil {
			view.Title = *memorial.Title
		}
		if memorial.Notes != nil {
			view.Notes = *memorial.Notes
		}
		if memorial.EnshrinedAt != nil {
			view.EnshrinedAt = memorial.EnshrinedAt.Format("2006-01-02")
		}
		for _, member := range members {
			view.Members = append(view.Members, member.Name)
		}
		page.Memorials = append(page.Memorials, view)
	}

	return web.View("halloffame.index", page)
}

func Destroy(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return web.Abort(400)
	}

	user := models.CurrentUser(r)
	memorial, err := model.Query[models.Team]().
		WhereEq("user_id", user.ID).
		WhereEq("id", id).
		WhereEq("status", models.TeamEnshrined).
		First(r)
	if db.IsNotFound(err) {
		return web.Abort(404)
	}
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &memorial); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/hall-of-fame")
}
