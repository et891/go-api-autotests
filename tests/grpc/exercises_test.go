package grpc

import (
	v1 "github.com/Nikita-Filonov/api-go-autotests-server/gen/go/v1"
	"github.com/Nikita-Filonov/axiom"
	"github.com/et891/go-api-autotests/builders"
	"github.com/et891/go-api-autotests/metadata"
	"google.golang.org/grpc/codes"
)

func (s *suite) TestCreateExercise() {
	testCase := axiom.NewCase(
		axiom.WithCaseID("GRPC-EXERCISES-001"),
		axiom.WithCaseName("create exercise"),
		axiom.WithCaseMeta(
			axiom.WithMetaTag(metadata.TagSmoke),
			axiom.WithMetaStory(metadata.StoryCreateEntity),
			axiom.WithMetaSeverity(axiom.SeverityBlocker),
		),
	)

	s.RunCase(testCase, suiteToolset.Action(func(cfg *axiom.Config, tools *suiteTools) {
		courseFixture := tools.Course()
		create := tools.Builder.ExerciseCreate(
			builders.WithExerciseCreateCourseID(courseFixture.Response.GetCourse().GetId()),
		)

		response, err := tools.ExercisesClient().Create(cfg.Context.Raw, create.GRPCRequest())

		tools.Assertion.NoError(err)
		tools.Assertion.GRPCCreateExerciseResponse(response, create)
	}))
}

func (s *suite) TestGetExercise() {
	testCase := axiom.NewCase(
		axiom.WithCaseID("GRPC-EXERCISES-002"),
		axiom.WithCaseName("get exercise"),
		axiom.WithCaseMeta(
			axiom.WithMetaTag(metadata.TagSmoke),
			axiom.WithMetaStory(metadata.StoryGetEntity),
			axiom.WithMetaSeverity(axiom.SeverityCritical),
		),
	)

	s.RunCase(testCase, suiteToolset.Action(func(cfg *axiom.Config, tools *suiteTools) {
		exerciseFixture := tools.Exercise()

		getRequest := &v1.GetExerciseRequest{Id: exerciseFixture.Response.GetExercise().GetId()}

		response, err := tools.ExercisesClient().Get(cfg.Context.Raw, getRequest)

		tools.Assertion.NoError(err)
		tools.Assertion.GRPCGetExerciseResponse(response, exerciseFixture.Response)
	}))
}

func (s *suite) TestUpdateExercise() {
	testCase := axiom.NewCase(
		axiom.WithCaseID("GRPC-EXERCISES-003"),
		axiom.WithCaseName("update exercise"),
		axiom.WithCaseMeta(
			axiom.WithMetaStory(metadata.StoryUpdateEntity),
			axiom.WithMetaSeverity(axiom.SeverityCritical),
		),
	)

	s.RunCase(testCase, suiteToolset.Action(func(cfg *axiom.Config, tools *suiteTools) {
		exerciseFixture := tools.Exercise()
		update := tools.Builder.ExerciseUpdate()

		response, err := tools.ExercisesClient().Update(cfg.Context.Raw, update.GRPCRequest(exerciseFixture.Response.GetExercise().GetId()))

		tools.Assertion.NoError(err)
		tools.Assertion.GRPCUpdateExerciseResponse(response, update)
	}))
}

func (s *suite) TestDeleteExercise() {
	testCase := axiom.NewCase(
		axiom.WithCaseID("GRPC-EXERCISES-004"),
		axiom.WithCaseName("delete exercise"),
		axiom.WithCaseMeta(
			axiom.WithMetaStory(metadata.StoryDeleteEntity),
			axiom.WithMetaSeverity(axiom.SeverityCritical),
		),
	)

	s.RunCase(testCase, suiteToolset.Action(func(cfg *axiom.Config, tools *suiteTools) {
		exerciseFixture := tools.Exercise()
		deleteRequest := &v1.DeleteExerciseRequest{Id: exerciseFixture.Response.GetExercise().GetId()}

		response, err := tools.ExercisesClient().Delete(cfg.Context.Raw, deleteRequest)

		tools.Assertion.NoError(err)
		tools.Assertion.NotNil(response, "gRPC response")

		getRequest := &v1.GetExerciseRequest{Id: exerciseFixture.Response.GetExercise().GetId()}

		getResponse, err := tools.ExercisesClient().Get(cfg.Context.Raw, getRequest)

		tools.Assertion.GRPCError(err, codes.NotFound, "Exercise not found")
		tools.Assertion.Nil(getResponse, "gRPC response")
	}))
}

func (s *suite) TestListExercises() {
	testCase := axiom.NewCase(
		axiom.WithCaseID("GRPC-EXERCISES-005"),
		axiom.WithCaseName("list exercises"),
		axiom.WithCaseMeta(
			axiom.WithMetaStory(metadata.StoryGetEntities),
			axiom.WithMetaSeverity(axiom.SeverityCritical),
			axiom.WithMetaTag(metadata.TagSmoke),
		),
	)

	s.RunCase(testCase, suiteToolset.Action(func(cfg *axiom.Config, tools *suiteTools) {
		exerciseFixture := tools.Exercise()
		listRequest := &v1.ListExercisesRequest{CourseId: exerciseFixture.Response.GetExercise().GetCourseId()}

		response, err := tools.ExercisesClient().List(cfg.Context.Raw, listRequest)

		tools.Assertion.NoError(err)
		tools.Assertion.GRPCListExercisesResponse(response, exerciseFixture.Response)
	}))
}

func (s *suite) TestCreateExerciseWithInvalidScores() {
	testCase := axiom.NewCase(
		axiom.WithCaseID("GRPC-EXERCISES-006"),
		axiom.WithCaseName("create exercise with invalid scores"),
		axiom.WithCaseMeta(
			axiom.WithMetaStory(metadata.StoryValidateEntity),
			axiom.WithMetaSeverity(axiom.SeverityCritical),
			axiom.WithMetaTag(metadata.TagNegative),
		),
	)

	s.RunCase(testCase, suiteToolset.Action(func(cfg *axiom.Config, tools *suiteTools) {
		courseFixture := tools.Course()
		create := tools.Builder.ExerciseCreate(
			builders.WithExerciseCreateCourseID(courseFixture.Response.GetCourse().GetId()),
			builders.WithExerciseCreateMaxScore(10),
			builders.WithExerciseCreateMinScore(100),
		)

		response, err := tools.ExercisesClient().Create(cfg.Context.Raw, create.GRPCRequest())

		tools.Assertion.GRPCError(err, codes.InvalidArgument, "max score should not be less than min score")
		tools.Assertion.Nil(response, "gRPC response")
	}))
}

func (s *suite) TestGetExerciseWithUnknownID() {
	testCase := axiom.NewCase(
		axiom.WithCaseID("GRPC-EXERCISES-007"),
		axiom.WithCaseName("get exercise with unknown id"),
		axiom.WithCaseMeta(
			axiom.WithMetaStory(metadata.StoryGetEntity),
			axiom.WithMetaSeverity(axiom.SeverityCritical),
			axiom.WithMetaTag(metadata.TagNegative),
		),
	)

	s.RunCase(testCase, suiteToolset.Action(func(cfg *axiom.Config, tools *suiteTools) {
		fakeId := tools.Fake.UUID()
		getRequest := &v1.GetExerciseRequest{Id: fakeId}

		response, err := tools.ExercisesClient().Get(cfg.Context.Raw, getRequest)

		tools.Assertion.GRPCError(err, codes.NotFound, "Exercise not found")
		tools.Assertion.Nil(response, "gRPC response")
	}))
}
