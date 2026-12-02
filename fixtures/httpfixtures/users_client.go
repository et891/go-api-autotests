package httpfixtures

import (
	"github.com/Nikita-Filonov/axiom"
	"github.com/et891/go-api-autotests/clients/httpclients"
)

const (
	PublicUsersClientFixtureKey  = "http-public-users-client"
	PrivateUsersClientFixtureKey = "http-private-users-client"
)

func SetPublicUsersClientFixture(cfg *axiom.Config) (any, func(), error) {
	return httpclients.NewUsersClient(GetPublicTransportFixture(cfg)), nil, nil
}

func GetPublicUsersClientFixture(cfg *axiom.Config) *httpclients.UsersClient {
	return axiom.GetFixture[*httpclients.UsersClient](cfg, PublicUsersClientFixtureKey)
}

func SetPrivateUsersClientFixture(cfg *axiom.Config) (any, func(), error) {
	transport := GetPrivateTransportFixture(cfg)
	return httpclients.NewUsersClient(transport), nil, nil
}

func GetPrivateUsersClientFixture(cfg *axiom.Config) *httpclients.UsersClient {
	return axiom.GetFixture[*httpclients.UsersClient](cfg, PrivateUsersClientFixtureKey)
}
