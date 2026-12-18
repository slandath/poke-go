package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Team = factory.New(func(fake *factory.Faker) models.Team {
	return models.Team{
		Version: "red",
		Status:  models.TeamActive,
	}
})
