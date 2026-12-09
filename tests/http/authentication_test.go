package http

import (
	"github.com/Nikita-Filonov/axiom"
	"github.com/et891/go-api-autotests/metadata"
	"github.com/et891/go-api-autotests/models"
)

func (s *suite) TestLogin() {
	testCase := axiom.NewCase(
		axiom.WithCaseID("HTTP-AUTHENTICATION-001"),
		axiom.WithCaseName("login with correct email and password"),
		axiom.WithCaseMeta(
			axiom.WithMetaTag(metadata.TagSmoke),
			axiom.WithMetaStory(metadata.StoryLogin),
			axiom.WithMetaSeverity(axiom.SeverityBlocker),
		),
	)

	s.RunCase(testCase, suiteToolset.Action(func(cfg *axiom.Config, tools *suiteTools) {
		userFixture := tools.User()
		request := models.LoginRequest{
			Email:    userFixture.Request.Email,
			Password: userFixture.Request.Password,
		}
		response, err := tools.AuthenticationClient().Login(cfg.Context.Raw, request)

		tools.Assertion.HTTPOK(response.StatusCode, err)
		tools.Assertion.HTTPLoginResponse(response.Data)
	}))
}
