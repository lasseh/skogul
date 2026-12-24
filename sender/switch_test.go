/*
 * skogul, switch sender tests
 *
 * Copyright (c) 2026 Telenor Norge AS
 * Author(s):
 *  - Lasse Haugen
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

package sender_test

import (
	"errors"
	"testing"

	"github.com/telenornms/skogul"
	"github.com/telenornms/skogul/sender"
)

type errorSender struct {
	err  error
	sent int
}

func (e *errorSender) Send(c *skogul.Container) error {
	e.sent += len(c.Metrics)
	return e.err
}

func TestSwitchErrors(t *testing.T) {
	a := &errorSender{err: errors.New("a is down")}
	b := &errorSender{}
	def := &errorSender{err: errors.New("the default is down")}
	sw := sender.Switch{
		Default: &skogul.SenderRef{S: def},
		Map: []sender.Match{
			{Conditions: []map[string]any{{"to": "a"}}, Next: &skogul.SenderRef{S: a}},
			{Conditions: []map[string]any{{"to": "b"}}, Next: &skogul.SenderRef{S: b}},
		},
	}
	metrics := func(to ...string) *skogul.Container {
		c := &skogul.Container{}
		for _, x := range to {
			c.Metrics = append(c.Metrics, &skogul.Metric{Metadata: map[string]any{"to": x}})
		}
		return c
	}
	if err := sw.Send(metrics("b")); err != nil {
		t.Errorf("nothing failed, but got: %v", err)
	}
	if err := sw.Send(metrics("a", "b", "c")); !errors.Is(err, a.err) || !errors.Is(err, def.err) {
		t.Errorf("wanted both errors, got: %v", err)
	}
	if a.sent != 1 || b.sent != 2 || def.sent != 1 {
		t.Errorf("one sender failing stopped another: a %d, b %d, default %d", a.sent, b.sent, def.sent)
	}
}

type countSender struct {
	metrics int
}

func (cs *countSender) Send(c *skogul.Container) error {
	cs.metrics += len(c.Metrics)
	return nil
}

// A metric that matches two entries with the same Next is sent there once.
// The container holds the metric twice, and that is still two.
func TestSwitchSameNextTwice(t *testing.T) {
	next := &countSender{}
	sw := sender.Switch{Map: []sender.Match{
		{Conditions: []map[string]interface{}{{"router": "foo"}}, Next: &skogul.SenderRef{S: next}},
		{Conditions: []map[string]interface{}{{"interface": "ae0"}}, Next: &skogul.SenderRef{S: next}},
	}}
	m := skogul.Metric{Metadata: map[string]interface{}{"router": "foo", "interface": "ae0"}}
	if err := sw.Send(&skogul.Container{Metrics: []*skogul.Metric{&m, &m}}); err != nil {
		t.Errorf("sw.Send() failed: %v", err)
	}
	if next.metrics != 2 {
		t.Errorf("wanted the 2 metrics sent once each, the sender got %d", next.metrics)
	}
}
