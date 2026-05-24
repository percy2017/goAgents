package provider

import "context"

type Mock struct {
	Response string
}

func NewMock(response string) *Mock {
	return &Mock{Response: response}
}

func (m *Mock) Send(_ context.Context, _ []Message, _ []ToolDef) (Result, error) {
	return Result{Content: m.Response}, nil
}
