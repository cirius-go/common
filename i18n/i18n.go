package i18n

import (
	"io/fs"
	"maps"
	"sync/atomic"
	"text/template"

	"github.com/cirius-go/common"

	"github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
)

// Config represents the configuration for the Localizer.
type Config struct {
	DefaultLanguage language.Tag
	Pipes           template.FuncMap
	Logger          common.Logger
}

// I18n wraps the i18n I18n.
type I18n struct {
	bundle *i18n.Bundle
	pipes  template.FuncMap
	logger common.Logger
}

// LoadMessageFile implements common.Localizer.
func (l *I18n) LoadMessageFile(fsys fs.FS, path ...string) error {
	for _, p := range path {
		if _, err := l.bundle.LoadMessageFileFS(fsys, p); err != nil {
			return err
		}
	}
	return nil
}

// RegisterUnmarshalFunc implements common.Localizer.
func (l *I18n) RegisterUnmarshalFunc(name string, fn func(data []byte, v any) error) {
	l.bundle.RegisterUnmarshalFunc(name, fn)
}

// Localize implements common.Localizer.
func (l *I18n) Localize(langTag string, conf common.I18nParam) string {
	funcs := maps.Clone(l.pipes)
	maps.Copy(funcs, conf.Funcs)
	msg, err := i18n.NewLocalizer(l.bundle, langTag).Localize(&i18n.LocalizeConfig{
		MessageID:    conf.MessageID,
		TemplateData: conf.TemplateData,
		PluralCount:  conf.PluralCount,
		Funcs:        funcs,
	})
	if err != nil {
		l.logger.Error("i18n localize failed", "error", err)
		return conf.MessageID
	}
	return msg
}

var (
	_    common.I18n = (*I18n)(nil)
	glob atomic.Pointer[I18n]
)

// NewLocalize creates a new Localizer instance.
// It loads the language files from the embedded filesystem
// by the provided language codes.
func NewLocalizer(cfg Config) *I18n {
	bundle := i18n.NewBundle(cfg.DefaultLanguage)
	return &I18n{
		bundle: bundle,
		pipes:  cfg.Pipes,
	}
}

// SetLocalizer sets the global Localizer instance.
func SetLocalizer(l *I18n) {
	ol := glob.Load()
	if ol != nil {
		return
	}
	glob.CompareAndSwap(nil, l)
}

// GetLocalizer retrieves the global Localizer instance.
func GetLocalizer() *I18n {
	ol := glob.Load()
	if ol == nil {
		panic("localizer is not set")
	}
	return ol
}
