package main

import (
	"bytes"
	"io/ioutil"
	"path/filepath"
	"strings"
	"testing"
	"text/template"
)

func TestIncludeMissingKey(t *testing.T) {
	oldMissing, oldStrict, oldDelims, oldCtx := Missing, Strict, delims, ctx
	defer func() {
		Missing, Strict, delims, ctx = oldMissing, oldStrict, oldDelims, oldCtx
	}()
	Strict = false
	delims = []string{"{{", "}}"}
	ctx = map[string]interface{}{}

	dir := t.TempDir()
	for name, content := range map[string]string{
		"middle.in": `{{include "child.in"}}`,
		"child.in":  `var1={{.var1}}`,
	} {
		if err := ioutil.WriteFile(filepath.Join(dir, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	parent := filepath.Join(dir, "parent.in")
	tmpl := template.Must(template.New(parent).Funcs(FuncMap(parent)).Parse(`{{include "middle.in"}}`))

	var out bytes.Buffer
	Missing = "default"
	if err := tmpl.Execute(&out, ctx); err != nil || out.String() != "var1=<no value>" {
		t.Fatalf("default: got %q, err %v", out.String(), err)
	}

	out.Reset()
	Missing = "error"
	err := tmpl.Execute(&out, ctx)
	if err == nil || !strings.Contains(err.Error(), `map has no entry for key "var1"`) {
		t.Fatalf("error: got %q, err %v", out.String(), err)
	}
}
