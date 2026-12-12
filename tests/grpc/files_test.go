package grpc

import (
	"github.com/Nikita-Filonov/api-go-autotests-server/gen/go/v1"
	"github.com/Nikita-Filonov/axiom"
	"github.com/et891/go-api-autotests/metadata"
	"google.golang.org/grpc/codes"
)

func (s *suite) TestDeleteFile() {
	testCase := axiom.NewCase(
		axiom.WithCaseID("GRPC-FILES-001"),
		axiom.WithCaseName("delete file"),
		axiom.WithCaseMeta(
			axiom.WithMetaStory(metadata.StoryDeleteEntity),
			axiom.WithMetaSeverity(axiom.SeverityCritical),
		),
	)

	s.RunCase(testCase, suiteToolset.Action(func(cfg *axiom.Config, tools *suiteTools) {
		fileFixture := tools.File()

		deleteRequest := &v1.DeleteFileRequest{Id: fileFixture.Response.GetFile().GetId()}
		deleteResponse, err := tools.FilesClient().Delete(cfg.Context.Raw, deleteRequest)
		tools.Assertion.NoError(err)
		tools.Assertion.NotNil(deleteResponse, "delete file response")

		getRequest := &v1.GetFileRequest{Id: fileFixture.Response.GetFile().GetId()}
		getResponse, err := tools.FilesClient().Get(cfg.Context.Raw, getRequest)
		tools.Assertion.GRPCError(err, codes.NotFound, "File not found")
		tools.Assertion.Nil(getResponse, "gRPC response")
	}))
}

func (s *suite) TestCreateFile() {
	testCase := axiom.NewCase(
		axiom.WithCaseID("GRPC-FILES-002"),
		axiom.WithCaseName("create file"),
		axiom.WithCaseMeta(
			axiom.WithMetaStory(metadata.StoryCreateEntity),
			axiom.WithMetaSeverity(axiom.SeverityBlocker),
			axiom.WithMetaTag(metadata.TagSmoke),
		),
	)

	s.RunCase(testCase, suiteToolset.Action(func(cfg *axiom.Config, tools *suiteTools) {
		create := tools.Builder.FileCreate()

		createResponse, err := tools.FilesClient().Create(
			cfg.Context.Raw,
			create.GRPCRequest(),
		)
		tools.Assertion.NoError(err)

		tools.Assertion.GRPCCreateFileResponse(createResponse, create)
	}))
}

func (s *suite) TestGetFile() {
	testCase := axiom.NewCase(
		axiom.WithCaseID("GRPC-FILES-003"),
		axiom.WithCaseName("get file"),
		axiom.WithCaseMeta(
			axiom.WithMetaTag(metadata.TagSmoke),
			axiom.WithMetaStory(metadata.StoryGetEntity),
			axiom.WithMetaSeverity(axiom.SeverityCritical),
		),
	)

	s.RunCase(testCase, suiteToolset.Action(func(cfg *axiom.Config, tools *suiteTools) {
		file := tools.File()
		request := &v1.GetFileRequest{Id: file.Response.GetFile().GetId()}

		getResponse, err := tools.FilesClient().Get(
			cfg.Context.Raw,
			request,
		)
		tools.Assertion.NoError(err)

		tools.Assertion.GRPCGetFileResponse(getResponse, file.Response)
	}))
}

func (s *suite) TestGetFileWithUnknownID() {
	testCase := axiom.NewCase(
		axiom.WithCaseID("GRPC-FILES-004"),
		axiom.WithCaseName("get file with unknown id"),
		axiom.WithCaseMeta(
			axiom.WithMetaTag(metadata.TagNegative),
			axiom.WithMetaStory(metadata.StoryGetEntity),
			axiom.WithMetaSeverity(axiom.SeverityCritical),
		),
	)

	s.RunCase(testCase, suiteToolset.Action(func(cfg *axiom.Config, tools *suiteTools) {
		fakeId := tools.Fake.UUID()
		request := &v1.GetFileRequest{Id: fakeId}

		getResponse, err := tools.FilesClient().Get(
			cfg.Context.Raw,
			request,
		)

		tools.Assertion.GRPCError(err, codes.NotFound, "File not found")
		tools.Assertion.Nil(getResponse, "gRPC response")
	}))
}
