package golang

import (
	"errors"
	"fmt"
	"strings"
	"text/template"

	"github.com/skhome/goship/api/plugin/protocol"
)

// RenderTemplates renders the template strings of every build in the plugin
// configuration in place, using the template model of the build request as
// data set. Templating is opt-in: values without the "{{" marker are passed
// through unchanged. Rendering failures are reported as a single joined error
// naming the offending fields.
func (c *Config) RenderTemplates(model protocol.TemplateModel) error {
	var errs []error
	for i := range c.Builds {
		errs = append(errs, c.Builds[i].RenderTemplates(model))
	}
	if len(errs) == 0 {
		return nil
	}
	return errors.Join(errs...)
}

// RenderTemplates renders the template strings of the build details in place.
// The ldflags, gcflags, flags, tags and env values are rendered when they
// contain the "{{" template marker; other values stay byte-identical.
func (b *Build) RenderTemplates(model protocol.TemplateModel) error {
	return b.BuildDetails.RenderTemplates(model)
}

// RenderTemplates renders the template strings in the build details in place.
// Each list is rendered element by element so that a single invalid template
// does not hide the remaining failures of the same or other lists.
func (b *BuildDetails) RenderTemplates(model protocol.TemplateModel) error {
	return errors.Join(
		renderTemplateList("ldflags", b.Ldflags, model),
		renderTemplateList("gcflags", b.Gcflags, model),
		renderTemplateList("flags", b.Flags, model),
		renderTemplateList("tags", b.Tags, model),
		renderTemplateList("env", b.Env, model),
	)
}

// renderTemplateList renders every element of values in place that contains
// the "{{" template marker, collecting per-element failures into a joined
// error. Elements are addressed as "<field>[<index>]" in error messages.
func renderTemplateList(field string, values []string, model protocol.TemplateModel) error {
	var errs []error
	for i := range values {
		if !strings.Contains(values[i], "{{") {
			continue
		}
		rendered, err := renderTemplate(field, values[i], model)
		if err != nil {
			errs = append(errs, validationErrorf(fmt.Sprintf("%s[%d]", field, i), "%s", err))
			continue
		}
		values[i] = rendered
	}
	if len(errs) == 0 {
		return nil
	}
	return errors.Join(errs...)
}

// renderTemplate parses and executes a single template string against the
// template model. The template name is used as the field path in error messages.
func renderTemplate(name, text string, model protocol.TemplateModel) (string, error) {
	tmpl, err := template.New(name).Parse(text)
	if err != nil {
		return "", err
	}
	var out strings.Builder
	if err := tmpl.Execute(&out, model); err != nil {
		return "", err
	}
	return out.String(), nil
}
