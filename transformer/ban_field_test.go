package transformer_test

import (
	"testing"

	"github.com/telenornms/skogul"
	"github.com/telenornms/skogul/transformer"
)

func TestBanField(t *testing.T) {
	metric := skogul.Metric{}
	metric.Metadata = make(map[string]interface{})
	metric.Metadata["foofoo"] = "barBAR"
	metric.Data = make(map[string]interface{})
	metric.Data["foo"] = "BAR"
	metric.Data["baz"] = "foobar"
	c := skogul.Container{}
	c.Metrics = []*skogul.Metric{&metric}

	ban := transformer.BanField{
		SourceData:     "foo",
		RegexpData:     "BAR",
		SourceMetadata: "foofoo",
		RegexpMetadata: "barBAR",
	}

	t.Logf("Container before transform:\n%v", c)
	err := ban.Transform(&c)
	if err != nil {
		t.Errorf("ban_field returned non-nil err: %v", err)
	}

	t.Logf("Container after transform:\n%v", c)

	if _, ok := c.Metrics[0].Metadata["foofoo"]; ok {
		t.Fatal("ban_field transformer failed to ban key-value pair")
	}
	if _, ok := c.Metrics[0].Data["foo"]; ok {
		t.Fatal("ban_field transformer failed to ban key-value pair")
	}
}

func TestBanField_notText(t *testing.T) {
	c := skogul.Container{Metrics: []*skogul.Metric{{
		Metadata: map[string]any{"vlan": 100, "keep": 100},
		Data:     map[string]any{"up": false, "keep": 1.5},
	}}}
	ban := transformer.BanField{SourceData: "up", RegexpData: "^false$", SourceMetadata: "vlan", RegexpMetadata: "^100$"}
	if err := ban.Transform(&c); err != nil {
		t.Errorf("ban_field failed: %v", err)
	}
	ban = transformer.BanField{SourceData: "keep", RegexpData: "^2", SourceMetadata: "keep", RegexpMetadata: "^2"}
	if err := ban.Transform(&c); err != nil {
		t.Errorf("ban_field failed: %v", err)
	}
	if m := c.Metrics[0]; len(m.Metadata) != 1 || len(m.Data) != 1 || m.Metadata["keep"] == nil || m.Data["keep"] == nil {
		t.Errorf("wanted only the two fields named keep, got metadata %v and data %v", m.Metadata, m.Data)
	}
}
