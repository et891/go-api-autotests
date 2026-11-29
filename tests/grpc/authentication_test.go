package grpc

import (
	"github.com/Nikita-Filonov/api-go-autotests-server/gen/go/v1"
	"github.com/Nikita-Filonov/axiom"
	"github.com/et891/go-api-autotests/builders"
	"github.com/et891/go-api-autotests/clients/grpcclients"
	"github.com/et891/go-api-autotests/config"
	"github.com/et891/go-api-autotests/fake"
	"github.com/et891/go-api-autotests/metadata"
	"github.com/et891/go-api-autotests/transport/grpctransport"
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
		settings, err := config.Load()
		require.NoError(cfg.T(), err)

		connection, err := grpctransport.NewPublic(cfg, settings.GRPC)
		require.NoError(cfg.T(), err)
		defer connection.Close()

		usersClient := grpcclients.NewUsersClient(connection)
		authenticationClient := grpcclients.NewAuthenticationClient(connection)

		builder := builders.New(fake.New())
		user := builder.UserCreate()
		userRequest := user.GRPCRequest()

		createdUser, err := usersClient.Create(cfg.Context.Raw, userRequest)

		require.NoError(cfg.T(), err)
		require.NotNil(cfg.T(), createdUser)
		require.NotNil(cfg.T(), createdUser.GetUser())
		require.NotEmpty(cfg.T(), createdUser.GetUser().GetId())

		request := &v1.LoginRequest{
			Email:    user.Email,
			Password: user.Password,
		}

		response, err := authenticationClient.Login(cfg.Context.Raw, request)

		require.NoError(cfg.T(), err)
		require.NotNil(cfg.T(), response)
		require.NotNil(cfg.T(), response.GetToken())

		assert.Equal(cfg.T(), "bearer", response.GetToken().GetTokenType())
		assert.NotEmpty(cfg.T(), response.GetToken().GetAccessToken())
		assert.NotEmpty(cfg.T(), response.GetToken().GetRefreshToken())

		cfg.T().Logf("user %s successfully logged in", user.Email)
	})
}
