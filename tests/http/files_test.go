package http

import (
	"net/http"

	"github.com/Nikita-Filonov/axiom"
	"github.com/et891/go-api-autotests/metadata"
)

func (s *suite) TestCreateFile() {
	testCase := axiom.NewCase(
		axiom.WithCaseID("HTTP-FILES-002"),
		axiom.WithCaseName("create file"),
		axiom.WithCaseMeta(
			axiom.WithMetaTag(metadata.TagSmoke),
			axiom.WithMetaStory(metadata.StoryCreateEntity),
			axiom.WithMetaSeverity(axiom.SeverityBlocker),
		),
	)

	s.RunCase(testCase, suiteToolset.Action(func(cfg *axiom.Config, tools *suiteTools) {
		create := tools.Builder.FileCreate()

		createResponse, err := tools.FilesClient().Create(
			cfg.Context.Raw,
			create.HTTPRequest(),
		)
		tools.Assertion.HTTPOK(createResponse.StatusCode, err)

		tools.Assertion.HTTPCreateFileResponse(createResponse.Data, create)
	}))
}

func (s *suite) TestGetFile() {
	testCase := axiom.NewCase(
		axiom.WithCaseID("HTTP-FILES-003"),
		axiom.WithCaseName("get file"),
		axiom.WithCaseMeta(
			axiom.WithMetaTag(metadata.TagSmoke),
			axiom.WithMetaStory(metadata.StoryGetEntity),
			axiom.WithMetaSeverity(axiom.SeverityCritical),
		),
	)

	s.RunCase(testCase, suiteToolset.Action(func(cfg *axiom.Config, tools *suiteTools) {
		file := tools.File()

		getResponse, err := tools.FilesClient().Get(
			cfg.Context.Raw,
			file.Response.Data.File.ID,
		)
		tools.Assertion.HTTPOK(getResponse.StatusCode, err)

		tools.Assertion.HTTPGetFileResponse(getResponse.Data, file.Response.Data)
	}))
}

func (s *suite) TestGetFileWithUnknownID() {
	testCase := axiom.NewCase(
		axiom.WithCaseID("HTTP-FILES-004"),
		axiom.WithCaseName("get file with unknown id"),
		axiom.WithCaseMeta(
			axiom.WithMetaTag(metadata.TagNegative),
			axiom.WithMetaStory(metadata.StoryGetEntity),
			axiom.WithMetaSeverity(axiom.SeverityCritical),
		),
	)

	s.RunCase(testCase, suiteToolset.Action(func(cfg *axiom.Config, tools *suiteTools) {
		fakeId := tools.Fake.UUID()

		getResponse, err := tools.FilesClient().Get(
			cfg.Context.Raw,
			fakeId,
		)

		tools.Assertion.NoError(err)
		tools.Assertion.HTTPStatus(getResponse.StatusCode, http.StatusNotFound)
		tools.Assertion.HTTPError(getResponse.APIError, "File not found")
	}))
}

func (s *suite) TestDeleteFile() {
	testCase := axiom.NewCase(
		axiom.WithCaseID("HTTP-FILES-001"),
		axiom.WithCaseName("delete file"),
		axiom.WithCaseMeta(
			axiom.WithMetaStory(metadata.StoryDeleteEntity),
			axiom.WithMetaSeverity(axiom.SeverityCritical),
		),
	)

	s.RunCase(testCase, suiteToolset.Action(func(cfg *axiom.Config, tools *suiteTools) {
		fileFixture := tools.File()
		deleteResponse, err := tools.FilesClient().Delete(
			cfg.Context.Raw,
			fileFixture.Response.Data.File.ID,
		)
		tools.Assertion.HTTPOK(deleteResponse.StatusCode, err)

		getResponse, err := tools.FilesClient().Get(
			cfg.Context.Raw,
			fileFixture.Response.Data.File.ID,
		)
		tools.Assertion.NoError(err)
		tools.Assertion.HTTPStatus(getResponse.StatusCode, http.StatusNotFound)
		tools.Assertion.HTTPError(getResponse.APIError, "File not found")
	}))
}
