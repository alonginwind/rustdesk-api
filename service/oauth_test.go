package service

import (
	"testing"

	"github.com/lejianwen/rustdesk-api/v2/config"
)

func TestLinuxdoProviderEndpoints(t *testing.T) {
	prev := Config
	t.Cleanup(func() { Config = prev })
	os := &OauthService{}

	Config = &config.Config{}
	p := os.LinuxdoProvider()
	if got := p.Endpoint().AuthURL; got != "https://connect.linux.do/oauth2/authorize" {
		t.Errorf("default auth url = %q", got)
	}
	if got := p.Endpoint().TokenURL; got != "https://connect.linux.do/oauth2/token" {
		t.Errorf("default token url = %q", got)
	}
	if got := p.UserInfoEndpoint(); got != "https://connect.linux.do/api/user" {
		t.Errorf("default userinfo url = %q", got)
	}

	Config = &config.Config{Linuxdo: config.LinuxdoOauth{
		AuthUrl:     " ",
		TokenUrl:    "https://connect.linuxdo.org/oauth2/token",
		UserInfoUrl: "https://connect.linuxdo.org/api/user",
	}}
	p = os.LinuxdoProvider()
	if got := p.Endpoint().AuthURL; got != "https://connect.linux.do/oauth2/authorize" {
		t.Errorf("blank auth url should fall back, got %q", got)
	}
	if got := p.Endpoint().TokenURL; got != "https://connect.linuxdo.org/oauth2/token" {
		t.Errorf("configured token url = %q", got)
	}
	if got := p.UserInfoEndpoint(); got != "https://connect.linuxdo.org/api/user" {
		t.Errorf("configured userinfo url = %q", got)
	}
}
