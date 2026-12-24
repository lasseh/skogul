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
	"testing"

	"github.com/telenornms/skogul"
	"github.com/telenornms/skogul/sender"
)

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
