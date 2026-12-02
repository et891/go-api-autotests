package http

import (
	"net/http"

	"github.com/Nikita-Filonov/axiom"
	"github.com/et891/go-api-autotests/clients/httpclients"
	"github.com/et891/go-api-autotests/fixtures/httpfixtures"
	"github.com/et891/go-api-autotests/metadata"
	"github.com/et891/go-api-autotests/resources"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func (s *suite) TestCreateUser() {
	testCase := axiom.NewCase(
		axiom.WithCaseName("create user"),
		axiom.WithCaseMeta(
			axiom.WithMetaTag(metadata.TagSmoke),
			axiom.WithMetaStory(metadata.StoryCreateEntity),
			axiom.WithMetaSeverity(axiom.SeverityBlocker),
		),
	)

	s.RunCase(testCase, func(cfg *axiom.Config) {
		builder := resources.GetBuilderResource(cfg.Runner)
		usersClient := httpfixtures.GetPublicUsersClientFixture(cfg)

		user := builder.UserCreate()
		request := user.HTTPRequest()

		response, err := usersClient.Create(cfg.Context.Raw, request)

		require.NoError(cfg.T(), err)
		require.Equal(cfg.T(), http.StatusOK, response.StatusCode)
		require.NotEmpty(cfg.T(), response.Data.User.ID)

		assert.Equal(cfg.T(), request.Email, response.Data.User.Email)
		assert.Equal(cfg.T(), request.LastName, response.Data.User.LastName)
		assert.Equal(cfg.T(), request.FirstName, response.Data.User.FirstName)
		assert.Equal(cfg.T(), request.MiddleName, response.Data.User.MiddleName)

		cfg.T().Logf("created user with ID %s", response.Data.User.ID)
	})
}

func (s *suite) TestUpdateUser() {
	testCase := axiom.NewCase(
		axiom.WithCaseName("update user"),
		axiom.WithCaseMeta(
			axiom.WithMetaStory(metadata.StoryUpdateEntity),
			axiom.WithMetaSeverity(axiom.SeverityCritical),
		),
	)

	s.RunCase(testCase, func(cfg *axiom.Config) {
		builder := resources.GetBuilderResource(cfg.Runner)

		userFixture := httpfixtures.GetUserFixture(cfg)
		privateTransportFixture := httpfixtures.GetPrivateTransportFixture(cfg)

		privateUsersClient := httpclients.NewUsersClient(privateTransportFixture)

		update := builder.UserUpdate()
		request := update.HTTPRequest()

		response, err := privateUsersClient.Update(
			cfg.Context.Raw,
			userFixture.Response.Data.User.ID,
			request,
		)

		require.NoError(cfg.T(), err)
		require.Equal(cfg.T(), http.StatusOK, response.StatusCode)

		assert.Equal(cfg.T(), userFixture.Response.Data.User.ID, response.Data.User.ID)
		assert.Equal(cfg.T(), *request.Email, response.Data.User.Email)
		assert.Equal(cfg.T(), *request.LastName, response.Data.User.LastName)
		assert.Equal(cfg.T(), *request.FirstName, response.Data.User.FirstName)
		assert.Equal(cfg.T(), *request.MiddleName, response.Data.User.MiddleName)

		cfg.T().Logf("updated user with ID %s", response.Data.User.ID)
	})
}

func (s *suite) TestGetUserMe() {
	testCase := axiom.NewCase(
		axiom.WithCaseName("get user me"),
		axiom.WithCaseMeta(
			axiom.WithMetaTag(metadata.TagSmoke),
			axiom.WithMetaStory(metadata.StoryGetEntity),
			axiom.WithMetaSeverity(axiom.SeverityCritical),
		),
	)

	s.RunCase(testCase, func(cfg *axiom.Config) {

		userFixture := httpfixtures.GetUserFixture(cfg)
		privateTransportFixture := httpfixtures.GetPrivateTransportFixture(cfg)

		privateUsersClient := httpclients.NewUsersClient(privateTransportFixture)

		response, err := privateUsersClient.GetMe(cfg.Context.Raw)

		require.NoError(cfg.T(), err)
		require.Equal(cfg.T(), http.StatusOK, response.StatusCode)

		assert.Equal(cfg.T(), userFixture.Response.Data.User.ID, response.Data.User.ID)
		assert.Equal(cfg.T(), userFixture.Response.Data.User.Email, response.Data.User.Email)
		assert.Equal(cfg.T(), userFixture.Response.Data.User.LastName, response.Data.User.LastName)
		assert.Equal(cfg.T(), userFixture.Response.Data.User.FirstName, response.Data.User.FirstName)
		assert.Equal(cfg.T(), userFixture.Response.Data.User.MiddleName, response.Data.User.MiddleName)

		cfg.T().Logf("received current user with ID %s", response.Data.User.ID)
	})
}
