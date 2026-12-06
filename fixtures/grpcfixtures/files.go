package grpcfixtures

import (
	"github.com/Nikita-Filonov/api-go-autotests-server/gen/go/v1"
	"github.com/Nikita-Filonov/axiom"
	"github.com/et891/go-api-autotests/builders"
	"github.com/et891/go-api-autotests/resources"
	"github.com/stretchr/testify/require"
)

const FileFixtureKey = "grpc-file"

type FileFixture struct {
	Data     builders.FileCreate
	Request  *v1.CreateFileRequest
	Response *v1.GetFileResponse
}

func SetFileFixture(cfg *axiom.Config) (any, func(), error) {
	builder := resources.GetBuilderResource(cfg.Runner)
	filesClient := GetFilesClientFixture(cfg)

	var fixture FileFixture

	cfg.Setup("Create fixture file", func() {
		fixture.Data = builder.FileCreate()
		fixture.Request = fixture.Data.GRPCRequest()

		var err error
		fixture.Response, err = filesClient.Create(cfg.Context.Raw, fixture.Request)
		require.NoError(cfg.T(), err)
		require.NotNil(cfg.T(), fixture.Response)
		require.NotNil(cfg.T(), fixture.Response.GetFile())
		require.NotEmpty(cfg.T(), fixture.Response.GetFile().GetId())
	})

	return fixture, nil, nil
}

func GetFileFixture(cfg *axiom.Config) FileFixture {
	return axiom.GetFixture[FileFixture](cfg, FileFixtureKey)
}
