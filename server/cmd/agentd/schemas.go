package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"github.com/nickstrad/mansio/server/internal/docexec"
	"github.com/nickstrad/mansio/server/internal/docschema"
	"github.com/nickstrad/mansio/server/internal/errs"
	"github.com/nickstrad/mansio/server/internal/front"
)

var appName = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,55}$`)

// dirSchemas is the local schema registry (schemas_dir): every schema read at start, by app and fingerprint.
type dirSchemas map[[2]string]string

func (d dirSchemas) Schema(_ context.Context, app, fingerprint string) (string, error) {
	if text, ok := d[[2]string{app, fingerprint}]; ok {
		return text, nil
	}
	return "", fmt.Errorf("%w: %s has no %s in schemas_dir", front.ErrSchemaUnknown, app, fingerprint)
}

// loadSchemaDir reads schemas_dir: <app>/<name>.json, each a schema in fingerprint form (a trailing newline is
// not part of it). "" = none (nil). Every file must be valid: a typo fails startup rather than the first
// request.
func loadSchemaDir(dir string) (front.SchemaSource, error) {
	if dir == "" {
		return nil, nil
	}
	files, err := filepath.Glob(filepath.Join(dir, "*", "*.json"))
	if err != nil {
		return nil, errs.Wrap(module, err, "cannot list schemas_dir").With("dir", dir)
	}
	out := dirSchemas{}
	for _, f := range files {
		app := filepath.Base(filepath.Dir(f))
		if !appName.MatchString(app) {
			return nil, errs.Wrap(module, nil, "schemas_dir: %q is not an app name ([a-z0-9][a-z0-9_-]{0,55})", app).With("path", f)
		}
		raw, err := os.ReadFile(f)
		if err != nil {
			return nil, errs.Wrap(module, err, "cannot read a schema in schemas_dir").With("path", f)
		}
		text := bytes.TrimRight(raw, "\r\n")
		if err := docexec.CanonicalText(string(text)); err != nil {
			return nil, errs.Wrap(module, err, "schemas_dir: not a schema in fingerprint form (JSON.stringify of the schema)").With("path", f)
		}
		out[[2]string{app, docschema.Fingerprint(string(text))}] = string(text)
	}
	return out, nil
}
