package grpcfixtures

import (
	"github.com/Nikita-Filonov/api-go-autotests-server/gen/go/v1"
	"github.com/Nikita-Filonov/axiom"
	"github.com/et891/go-api-autotests/builders"
	"github.com/et891/go-api-autotests/resources"
	"github.com/stretchr/testify/require"
)

const ExerciseFixtureKey = "grpc-exercise"

type ExerciseFixture struct {
	Data     builders.ExerciseCreate
	Request  *v1.CreateExerciseRequest
	Response *v1.GetExerciseResponse
}

func SetExerciseFixture(cfg *axiom.Config) (any, func(), error) {
	builder := resources.GetBuilderResource(cfg.Runner)
	exercisesClient := GetExercisesClientFixture(cfg)
	courseFixture := GetCourseFixture(cfg)

	var fixture ExerciseFixture

	cfg.Setup("Create fixture exercise", func() {
		fixture.Data = builder.ExerciseCreate(
			builders.WithExerciseCreateCourseID(
				courseFixture.Response.GetCourse().GetId(),
			),
		)
		fixture.Request = fixture.Data.GRPCRequest()

		var err error
		fixture.Response, err = exercisesClient.Create(cfg.Context.Raw, fixture.Request)
		require.NoError(cfg.T(), err)
		require.NotNil(cfg.T(), fixture.Response)
		require.NotNil(cfg.T(), fixture.Response.GetExercise())
		require.NotEmpty(cfg.T(), fixture.Response.GetExercise().GetId())
	})

	return fixture, nil, nil
}

func GetExerciseFixture(cfg *axiom.Config) ExerciseFixture {
	return axiom.GetFixture[ExerciseFixture](cfg, ExerciseFixtureKey)
}
