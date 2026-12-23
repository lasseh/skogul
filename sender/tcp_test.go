/*
 * skogul, TCP sender tests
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
	"net"
	"strings"
	"testing"
	"time"

	"github.com/telenornms/skogul/sender"
)

func TestTCPNoTimeout(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to listen: %v", err)
	}
	defer ln.Close()
	got := make(chan string, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		buf := make([]byte, 4096)
		n, _ := conn.Read(buf)
		got <- string(buf[:n])
	}()

	s := sender.TCP{Address: ln.Addr().String()}
	if err := s.Send(createContainer()); err != nil {
		t.Fatalf("Send failed with default settings: %v", err)
	}
	select {
	case msg := <-got:
		if !strings.Contains(msg, "qux") {
			t.Errorf("received something else: %q", msg)
		}
	case <-time.After(5 * time.Second):
		t.Errorf("nothing received")
	}
}
