/*
 * skogul, enrichment transformer tests
 *
 * Copyright (c) 2022 Telenor Norge AS
 * Author(s):
 *  - Kristian Lyngstøl <kly@kly.no>
 *
 * This library is free software; you can redistribute it and/or
 * modify it under the terms of the GNU Lesser General Public
 * License as published by the Free Software Foundation; either
 * version 2.1 of the License, or (at your option) any later version.
 *
 * This library is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the GNU
 * Lesser General Public License for more details.
 *
 * You should have received a copy of the GNU Lesser General Public
 * License along with this library; if not, write to the Free Software
 * Foundation, Inc., 51 Franklin Street, Fifth Floor, Boston, MA
 * 02110-1301  USA
 */

package transformer_test

import (
	"testing"

	"github.com/telenornms/skogul"
	"github.com/telenornms/skogul/transformer"
)

func TestEnrich_config1(t *testing.T) {
	testConfOk(t, `
	{
		"transformers": {
			"ok": {
				"type": "enrich",
				"source": "docs/examples/payloads/enirch.json",
				"keys": ["key1"]
			}
		}
	}`)
}

// Two records whose key values run together to the same text are still
// two records.
func TestEnrich_keysRunTogether(t *testing.T) {
	e := transformer.Enrich{Keys: []string{"key1", "key2"}}
	keys := [][2]string{{"1", "23"}, {"12", "3"}}
	db := skogul.Container{}
	for _, k := range keys {
		db.Metrics = append(db.Metrics, &skogul.Metric{
			Metadata: map[string]interface{}{"key1": k[0], "key2": k[1]},
			Data:     map[string]interface{}{"added": k[0] + " and " + k[1]},
		})
	}
	e.Update(&db)

	for _, k := range keys {
		m := skogul.Metric{Metadata: map[string]interface{}{"key1": k[0], "key2": k[1]}}
		if err := e.Transform(&skogul.Container{Metrics: []*skogul.Metric{&m}}); err != nil {
			t.Errorf("Enrich returned non-nil err: %v", err)
		}
		checkM(t, &m, "added", k[0]+" and "+k[1])
	}
}

func BenchmarkHash(b *testing.B) {
	e := transformer.Enrich{}
	e.Keys = []string{"key1", "key2"}

	m := skogul.Metric{}
	m.Metadata = make(map[string]interface{})
	m.Metadata["key1"] = "a car"
	m.Metadata["key2"] = "lol kek bikes rock"

	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		e.Hash(m)
	}
}

func TestEnrich_noMetadata(t *testing.T) {
	e := transformer.Enrich{Keys: []string{"key1"}}
	e.Update(&skogul.Container{Metrics: []*skogul.Metric{{Data: map[string]any{"site": "here"}}}})
	c := skogul.Container{Metrics: []*skogul.Metric{{Data: map[string]any{"value": 1}}}}
	if err := e.Transform(&c); err != nil {
		t.Fatalf("enrich failed: %v", err)
	}
	if c.Metrics[0].Metadata["site"] != "here" {
		t.Errorf("not enriched, got %v", c.Metrics[0].Metadata)
	}
}
