package config

import (
	"fmt"
	"github.com/spf13/viper"
	"strings"
	"time"
)

const (
	DebugMode     = "debug"
	ReleaseMode   = "release"
	DefaultConfig = "conf/config.yaml"
)

type App struct {
	DeviceAddressBooks bool          `mapstructure:"device-address-books"`
	WebClient          int           `mapstructure:"web-client"`
	Register           bool          `mapstructure:"register"`
	RegisterStatus     int           `mapstructure:"register-status"`
	ShowSwagger        int           `mapstructure:"show-swagger"`
	TokenExpire        time.Duration `mapstructure:"token-expire"`
	WebSso             bool          `mapstructure:"web-sso"`
	DisablePwdLogin    bool          `mapstructure:"disable-pwd-login"`
	TeamMode           bool          `mapstructure:"team-mode"`
	CaptchaThreshold   int           `mapstructure:"captcha-threshold"`
	BanThreshold       int           `mapstructure:"ban-threshold"`
}
type Admin struct {
	Title           string `mapstructure:"title"`
	Hello           string `mapstructure:"hello"`
	HelloFile       string `mapstructure:"hello-file"`
	IdServerPort    int    `mapstructure:"id-server-port"`
	RelayServerPort int    `mapstructure:"relay-server-port"`
}
type Config struct {
	Lang       string `mapstructure:"lang"`
	App        App
	Admin      Admin
	Gorm       Gorm
	Mysql      Mysql
	Postgresql Postgresql
	Gin        Gin
	Logger     Logger
	Redis      Redis
	Cache      Cache
	Oss        Oss
	Jwt        Jwt
	Rustdesk   Rustdesk
	Proxy      Proxy
	Ldap       Ldap
	Linuxdo    LinuxdoOauth
}

func (a *Admin) Init() {
	if a.IdServerPort == 0 {
		a.IdServerPort = DefaultIdServerPort
	}
	if a.RelayServerPort == 0 {
		a.RelayServerPort = DefaultRelayServerPort
	}
}

func (a *App) Init() {
	// The new address book scheme owns per-member books, so team mode only applies to the legacy scheme.
	if a.DeviceAddressBooks {
		a.TeamMode = false
	}
}

// Init 初始化配置
func Init(rowVal *Config, path string) *viper.Viper {
	if path == "" {
		path = DefaultConfig
	}
	v := viper.GetViper()
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_", "-", "_"))
	v.SetEnvPrefix("RUSTDESK_API")
	// A registered default also makes env-only opt-in visible to Unmarshal.
	v.SetDefault("app.device-address-books", false)
	// An older config.yaml lacks these, and their zero values break logins.
	// Don't default from conf/config.yaml: much of it is placeholders.
	v.SetDefault("app.captcha-threshold", 3)
	v.SetDefault("app.token-expire", "168h")
	v.SetDefault("app.team-mode", false)
	// Registered defaults also make env-only overrides visible to Unmarshal when the file
	// has no linuxdo section; empty means the built-in endpoints are used.
	v.SetDefault("linuxdo.auth-url", "")
	v.SetDefault("linuxdo.token-url", "")
	v.SetDefault("linuxdo.userinfo-url", "")
	v.SetConfigFile(path)
	v.SetConfigType("yaml")
	err := v.ReadInConfig()
	if err != nil {
		panic(fmt.Errorf("Fatal error config file: %s \n", err))
	}
	/*
		v.WatchConfig()


			//监听配置修改没什么必要
			v.OnConfigChange(func(e fsnotify.Event) {
				//配置文件修改监听
				fmt.Println("config file changed:", e.Name)
				if err2 := v.Unmarshal(rowVal); err2 != nil {
					fmt.Println(err2)
				}
				rowVal.Rustdesk.LoadKeyFile()
				rowVal.Rustdesk.ParsePort()
			})
	*/
	// Older releases shipped these as a bare number of seconds, which decodes
	// as nanoseconds. A second or more of nanoseconds already works, so it stays.
	for _, k := range []string{"app.token-expire", "jwt.expire-duration"} {
		if n, ok := v.Get(k).(int); ok && n > 0 && time.Duration(n) < time.Second {
			v.Set(k, time.Duration(n)*time.Second)
		}
	}
	if err := v.Unmarshal(rowVal); err != nil {
		panic(fmt.Errorf("Fatal error config: %s \n", err))
	}
	rowVal.Rustdesk.LoadKeyFile()
	rowVal.App.Init()
	rowVal.Admin.Init()
	return v
}

// ReadEnv 读取环境变量
func ReadEnv(rowVal interface{}) *viper.Viper {
	v := viper.New()
	v.AutomaticEnv()
	if err := v.Unmarshal(rowVal); err != nil {
		fmt.Println(err)
	}
	return v
}
