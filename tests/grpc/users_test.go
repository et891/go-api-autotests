package grpc

import (
	"context"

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
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	grpcmetadata "google.golang.org/grpc/metadata"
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
		settings, err := config.Load()
		require.NoError(cfg.T(), err)

		publicConnection, err := grpctransport.NewPublic(cfg, settings.GRPC)
		require.NoError(cfg.T(), err)
		defer publicConnection.Close()

		publicUsersClient := grpcclients.NewUsersClient(publicConnection)

		builder := builders.New(fake.New())
		user := builder.UserCreate()
		request := user.GRPCRequest()

		response, err := publicUsersClient.Create(cfg.Context.Raw, request)

		require.NoError(cfg.T(), err)
		require.NotNil(cfg.T(), response)
		require.NotNil(cfg.T(), response.GetUser())
		require.NotEmpty(cfg.T(), response.GetUser().GetId())

		assert.Equal(cfg.T(), request.GetEmail(), response.GetUser().GetEmail())
		assert.Equal(cfg.T(), request.GetLastName(), response.GetUser().GetLastName())
		assert.Equal(cfg.T(), request.GetFirstName(), response.GetUser().GetFirstName())
		assert.Equal(cfg.T(), request.GetMiddleName(), response.GetUser().GetMiddleName())

		cfg.T().Logf("created user with ID %s", response.GetUser().GetId())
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
		settings, err := config.Load()
		require.NoError(cfg.T(), err)

		publicConnection, err := grpctransport.NewPublic(cfg, settings.GRPC)
		require.NoError(cfg.T(), err)
		defer publicConnection.Close()

		publicUsersClient := grpcclients.NewUsersClient(publicConnection)
		authenticationClient := grpcclients.NewAuthenticationClient(publicConnection)

		builder := builders.New(fake.New())
		user := builder.UserCreate()
		userRequest := user.GRPCRequest()

		createdUser, err := publicUsersClient.Create(cfg.Context.Raw, userRequest)

		require.NoError(cfg.T(), err)
		require.NotNil(cfg.T(), createdUser)
		require.NotNil(cfg.T(), createdUser.GetUser())
		require.NotEmpty(cfg.T(), createdUser.GetUser().GetId())

		loginResponse, err := authenticationClient.Login(
			cfg.Context.Raw,
			&v1.LoginRequest{
				Email:    user.Email,
				Password: user.Password,
			},
		)

		require.NoError(cfg.T(), err)
		require.NotNil(cfg.T(), loginResponse)
		require.NotNil(cfg.T(), loginResponse.GetToken())
		require.NotEmpty(cfg.T(), loginResponse.GetToken().GetAccessToken())

		privateConnection, err := grpctransport.NewPrivate(
			cfg,
			settings.GRPC,
			loginResponse.GetToken().GetAccessToken(),
		)
		require.NoError(cfg.T(), err)
		defer privateConnection.Close()

		privateUsersClient := grpcclients.NewUsersClient(privateConnection)

		update := builder.UserUpdate()
		request := update.GRPCRequest(createdUser.GetUser().GetId())

		response, err := privateUsersClient.Update(cfg.Context.Raw, request)

		require.NoError(cfg.T(), err)
		require.NotNil(cfg.T(), response)
		require.NotNil(cfg.T(), response.GetUser())

		assert.Equal(cfg.T(), createdUser.GetUser().GetId(), response.GetUser().GetId())
		assert.Equal(cfg.T(), request.GetEmail(), response.GetUser().GetEmail())
		assert.Equal(cfg.T(), request.GetLastName(), response.GetUser().GetLastName())
		assert.Equal(cfg.T(), request.GetFirstName(), response.GetUser().GetFirstName())
		assert.Equal(cfg.T(), request.GetMiddleName(), response.GetUser().GetMiddleName())

		cfg.T().Logf("updated user with ID %s", response.GetUser().GetId())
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
		builder := builders.New(fake.New())
		user := builder.UserCreate()
		userRequest := user.GRPCRequest()

		connection, err := grpc.NewClient(
			"localhost:9000",
			grpc.WithTransportCredentials(insecure.NewCredentials()),
		)
		require.NoError(cfg.T(), err)
		defer connection.Close()

		usersClient := v1.NewUsersServiceClient(connection)
		authenticationClient := v1.NewAuthenticationServiceClient(connection)

		createdUser, err := usersClient.CreateUser(context.Background(), userRequest)

		require.NoError(cfg.T(), err)
		require.NotNil(cfg.T(), createdUser)
		require.NotNil(cfg.T(), createdUser.GetUser())
		require.NotEmpty(cfg.T(), createdUser.GetUser().GetId())

		loginResponse, err := authenticationClient.Login(
			context.Background(),
			&v1.LoginRequest{
				Email:    user.Email,
				Password: user.Password,
			},
		)

		require.NoError(cfg.T(), err)
		require.NotNil(cfg.T(), loginResponse)
		require.NotNil(cfg.T(), loginResponse.GetToken())
		require.NotEmpty(cfg.T(), loginResponse.GetToken().GetAccessToken())

		contextWithToken := grpcmetadata.NewOutgoingContext(
			context.Background(),
			grpcmetadata.Pairs(
				"authorization",
				"Bearer "+loginResponse.GetToken().GetAccessToken(),
			),
		)

		response, err := usersClient.GetMe(contextWithToken, &v1.Empty{})

		require.NoError(cfg.T(), err)
		require.NotNil(cfg.T(), response)
		require.NotNil(cfg.T(), response.GetUser())

		assert.Equal(cfg.T(), createdUser.GetUser().GetId(), response.GetUser().GetId())
		assert.Equal(cfg.T(), createdUser.GetUser().GetEmail(), response.GetUser().GetEmail())
		assert.Equal(cfg.T(), createdUser.GetUser().GetLastName(), response.GetUser().GetLastName())
		assert.Equal(cfg.T(), createdUser.GetUser().GetFirstName(), response.GetUser().GetFirstName())
		assert.Equal(cfg.T(), createdUser.GetUser().GetMiddleName(), response.GetUser().GetMiddleName())

		cfg.T().Logf("received current user with ID %s", response.GetUser().GetId())
	})
}
