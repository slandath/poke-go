package feature_test

import (
	"testing"

	"go.laravel.com/auth/social"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func createUser(t testing.TB, client *laraveltest.Client, mutate func(*models.User)) *models.User {
	t.Helper()
	user := client.Create(factories.User, func(user *models.User) {
		if mutate != nil {
			mutate(user)
		}
	})
	return &user
}

// signedInClient returns a test client signed in as a new user. Every page
// except login, OAuth and /up requires sign-in.
func signedInClient(t testing.TB) *laraveltest.Client {
	t.Helper()
	client := tests.New(t)

	return client.ActingAs(createUser(t, client, nil))
}

func githubProfile() *social.Profile {
	return &social.Profile{
		ID:            "github-123",
		Name:          "Ash Ketchum",
		Nickname:      "ashketchum",
		Email:         "ash@example.com",
		EmailVerified: true,
	}
}

func discordProfile() *social.Profile {
	return &social.Profile{
		ID:            "discord-456",
		Name:          "Misty",
		Nickname:      "misty",
		Email:         "misty@example.com",
		EmailVerified: true,
	}
}

func TestLoginPageShowsProviders(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertOK().
		AssertSee("Continue with GitHub").
		AssertSee("Continue with Discord")
}

func TestLoggedInUsersLeaveTheLoginPage(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)

	client.ActingAs(user).Get("/login").AssertRedirect("/")
	client.ActingAs(user).Get("/").AssertRedirect("/teams")
}

func TestPeopleCanSignUpWithGitHub(t *testing.T) {
	client := tests.New(t)
	github := client.FakeSocial(social.GitHub, githubProfile())

	github.Get("/auth/github/redirect").AssertRedirect("https://social.fake/github/authorize")
	github.Get("/auth/github/callback").AssertRedirect("/teams")

	client.Get("/").AssertOK().AssertSee("Ash Ketchum")
	client.AssertDatabaseHas("users", db.Values{
		"email":       "ash@example.com",
		"provider":    "github",
		"provider_id": "github-123",
	})
}

func TestPeopleCanSignUpWithDiscord(t *testing.T) {
	client := tests.New(t)
	discord := client.FakeSocial("discord", discordProfile())

	discord.Get("/auth/discord/callback").AssertRedirect("/teams")

	client.AssertDatabaseHas("users", db.Values{
		"email":       "misty@example.com",
		"provider":    "discord",
		"provider_id": "discord-456",
	})
}

func TestSecondProviderLinksByVerifiedEmail(t *testing.T) {
	client := tests.New(t)
	existing := client.Create(factories.User, func(user *models.User) {
		user.Email = "ash@example.com"
	})
	github := client.FakeSocial(social.GitHub, githubProfile())

	github.Get("/auth/github/callback").AssertRedirect("/teams")

	client.AssertDatabaseMissing("users", db.Values{"email": "ash@example.com", "id": existing.ID + 1})
	client.AssertDatabaseHas("users", db.Values{
		"email":       "ash@example.com",
		"provider":    "github",
		"provider_id": "github-123",
	})
}

func TestUnverifiedEmailsCannotSignUp(t *testing.T) {
	client := tests.New(t)
	profile := githubProfile()
	profile.EmailVerified = false
	github := client.FakeSocial(social.GitHub, profile)

	github.Get("/auth/github/callback").AssertRedirect("/login")

	client.AssertDatabaseMissing("users", db.Values{"email": "ash@example.com"})
}

func TestCancelledLoginsReturnToLogin(t *testing.T) {
	client := tests.New(t)

	client.FakeSocialDenied(social.GitHub).Get("/auth/github/callback").AssertRedirect("/login").
		AssertSee("Login was cancelled.")
}

func TestUnknownProvidersAreNotFound(t *testing.T) {
	client := tests.New(t)

	client.Get("/auth/twitter/redirect").AssertStatus(404)
}

func TestGuestsCannotLogOut(t *testing.T) {
	client := tests.New(t)

	client.Post("/logout", nil).AssertRedirect("/login")
}

func TestPeopleCanLogOut(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)

	signedIn := client.ActingAs(user)
	signedIn.Post("/logout", nil).AssertRedirect("/login")

	client.Get("/login").AssertOK()
}

func TestSecondProviderLinksRegardlessOfEmailCase(t *testing.T) {
	client := tests.New(t)
	existing := createUser(t, client, func(user *models.User) {
		user.Email = "Ash@Example.com"
	})

	client.FakeSocial(social.GitHub, githubProfile()).
		Get("/auth/github/callback").AssertRedirect("/teams")

	client.AssertDatabaseMissing("users", db.Values{"email": "ash@example.com"})
	client.AssertDatabaseHas("users", db.Values{"id": existing.ID, "provider": "github"})
}
