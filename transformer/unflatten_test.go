package transformer_test

import (
	"testing"

	"github.com/telenornms/skogul"
	"github.com/telenornms/skogul/transformer"
)

func TestTransformData(t *testing.T) {
	testData := map[string]interface{}{
		"foo":                   "bar",
		"bar.baz":               "bar.baz",
		"bar.foo":               "bar.foo",
		"bar.1.baz.1.foo":       "bar.1.baz.1.foo",
		"bar.1.baz.1.bar":       "bar.1.baz.1.bar",
		"bar.1.foo.1.baz.1.foo": "bar.1.foo.1.baz.1.foo",
	}

	metric := skogul.Metric{
		Time: nil,
		Metadata: map[string]interface{}{
			"foo": "bar",
		},
		Data: testData,
	}

	metrics := []*skogul.Metric{
		0: nil,
	}
	metrics[0] = &metric

	container := &skogul.Container{
		Template: nil,
		Metrics:  metrics,
	}

	u := &transformer.Unflatten{}
	u.Separator = "."
	err := u.Transform(container)
	if err != nil {
		t.Errorf("%v", err)
		return
	}

	if container.Metrics[0].Data == nil {
		t.Errorf("failed to parse %+v", container.Metrics[0].Data)
		return
	}

	data, ok := container.Metrics[0].Data["bar"].(map[string]interface{})

	if !ok {
		t.Errorf("failed to cast structure %+v", data)
		return
	}

	if _, ok := data["1"]; !ok {
		t.Error("faile to create nested structure")
	}
}

func TestUnflatten_conflict(t *testing.T) {
	for _, data := range []map[string]any{
		{"foo": 1, "foo.bar": 2},
		{"foo.bar": 1, "foo.bar.baz": 2},
	} {
		// The order of a map is random, so give it some chances
		for range 20 {
			bad := &skogul.Metric{Data: data}
			c := skogul.Container{Metrics: []*skogul.Metric{bad, {Data: map[string]any{"a.b": 1}}}}
			if err := (&transformer.Unflatten{}).Transform(&c); err == nil {
				t.Fatalf("no error for the conflicting keys in %v, got %v", data, c.Metrics[0])
			}
			if c.Metrics[0] != bad {
				t.Fatalf("the metric that failed was replaced by %v", c.Metrics[0])
			}
		}
	}
}
