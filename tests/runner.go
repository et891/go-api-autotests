package tests

import (
	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testlogger"
	"github.com/Nikita-Filonov/axiom/plugins/testtags"
	"github.com/et891/go-api-autotests/fixtures"
	"github.com/et891/go-api-autotests/metadata"
	"github.com/et891/go-api-autotests/plugins"
	"github.com/et891/go-api-autotests/resources"
)

var Runner = axiom.NewRunner(
	axiom.WithRunnerMeta(
		axiom.WithMetaTags(metadata.TagAPI, metadata.TagRegression),
		axiom.WithMetaEpic(metadata.EpicAPI),
		axiom.WithMetaLayer(metadata.LayerE2E),
	),

	axiom.WithRunnerPlugins(
		plugins.Allure(),
		testtags.Plugin(testtags.ConfigFromEnv()),
		testlogger.Plugin(),
	),

	axiom.WithRunnerResource(resources.FakeResourceKey, resources.SetFakeResource),
	axiom.WithRunnerResource(resources.ConfigResourceKey, resources.SetConfigResource),
	axiom.WithRunnerResource(resources.BuilderResourceKey, resources.SetBuilderResource),

	axiom.WithRunnerFixture(fixtures.AssertionFixtureKey, fixtures.SetAssertionFixture),
)
