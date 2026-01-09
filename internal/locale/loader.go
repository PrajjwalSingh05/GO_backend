package locale

import (
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
	"gopkg.in/yaml.v3"
)

// GinContextLocalizerKey is the key used to store the localizer in Gin context.
const GinContextLocalizerKey = "localizer"

// NewBundle loads all locale files (YAML) from the provided directory.
// If localeDir is empty, it defaults to "./locales".
func NewBundle(localeDir string) (*i18n.Bundle, error) {
	if localeDir == "" {
		localeDir = "locales"
	}
	bundle := i18n.NewBundle(language.English)
	bundle.RegisterUnmarshalFunc("yaml", yaml.Unmarshal)

	_ = filepath.WalkDir(localeDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			return nil
		}
		name := strings.ToLower(d.Name())
		if strings.HasSuffix(name, ".yaml") || strings.HasSuffix(name, ".yml") {
			_, _ = bundle.LoadMessageFile(path)
		}
		return nil
	})

	return bundle, nil
}

// Middleware injects a Localizer into the Gin context for each request.
// Language order: query param "lang" -> Accept-Language header -> default (en).
func Middleware(bundle *i18n.Bundle) gin.HandlerFunc {
	return func(c *gin.Context) {
		lang := c.Query("lang")
		if lang == "" {
			lang = c.GetHeader("Accept-Language")
		}
		localizer := i18n.NewLocalizer(bundle, lang)
		c.Set(GinContextLocalizerKey, localizer)
		c.Next()
	}
}

// LocalizerFrom extracts the Localizer from the Gin context.
func LocalizerFrom(c *gin.Context) *i18n.Localizer {
	if v, ok := c.Get(GinContextLocalizerKey); ok {
		if loc, ok := v.(*i18n.Localizer); ok {
			return loc
		}
	}
	// Fallback localizer, English by default
	b := i18n.NewBundle(language.English)
	b.RegisterUnmarshalFunc("yaml", yaml.Unmarshal)
	return i18n.NewLocalizer(b, "en")
}







