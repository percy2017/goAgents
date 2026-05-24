package tool

import (
	"context"
	"encoding/json"

	"github.com/percy/go-agents/internal/provider"
)

type ToolResult struct {
	Output string
	Error  string
}

type Tool interface {
	Name() string
	Definition() provider.ToolDef
	Execute(ctx context.Context, input json.RawMessage) ToolResult
}

type Registry struct {
	tools map[string]Tool
}

func NewRegistry() *Registry {
	return &Registry{tools: make(map[string]Tool)}
}

func (r *Registry) Register(t Tool) {
	r.tools[t.Name()] = t
}

func (r *Registry) Get(name string) (Tool, bool) {
	t, ok := r.tools[name]
	return t, ok
}

func (r *Registry) Definitions() []provider.ToolDef {
	defs := make([]provider.ToolDef, 0, len(r.tools))
	names := make([]string, 0, len(r.tools))
	for n := range r.tools {
		names = append(names, n)
	}
	for _, n := range names {
		defs = append(defs, r.tools[n].Definition())
	}
	return defs
}

func (r *Registry) Names() []string {
	names := make([]string, 0, len(r.tools))
	for n := range r.tools {
		names = append(names, n)
	}
	return names
}
