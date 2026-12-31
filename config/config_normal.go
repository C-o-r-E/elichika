//go:build !embedded

package config

var (
	RootPath             = ""
	DefaultPreloadLocale = ""
	EnableGlClientDb     = true
	EnableJpClientDb     = true
	AssetPlatforms       = []string{"a", "i"}
)
