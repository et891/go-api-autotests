package http

import (
	"github.com/Nikita-Filonov/axiom"
	"github.com/et891/go-api-autotests/fixtures/httpfixtures"
	"github.com/et891/go-api-autotests/metadata"
	"github.com/et891/go-api-autotests/tests"
)

var suiteRunner = tests.Runner.Join(
	axiom.NewRunner(
		axiom.WithRunnerMeta(
			axiom.WithMetaTag(metadata.TagHTTP),
			axiom.WithMetaSuite(metadata.SuiteHTTP),
		),

		axiom.WithRunnerHooks(
			axiom.WithBeforeTest(suiteToolset.Bind),
		),

		axiom.WithRunnerFixture(
			httpfixtures.PublicTransportFixtureKey,
			httpfixtures.SetPublicTransportFixture,
		),
		axiom.WithRunnerFixture(
			httpfixtures.PrivateTransportFixtureKey,
			httpfixtures.SetPrivateTransportFixture,
		),

		axiom.WithRunnerFixture(
			httpfixtures.FilesClientFixtureKey,
			httpfixtures.SetFilesClientFixture,
		),
		axiom.WithRunnerFixture(
			httpfixtures.CoursesClientFixtureKey,
			httpfixtures.SetCoursesClientFixture,
		),
		axiom.WithRunnerFixture(
			httpfixtures.ExercisesClientFixtureKey,
			httpfixtures.SetExercisesClientFixture,
		),
		axiom.WithRunnerFixture(
			httpfixtures.PublicUsersClientFixtureKey,
			httpfixtures.SetPublicUsersClientFixture,
		),
		axiom.WithRunnerFixture(
			httpfixtures.PrivateUsersClientFixtureKey,
			httpfixtures.SetPrivateUsersClientFixture,
		),
		axiom.WithRunnerFixture(
			httpfixtures.AuthenticationClientFixtureKey,
			httpfixtures.SetAuthenticationClientFixture,
		),

		axiom.WithRunnerFixture(
			httpfixtures.UserFixtureKey,
			httpfixtures.SetUserFixture,
		),
		axiom.WithRunnerFixture(
			httpfixtures.FileFixtureKey,
			httpfixtures.SetFileFixture,
		),
		axiom.WithRunnerFixture(
			httpfixtures.SessionFixtureKey,
			httpfixtures.SetSessionFixture,
		),
		axiom.WithRunnerFixture(
			httpfixtures.CourseFixtureKey,
			httpfixtures.SetCourseFixture,
		),
		axiom.WithRunnerFixture(
			httpfixtures.ExerciseFixtureKey,
			httpfixtures.SetExerciseFixture,
		),
	),
)

var usersRunner = suiteRunner.Join(
	axiom.NewRunner(
		axiom.WithRunnerMeta(
			axiom.WithMetaTag(metadata.TagUsers),
			axiom.WithMetaFeature(metadata.FeatureUsers),
		),
	),
)

var filesRunner = suiteRunner.Join(
	axiom.NewRunner(
		axiom.WithRunnerMeta(
			axiom.WithMetaTag(metadata.TagFiles),
			axiom.WithMetaFeature(metadata.FeatureFiles),
		),
	),
)

var coursesRunner = suiteRunner.Join(
	axiom.NewRunner(
		axiom.WithRunnerMeta(
			axiom.WithMetaTag(metadata.TagCourses),
			axiom.WithMetaFeature(metadata.FeatureCourses),
		),
	),
)

var exercisesRunner = suiteRunner.Join(
	axiom.NewRunner(
		axiom.WithRunnerMeta(
			axiom.WithMetaTag(metadata.TagExercises),
			axiom.WithMetaFeature(metadata.FeatureExercises),
		),
	),
)

var authenticationRunner = suiteRunner.Join(
	axiom.NewRunner(
		axiom.WithRunnerMeta(
			axiom.WithMetaTag(metadata.TagAuthentication),
			axiom.WithMetaFeature(metadata.FeatureAuthentication),
		),
	),
)
