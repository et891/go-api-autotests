package httpfixtures

import (
	"github.com/Nikita-Filonov/axiom"
	"github.com/et891/go-api-autotests/builders"
	"github.com/et891/go-api-autotests/clients/httpclients"
	"github.com/et891/go-api-autotests/fixtures"
	"github.com/et891/go-api-autotests/models"
	"github.com/et891/go-api-autotests/resources"
)

const FileFixtureKey = "http-file"

type FileFixture struct {
	Data     builders.FileCreate
	Request  models.CreateFileRequest
	Response httpclients.Response[models.FileResponse]
}

func SetFileFixture(cfg *axiom.Config) (any, func(), error) {
	builder := resources.GetBuilderResource(cfg.Runner)
	assertion := fixtures.GetAssertionFixture(cfg)
	filesClient := GetFilesClientFixture(cfg)

	var fixture FileFixture

	cfg.Setup("Create fixture file", func() {
		fixture.Data = builder.FileCreate()
		fixture.Request = fixture.Data.HTTPRequest()

		var err error
		fixture.Response, err = filesClient.Create(cfg.Context.Raw, fixture.Request)
		assertion.HTTPOK(fixture.Response.StatusCode, err)
		assertion.HTTPCreateFileResponse(fixture.Response.Data, fixture.Data)
	})

	return fixture, nil, nil
}

func GetFileFixture(cfg *axiom.Config) FileFixture {
	return axiom.GetFixture[FileFixture](cfg, FileFixtureKey)
}
