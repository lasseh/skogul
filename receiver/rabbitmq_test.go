/*
 * skogul, rabbitmq-receiver test
 *
 * Copyright (c) 2023 Telenor Norge AS
 * Author(s):
 *  - Kamil Oracz <kamil.oracz@telenor.no>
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

package receiver_test

import (
	"fmt"
	"net"
	"strings"
	"testing"

	"github.com/telenornms/skogul/config"
	"github.com/telenornms/skogul/receiver"
)

func TestRabbitmq(t *testing.T) {
	if testing.Short() {
		t.Skip("Short test: Not connecting to a Rabbitmq instance")
	}

	sconf := fmt.Sprintf(`
		 {
			 "receivers": {
					 "x": {
						 "type": "rabbitmq",
						 "handler": "kek",
						 "username":"guest",
						 "password":"guest",
						 "queue":"test-queue"
					 }
			 },
			 "handlers": {
					 "kek": {
							 "parser": "skogulmetric",
							 "transformers": [
									 "now"
							 ],
							 "sender": "test"
					 }
			 },
			 "senders": {
				 "test": {
					 "type": "test"
				 }
			 }
	 }`)

	conf, err := config.Bytes([]byte(sconf))

	if err != nil {
		t.Errorf("Failed to load config: %v", err)
		return
	}

	rcv := conf.Receivers["x"].Receiver.(*receiver.Rabbitmq)

	err = rcv.Start()

	if err != nil {
		t.Error(err)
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
	r := receiver.Rabbitmq{Username: "user", Password: password, Host: host, Port: port, Queue: "q"}
	err = r.Start()
	if err == nil || strings.Contains(err.Error(), "ss@w") {
		t.Errorf("wanted an error without the password, got: %v", err)
	}
	if len(connected) == 0 {
		t.Errorf("never connected: %v", err)
	}
}
