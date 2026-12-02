package httpfixtures

import (
	"github.com/Nikita-Filonov/axiom"
	"github.com/et891/go-api-autotests/resources"
	"github.com/et891/go-api-autotests/transport/httptransport"
)

const PublicTransportFixtureKey = "http-public-transport"

func SetPublicTransportFixture(cfg *axiom.Config) (any, func(), error) {
	settings := resources.GetConfigResource(cfg.Runner)
	return httptransport.NewPublic(cfg, settings.HTTP), nil, nil
}

func GetPublicTransportFixture(cfg *axiom.Config) *httptransport.Client {
	return axiom.GetFixture[*httptransport.Client](cfg, PublicTransportFixtureKey)
}

const PrivateTransportFixtureKey = "http-private-transport"

func SetPrivateTransportFixture(cfg *axiom.Config) (any, func(), error) {
	settings := resources.GetConfigResource(cfg.Runner)
	sessionFixture := GetSessionFixture(cfg)
	return httptransport.NewPrivate(cfg, settings.HTTP, sessionFixture.Response.Data.Token.AccessToken), nil, nil
}

func GetPrivateTransportFixture(cfg *axiom.Config) *httptransport.Client {
	return axiom.GetFixture[*httptransport.Client](cfg, PrivateTransportFixtureKey)
}
