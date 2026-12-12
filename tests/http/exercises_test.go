package http

import (
	"net/http"

	"github.com/Nikita-Filonov/axiom"
	"github.com/et891/go-api-autotests/builders"
	"github.com/et891/go-api-autotests/metadata"
	"github.com/et891/go-api-autotests/models"
)

func (s *suite) TestCreateExercise() {
	testCase := axiom.NewCase(
		axiom.WithCaseID("HTTP-EXERCISES-001"),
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
			builders.WithExerciseCreateCourseID(courseFixture.Response.Data.Course.ID),
		)

		response, err := tools.ExercisesClient().Create(cfg.Context.Raw, create.HTTPRequest())

		tools.Assertion.HTTPOK(response.StatusCode, err)
		tools.Assertion.HTTPCreateExerciseResponse(response.Data, create)
	}))
}

func (s *suite) TestGetExercise() {
	testCase := axiom.NewCase(
		axiom.WithCaseID("HTTP-EXERCISES-002"),
		axiom.WithCaseName("get exercise"),
		axiom.WithCaseMeta(
			axiom.WithMetaTag(metadata.TagSmoke),
			axiom.WithMetaStory(metadata.StoryGetEntity),
			axiom.WithMetaSeverity(axiom.SeverityCritical),
		),
	)

	s.RunCase(testCase, suiteToolset.Action(func(cfg *axiom.Config, tools *suiteTools) {
		exerciseFixture := tools.Exercise()

		response, err := tools.ExercisesClient().Get(cfg.Context.Raw, exerciseFixture.Response.Data.Exercise.ID)

		tools.Assertion.HTTPOK(response.StatusCode, err)
		tools.Assertion.HTTPGetExerciseResponse(response.Data, exerciseFixture.Response.Data)
	}))
}

func (s *suite) TestUpdateExercise() {
	testCase := axiom.NewCase(
		axiom.WithCaseID("HTTP-EXERCISES-003"),
		axiom.WithCaseName("update exercise"),
		axiom.WithCaseMeta(
			axiom.WithMetaStory(metadata.StoryUpdateEntity),
			axiom.WithMetaSeverity(axiom.SeverityCritical),
		),
	)

	s.RunCase(testCase, suiteToolset.Action(func(cfg *axiom.Config, tools *suiteTools) {
		exerciseFixture := tools.Exercise()
		update := tools.Builder.ExerciseUpdate()

		response, err := tools.ExercisesClient().Update(cfg.Context.Raw, exerciseFixture.Response.Data.Exercise.ID, update.HTTPRequest())

		tools.Assertion.HTTPOK(response.StatusCode, err)
		tools.Assertion.HTTPUpdateExerciseResponse(response.Data, update)
	}))
}

func (s *suite) TestDeleteExercise() {
	testCase := axiom.NewCase(
		axiom.WithCaseID("HTTP-EXERCISES-004"),
		axiom.WithCaseName("delete exercise"),
		axiom.WithCaseMeta(
			axiom.WithMetaStory(metadata.StoryDeleteEntity),
			axiom.WithMetaSeverity(axiom.SeverityCritical),
		),
	)

	s.RunCase(testCase, suiteToolset.Action(func(cfg *axiom.Config, tools *suiteTools) {
		exerciseFixture := tools.Exercise()

		response, err1 := tools.ExercisesClient().Delete(cfg.Context.Raw, exerciseFixture.Response.Data.Exercise.ID)

		tools.Assertion.HTTPOK(response.StatusCode, err1)

		getResponse, err2 := tools.ExercisesClient().Get(cfg.Context.Raw, exerciseFixture.Response.Data.Exercise.ID)

		tools.Assertion.NoError(err2)
		tools.Assertion.HTTPStatus(getResponse.StatusCode, http.StatusNotFound)
		tools.Assertion.HTTPError(getResponse.APIError, "Exercise not found")
	}))
}

func (s *suite) TestListExercises() {
	testCase := axiom.NewCase(
		axiom.WithCaseID("HTTP-EXERCISES-005"),
		axiom.WithCaseName("list exercises"),
		axiom.WithCaseMeta(
			axiom.WithMetaStory(metadata.StoryGetEntities),
			axiom.WithMetaSeverity(axiom.SeverityCritical),
			axiom.WithMetaTag(metadata.TagSmoke),
		),
	)

	s.RunCase(testCase, suiteToolset.Action(func(cfg *axiom.Config, tools *suiteTools) {
		exerciseFixture := tools.Exercise()
		query := models.ListExercisesQuery{
			CourseID: exerciseFixture.Response.Data.Exercise.CourseID,
		}

		response, err := tools.ExercisesClient().List(cfg.Context.Raw, query)

		tools.Assertion.HTTPOK(response.StatusCode, err)
		tools.Assertion.HTTPListExercisesResponse(response.Data, exerciseFixture.Response.Data)
	}))
}

func (s *suite) TestCreateExerciseWithInvalidScores() {
	testCase := axiom.NewCase(
		axiom.WithCaseID("HTTP-EXERCISES-006"),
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
			builders.WithExerciseCreateCourseID(courseFixture.Response.Data.Course.ID),
			builders.WithExerciseCreateMaxScore(10),
			builders.WithExerciseCreateMinScore(100),
		)

		response, err := tools.ExercisesClient().Create(cfg.Context.Raw, create.HTTPRequest())

		tools.Assertion.NoError(err)
		tools.Assertion.HTTPStatus(response.StatusCode, http.StatusUnprocessableEntity)
		tools.Assertion.HTTPError(response.APIError, "max score should not be less than min score")
	}))
}

func (s *suite) TestGetExerciseWithUnknownID() {
	testCase := axiom.NewCase(
		axiom.WithCaseID("HTTP-EXERCISES-007"),
		axiom.WithCaseName("get exercise with unknown id"),
		axiom.WithCaseMeta(
			axiom.WithMetaStory(metadata.StoryGetEntity),
			axiom.WithMetaSeverity(axiom.SeverityCritical),
			axiom.WithMetaTag(metadata.TagNegative),
		),
	)

	s.RunCase(testCase, suiteToolset.Action(func(cfg *axiom.Config, tools *suiteTools) {
		fakeId := tools.Fake.UUID()

		response, err := tools.ExercisesClient().Get(cfg.Context.Raw, fakeId)

		tools.Assertion.NoError(err)
		tools.Assertion.HTTPStatus(response.StatusCode, http.StatusNotFound)
		tools.Assertion.HTTPError(response.APIError, "Exercise not found")
	}))
}
