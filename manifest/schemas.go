package manifest

import (
	"bytes"
	"fmt"
	"sync"

	"github.com/Tend-Stack/radio2/schema"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

const (
	manifestSchemaURL = "https://radio2.org/schema/v0.2/manifest.schema.json"
	eventSchemaURL    = "https://radio2.org/schema/v0.2/event.schema.json"
	scheduleSchemaURL = "https://radio2.org/schema/v0.2/schedule.schema.json"
)

var (
	compileOnce sync.Once
	compiler    *jsonschema.Compiler
	compileErr  error
	mu          sync.Mutex
	compiled    = map[string]*jsonschema.Schema{}
)

func schemaFor(loc string) (*jsonschema.Schema, error) {
	compileOnce.Do(func() {
		c := jsonschema.NewCompiler()
		c.DefaultDraft(jsonschema.Draft2020)
		c.AssertFormat()
		for url, doc := range map[string][]byte{
			manifestSchemaURL: schema.Manifest,
			eventSchemaURL:    schema.Event,
			scheduleSchemaURL: schema.Schedule,
		} {
			v, err := jsonschema.UnmarshalJSON(bytes.NewReader(doc))
			if err != nil {
				compileErr = fmt.Errorf("embedded schema %s: %w", url, err)
				return
			}
			if err := c.AddResource(url, v); err != nil {
				compileErr = err
				return
			}
		}
		compiler = c
	})
	if compileErr != nil {
		return nil, compileErr
	}
	mu.Lock()
	defer mu.Unlock()
	if s, ok := compiled[loc]; ok {
		return s, nil
	}
	s, err := compiler.Compile(loc)
	if err != nil {
		return nil, err
	}
	compiled[loc] = s
	return s, nil
}
