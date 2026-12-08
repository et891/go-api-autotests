package httpfixtures

import (
	"github.com/Nikita-Filonov/axiom"
	"github.com/et891/go-api-autotests/builders"
	"github.com/et891/go-api-autotests/clients/httpclients"
	"github.com/et891/go-api-autotests/fixtures"
	"github.com/et891/go-api-autotests/models"
	"github.com/et891/go-api-autotests/resources"
)

const CourseFixtureKey = "http-course"

type CourseFixture struct {
	Data     builders.CourseCreate
	Request  models.CreateCourseRequest
	Response httpclients.Response[models.CourseResponse]
}

func SetCourseFixture(cfg *axiom.Config) (any, func(), error) {
	builder := resources.GetBuilderResource(cfg.Runner)
	assertion := fixtures.GetAssertionFixture(cfg)
	coursesClient := GetCoursesClientFixture(cfg)

	userFixture := GetUserFixture(cfg)
	fileFixture := GetFileFixture(cfg)

	var fixture CourseFixture

	cfg.Setup("Create fixture course", func() {
		fixture.Data = builder.CourseCreate(
			builders.WithCourseCreatePreviewFileID(fileFixture.Response.Data.File.ID),
			builders.WithCourseCreateCreatedByUserID(userFixture.Response.Data.User.ID),
		)
		fixture.Request = fixture.Data.HTTPRequest()

		var err error
		fixture.Response, err = coursesClient.Create(cfg.Context.Raw, fixture.Request)
		assertion.HTTPOK(fixture.Response.StatusCode, err)
		assertion.HTTPCreateCourseResponse(fixture.Response.Data, fixture.Data)
	})

	return fixture, nil, nil
}

func GetCourseFixture(cfg *axiom.Config) CourseFixture {
	return axiom.GetFixture[CourseFixture](cfg, CourseFixtureKey)
}
