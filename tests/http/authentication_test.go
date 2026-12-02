package http

import (
	"net/http"

	"github.com/Nikita-Filonov/axiom"
	"github.com/et891/go-api-autotests/fixtures/httpfixtures"
	"github.com/et891/go-api-autotests/metadata"
	"github.com/et891/go-api-autotests/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func (s *suite) TestLogin() {
	testCase := axiom.NewCase(
		axiom.WithCaseName("login with correct email and password"),
		axiom.WithCaseMeta(
			axiom.WithMetaTag(metadata.TagSmoke),
			axiom.WithMetaStory(metadata.StoryLogin),
			axiom.WithMetaSeverity(axiom.SeverityBlocker),
		),
	)

	s.RunCase(testCase, func(cfg *axiom.Config) {
		userFixture := httpfixtures.GetUserFixture(cfg)
		authenticationClient := httpfixtures.GetAuthenticationClientFixture(cfg)

		request := models.LoginRequest{
			Email:    userFixture.Request.Email,
			Password: userFixture.Request.Password,
		}
		response, err := authenticationClient.Login(cfg.Context.Raw, request)
		require.NoError(cfg.T(), err)
		require.Equal(cfg.T(), http.StatusOK, response.StatusCode)

		assert.Equal(cfg.T(), "bearer", response.Data.Token.TokenType)
		assert.NotEmpty(cfg.T(), response.Data.Token.AccessToken)
		assert.NotEmpty(cfg.T(), response.Data.Token.RefreshToken)

		cfg.T().Logf("user %s successfully logged in", request.Email)
	})
}
