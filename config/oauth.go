package config

type GithubOauth struct {
	ClientId     string `mapstructure:"client-id"`
	ClientSecret string `mapstructure:"client-secret"`
}

type GoogleOauth struct {
	ClientId     string `mapstructure:"client-id"`
	ClientSecret string `mapstructure:"client-secret"`
}

type OidcOauth struct {
	Issuer       string `mapstructure:"issuer"`
	ClientId     string `mapstructure:"client-id"`
	ClientSecret string `mapstructure:"client-secret"`
}

type LinuxdoOauth struct {
	ClientId     string `mapstructure:"client-id"`
	ClientSecret string `mapstructure:"client-secret"`
	// Optional endpoint overrides; an empty value falls back to the built-in one.
	AuthUrl     string `mapstructure:"auth-url"`
	TokenUrl    string `mapstructure:"token-url"`
	UserInfoUrl string `mapstructure:"userinfo-url"`
}
