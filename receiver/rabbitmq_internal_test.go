/*
 * skogul, rabbitmq receiver internal tests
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

package receiver

import (
	"testing"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/telenornms/skogul"
	"github.com/telenornms/skogul/parser"
	"github.com/telenornms/skogul/sender"
)

// A bad message must not stop the ones after it, and a lost connection is
// not a success.
func TestRabbitmqConsume(t *testing.T) {
	s := &sender.Test{}
	h := skogul.Handler{Sender: s}
	if err := h.SetParser(parser.JSON{}); err != nil {
		t.Fatalf("failed to set the parser: %v", err)
	}
	msgs := make(chan amqp.Delivery, 2)
	msgs <- amqp.Delivery{Body: []byte("junk")}
	msgs <- amqp.Delivery{Body: []byte(`{"a":1}`)}
	close(msgs)
	r := Rabbitmq{Handler: &skogul.HandlerRef{H: &h}}
	if err := r.consume(msgs); err == nil {
		t.Error("no error when the connection was lost")
	}
	if n := s.Received(); n != 1 {
		t.Errorf("%d messages got through, want 1", n)
	}
}
