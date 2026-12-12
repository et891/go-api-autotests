package http

import (
	"net/http"

	"github.com/Nikita-Filonov/axiom"
	"github.com/et891/go-api-autotests/builders"
	"github.com/et891/go-api-autotests/metadata"
	"github.com/et891/go-api-autotests/models"
)

func (s *suite) TestListCourses() {
	testCase := axiom.NewCase(
		axiom.WithCaseID("HTTP-COURSES-001"),
		axiom.WithCaseName("list courses"),
		axiom.WithCaseMeta(
			axiom.WithMetaTag(metadata.TagSmoke),
			axiom.WithMetaStory(metadata.StoryGetEntities),
			axiom.WithMetaSeverity(axiom.SeverityCritical),
		),
	)

	s.RunCase(testCase, suiteToolset.Action(func(cfg *axiom.Config, tools *suiteTools) {
		courseFixture := tools.Course()
		query := models.ListCoursesQuery{
			UserID: courseFixture.Response.Data.Course.CreatedByUser.ID,
		}
		response, err := tools.CoursesClient().List(cfg.Context.Raw, query)

		tools.Assertion.HTTPOK(response.StatusCode, err)
		tools.Assertion.HTTPListCoursesResponse(response.Data, courseFixture.Response.Data)
	}))
}

func (s *suite) TestCreateCourseWithEmptyTitle() {
	testCase := axiom.NewCase(
		axiom.WithCaseID("HTTP-COURSES-002"),
		axiom.WithCaseName("create course with empty title"),
		axiom.WithCaseMeta(
			axiom.WithMetaTag(metadata.TagNegative),
			axiom.WithMetaStory(metadata.StoryValidateEntity),
			axiom.WithMetaSeverity(axiom.SeverityCritical),
		),
	)

	s.RunCase(testCase, suiteToolset.Action(func(cfg *axiom.Config, tools *suiteTools) {
		userFixture := tools.User()
		fileFixture := tools.File()
		create := tools.Builder.CourseCreate(
			builders.WithCourseCreateTitle(""),
			builders.WithCourseCreatePreviewFileID(fileFixture.Response.Data.File.ID),
			builders.WithCourseCreateCreatedByUserID(userFixture.Response.Data.User.ID),
		)
		response, err := tools.CoursesClient().Create(cfg.Context.Raw, create.HTTPRequest())

		tools.Assertion.NoError(err)
		tools.Assertion.HTTPStatus(response.StatusCode, http.StatusUnprocessableEntity)
		tools.Assertion.HTTPError(response.APIError, "title and description are required")
	}))
}

func (s *suite) TestCreateCourse() {
	testCase := axiom.NewCase(
		axiom.WithCaseID("HTTP-COURSES-003"),
		axiom.WithCaseName("create course"),
		axiom.WithCaseMeta(
			axiom.WithMetaTag(metadata.TagSmoke),
			axiom.WithMetaStory(metadata.StoryCreateEntity),
			axiom.WithMetaSeverity(axiom.SeverityBlocker),
		),
	)

	s.RunCase(testCase, suiteToolset.Action(func(cfg *axiom.Config, tools *suiteTools) {
		userFixture := tools.User()
		fileFixture := tools.File()
		create := tools.Builder.CourseCreate(
			builders.WithCourseCreatePreviewFileID(fileFixture.Response.Data.File.ID),
			builders.WithCourseCreateCreatedByUserID(userFixture.Response.Data.User.ID),
		)
		response, err := tools.CoursesClient().Create(cfg.Context.Raw, create.HTTPRequest())

		tools.Assertion.HTTPOK(response.StatusCode, err)
		tools.Assertion.HTTPCreateCourseResponse(response.Data, create)
	}))
}

func (s *suite) TestUpdateCourseWithEmptyDescription() {
	testCase := axiom.NewCase(
		axiom.WithCaseID("HTTP-COURSES-004"),
		axiom.WithCaseName("update course with empty description"),
		axiom.WithCaseMeta(
			axiom.WithMetaTag(metadata.TagNegative),
			axiom.WithMetaStory(metadata.StoryValidateEntity),
			axiom.WithMetaSeverity(axiom.SeverityCritical),
		),
	)

	s.RunCase(testCase, suiteToolset.Action(func(cfg *axiom.Config, tools *suiteTools) {
		course := tools.Course()

		update := tools.Builder.CourseUpdate(
			builders.WithCourseUpdateDescription(""),
		)
		response, err := tools.CoursesClient().Update(cfg.Context.Raw, course.Response.Data.Course.ID, update.HTTPRequest())

		tools.Assertion.NoError(err)
		tools.Assertion.HTTPStatus(response.StatusCode, http.StatusUnprocessableEntity)
		tools.Assertion.HTTPError(response.APIError, "description is required")
	}))
}

func (s *suite) TestGetCourse() {
	testCase := axiom.NewCase(
		axiom.WithCaseID("HTTP-COURSES-005"),
		axiom.WithCaseName("get course"),
		axiom.WithCaseMeta(
			axiom.WithMetaTag(metadata.TagSmoke),
			axiom.WithMetaStory(metadata.StoryGetEntity),
			axiom.WithMetaSeverity(axiom.SeverityCritical),
		),
	)

	s.RunCase(testCase, suiteToolset.Action(func(cfg *axiom.Config, tools *suiteTools) {
		course := tools.Course()

		response, err := tools.CoursesClient().Get(cfg.Context.Raw, course.Response.Data.Course.ID)

		tools.Assertion.HTTPOK(response.StatusCode, err)
		tools.Assertion.HTTPGetCourseResponse(response.Data, course.Response.Data)
	}))
}

func (s *suite) TestDeleteCourse() {
	testCase := axiom.NewCase(
		axiom.WithCaseID("HTTP-COURSES-006"),
		axiom.WithCaseName("delete course"),
		axiom.WithCaseMeta(
			axiom.WithMetaStory(metadata.StoryDeleteEntity),
			axiom.WithMetaSeverity(axiom.SeverityCritical),
		),
	)

	s.RunCase(testCase, suiteToolset.Action(func(cfg *axiom.Config, tools *suiteTools) {
		course := tools.Course()

		response, err1 := tools.CoursesClient().Delete(cfg.Context.Raw, course.Response.Data.Course.ID)

		tools.Assertion.HTTPOK(response.StatusCode, err1)

		getResponse, err2 := tools.CoursesClient().Get(cfg.Context.Raw, course.Response.Data.Course.ID)

		tools.Assertion.NoError(err2)
		tools.Assertion.HTTPStatus(getResponse.StatusCode, http.StatusNotFound)
		tools.Assertion.HTTPError(getResponse.APIError, "Course not found")
	}))
}
