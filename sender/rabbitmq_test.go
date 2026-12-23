/*
 * skogul, rabbitmq producer/sender test
 *
 * Copyright (c) 2023 Telenor Norge AS
 * Author(s):
 *  - Kamil Oracz <kamil.oracz@telenor.no>
 *
 * This library is free software; you can redistribute it and/or modify it
* under the terms of the GNU Lesser General Public License as published by the
* Free Software Foundation; either version 2.1 of the License, or (at your
* option) any later version.
 *
* This library is distributed in the hope that it will be useful, but WITHOUT
* ANY WARRANTY; without even the implied warranty of MERCHANTABILITY or FITNESS
* FOR A PARTICULAR PURPOSE.  See the GNU Lesser General Public License for more
* details.
 *
* You should have received a copy of the GNU Lesser General Public License
* along with this library; if not, write to the Free Software Foundation, Inc.,
* 51 Franklin Street, Fifth Floor, Boston, MA 02110-1301  USA
*/

package sender

import (
	"net"
	"strings"
	"testing"
	"time"

	"github.com/telenornms/skogul"
)

func createContainer() *skogul.Container {
	meta := make(map[string]any)
	meta["foo"] = "bar"
	data := make(map[string]any)
	data["baz"] = "qux"

	metric := skogul.Metric{
		Time:     &time.Time{},
		Metadata: meta,
		Data:     data,
	}
	metrics := make([]*skogul.Metric, 0)
	metrics = append(metrics, &metric)

	return &skogul.Container{
		Metrics: metrics,
	}
}

func TestRabbitmq(t *testing.T) {
	if testing.Short() {
		t.Skip("Short test: Not connecting to a Rabbitmq instance")
	}

	data := createContainer()

	// Retry logic is unit-tested in backoff_test.go; disable it here so
	// a missing broker fails fast instead of retrying with backoff.
	disabled := false
	r := Rabbitmq{
		Username:    "guest",
		Password:    "guest",
		Queue:       "test-queue",
		RetryConfig: RetryConfig{BackoffEnabled: &disabled},
	}

	err := r.Send(data)
	if err != nil {
		t.Error(err)
	}
}

func TestRabbitmqTonsOfMessages(t *testing.T) {
	if testing.Short() {
		t.Skip("Short test: Not connecting to a Rabbitmq instance")
	}

	data := createContainer()

	// Retry logic is unit-tested in backoff_test.go; disable it here so
	// a missing broker fails fast instead of retrying with backoff.
	disabled := false
	r := Rabbitmq{
		Username:    "guest",
		Password:    "guest",
		Queue:       "test-queue",
		RetryConfig: RetryConfig{BackoffEnabled: &disabled},
	}

	i := 0
	for i < 100000 {
		err := r.Send(data)
		if err != nil {
			t.Fatal(err)
		}
		i++
	}
}

// A password is not a part of the address, even if it looks like one.
func TestRabbitmqPassword(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to listen: %v", err)
	}
	defer ln.Close()
	connected := make(chan bool, 10)
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			connected <- true
			conn.Close()
		}
	}()
	host, port, _ := net.SplitHostPort(ln.Addr().String())
	const password = "pa/ss@w:rd?%zz#"
	r := Rabbitmq{Username: "user", Password: password, Host: host, Port: port, Queue: "q"}
	err = r.Send(createContainer())
	if err == nil || strings.Contains(err.Error(), "ss@w") {
		t.Errorf("wanted an error without the password, got: %v", err)
	}
	if len(connected) == 0 {
		t.Errorf("never connected: %v", err)
	}
}
