/*
 * skogul, mysql tests
 *
 * Copyright (c) 2019-2026 Telenor Norge AS
 * Author(s):
 *  - Kristian Lyngstøl <kly@kly.no>
 *  - Aslak Bakkeland <aslak.bakkeland@telenor.no>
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

// Mysql:
//
// These tests require mariadb or MySQL to run, with a database "skogul",
// user root and password "lol" (....). To get that up and running, the
// simplest solution is a docker container with mariadb:
//
// Working test-setup for MySQL/Mariadb tests:
// docker run -ti -e MYSQL_ROOT_PASSWORD=lol -n kek --network=host mariadb
// docker exec -ti kek mysql
// MariaDB [(none)]> create database skogul
// MariaDB [(none)]> use skogul
// MariaDB [skogul]> create table test (timestamp varchar(100) not null, src varchar(100) not null, name varchar(100) not null, data varchar(100) not null);
//
//
// Postgres:
//
// docker run -n kjeks --network=host -e POSTGRES_PASSWORD=finnlandshette -ti postgres
// docker exec -n kjeks psql -U postgres
// > create database skogul;
// > \c skogul
// > create table test (ts varchar(100) not null, meta varchar(100) not null, data varchar(100) not null);
//
// The "not null" bit is important: Some tests explicitly try sending data
// with missing fields to ensure that errors are caught.

import (
	"fmt"
	"net"
	"sync/atomic"
	"testing"
	"time"

	"github.com/telenornms/skogul"
	"github.com/telenornms/skogul/config"
	"github.com/telenornms/skogul/sender"
)

var sqlBase = `
{
	"senders": {
		"sql": {
			"type": "sql",
			%s
		}
	}
}`

func sqlTestAuto(t *testing.T, url string) *config.Config {
	t.Helper()
	conf, err := config.Bytes(fmt.Appendf(nil, sqlBase, url))
	if conf == nil {
		t.Errorf("Bytes(\"%s\" failed", url)
	}
	if err != nil {
		t.Errorf("Bytes(\"%s\" failed: %v", url, err)
	}
	return conf
}

func sqlTestAutoNeg(t *testing.T, url string) {
	t.Helper()
	conf, err := config.Bytes(fmt.Appendf(nil, sqlBase, url))
	if conf != nil {
		t.Errorf("Bytes(\"%s\" succeeded, but expected failure. Val: %v", url, conf)
	}
	if err == nil {
		t.Errorf("Bytes(\"%s\" succeeded, but expected failure. Val: %v", url, conf)
	}
}

func sqlSender(t *testing.T, conf string) *sender.SQL {
	t.Helper()
	cnf := sqlTestAuto(t, conf)
	if cnf == nil {
		t.Errorf("Failed to build configuration")
		return nil
	}
	s, ok := cnf.Senders["sql"].Sender.(*sender.SQL)
	if !ok {
		t.Errorf("Failed to cast postgres sender to SQL sender?")
		return nil
	}
	return s
}

func getValidContainer() *skogul.Container {
	c := skogul.Container{}
	me := skogul.Metric{}
	n := time.Now()
	me.Time = &n
	me.Metadata = make(map[string]any)
	me.Data = make(map[string]any)
	me.Metadata["src"] = "Test"
	me.Data["name"] = "Foo Bar"
	me.Data["data"] = "something"
	c.Metrics = []*skogul.Metric{&me}
	return &c
}

func TestSQL_auto(t *testing.T) {
	sqlTestAutoNeg(t, `"driver":"mysql"`)
	sqlTestAutoNeg(t, `"driver":"mysql","connstr": "something"`)
	sqlTestAutoNeg(t, `"driver":"mysql","query": "something"`)
	sqlTestAuto(t, `"driver":"mysql","connstr":"something","query": "blatti"`)
	sqlTestAuto(t, `"driver":"mysql","connstr":"foo:bar@/blatt", "query":"foo%20bar"`)
	sqlTestAutoNeg(t, `"driver":"postgres"`)
	sqlTestAuto(t, `"driver":"postgres","connstr":"something","query": "blatti"`)
	sqlTestAutoNeg(t, `"driver":"postgres","connstr":"something","query": "blatti","timeout":"-1s"`)
}

func TestSQL_tls_config(t *testing.T) {
	// TLS validation is tested in detail in internal/sql/tls_test.go.
	// Here we verify the sender integrates with that validation.

	// Invalid: cert without key
	sqlTestAutoNeg(t, `"driver":"mysql","connstr":"x","query":"INSERT","certfile":"/cert.pem"`)

	// Invalid: cert+key without CA or insecure
	sqlTestAutoNeg(t, `"driver":"mysql","connstr":"x","query":"INSERT","certfile":"/cert.pem","keyfile":"/key.pem"`)

	// Valid: insecure flag alone
	sqlTestAuto(t, `"driver":"mysql","connstr":"x","query":"INSERT","insecure":true`)

	// Valid: full mTLS config (file existence checked at runtime)
	sqlTestAuto(t, `"driver":"mysql","connstr":"x","query":"INSERT","cafile":"/ca.pem","certfile":"/cert.pem","keyfile":"/key.pem"`)
}

func TestSQL_mysql_basic(t *testing.T) {
	s := sqlSender(t, `"driver":"mysql","connstr": "root:lol@/skogul", "query": "INSERT INTO test VALUES(${timestamp},${metadata.src},${name},${data});"`)
	if s == nil {
		t.Errorf("Failed to get sender")
	}
}

func TestSQL_postgres_basic(t *testing.T) {
	s := sqlSender(t, `"driver":"postgres","connstr":"database=skogul sslmode=disable user=postgres password=finnlandshette","query":"INSERT INTO test (ts, meta,data) VALUES(${timestamp},${json.metadata},${json.data})"`)
	if s == nil {
		t.Errorf("Failed to get sender")
	}
}

func TestSQL_mysql_connect(t *testing.T) {
	if testing.Short() {
		t.Skip("Short test: Not connecting to a MySQL database")
	}
	createTable := "create table test (timestamp varchar(100) not null, src varchar(100) not null, name varchar(100) not null, data varchar(100) not null);"
	t.Logf("Assuming database name skogul and table ala: %s", createTable)
	s := sqlSender(t, `"driver":"mysql","connstr": "root:lol@/skogul", "query": "INSERT INTO test VALUES(${timestamp},${metadata.src},${name},${data});"`)

	container := getValidContainer()

	if err := s.Send(container); err != nil {
		t.Errorf("SQL.Send failed: %v", err)
	}

	container.Metrics[0].Time = nil
	if err := s.Send(container); err == nil {
		t.Errorf("SQL.Send succeeded with missing timestamp")
	}
}

func TestSQL_mysql_json(t *testing.T) {
	if testing.Short() {
		t.Skip("Short test: Not connecting to a MySQL database")
	}
	s := sqlSender(t, `"driver":"mysql","connstr":"root:lol@/skogul","query":"INSERT INTO test VALUES(${timestamp},'foo',${json.metadata},${json.data})"`)
	if s == nil {
		t.Errorf("Failed to get sender")
		t.Skip("Can't proceed without a sender")
	}
	container := getValidContainer()
	if err := s.Send(container); err != nil {
		t.Errorf("Failed to send to mysql: %v", err)
	}
}

func TestSQL_postgres_json(t *testing.T) {
	if testing.Short() {
		t.Skip("Short test: Not connecting to a MySQL database")
	}
	s := sqlSender(t, `"driver":"postgres","connstr":"database=skogul sslmode=disable user=postgres password=finnlandshette","query":"INSERT INTO test (ts, meta,data) VALUES(${timestamp},${json.metadata},${json.data})"`)
	if s == nil {
		t.Errorf("Failed to get sender")
		t.Skip("Can't proceed without a sender")
	}
	container := getValidContainer()
	if err := s.Send(container); err != nil {
		t.Errorf("Failed to send to postgres: %v", err)
	}
}

// A database that accepts the connection and says nothing used to hold
// Send, and with it the caller, for ever.
func TestSQL_timeout(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Failed to listen: %v", err)
	}
	defer ln.Close()
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			defer conn.Close()
		}
	}()
	port := ln.Addr().(*net.TCPAddr).Port

	for driver, connstr := range map[string]string{
		"mysql":    fmt.Sprintf("x:y@tcp(127.0.0.1:%d)/skogul", port),
		"postgres": fmt.Sprintf("host=127.0.0.1 port=%d user=x dbname=skogul sslmode=disable", port),
	} {
		s := sqlSender(t, fmt.Sprintf(`"driver":"%s","connstr":"%s","timeout":"1s","query":"INSERT INTO test VALUES(${timestamp},${metadata.src},${name},${data});"`, driver, connstr))
		done := make(chan error, 1)
		go func() { done <- s.Send(getValidContainer()) }()
		select {
		case err := <-done:
			if err == nil {
				t.Errorf("%s: SQL.Send succeeded against a database that says nothing", driver)
			}
		case <-time.After(5 * time.Second):
			t.Errorf("%s: SQL.Send still waiting after 5s with a timeout of 1s", driver)
		}
	}
}

// Postgres again, but this one finishes the handshake before it goes
// quiet. lib/pq doesn't look at the context there.
func TestSQL_postgres_stalled(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Failed to listen: %v", err)
	}
	defer ln.Close()
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			defer conn.Close()
			conn.Read(make([]byte, 1024))
			conn.Write([]byte("R\x00\x00\x00\x08\x00\x00\x00\x00")) // AuthenticationOk
			conn.Write([]byte("Z\x00\x00\x00\x05I"))                // ReadyForQuery
		}
	}()

	s := sqlSender(t, fmt.Sprintf(`"driver":"postgres","connstr":"host=127.0.0.1 port=%d user=x dbname=skogul sslmode=disable","timeout":"1s","query":"INSERT INTO test VALUES(${name});"`, ln.Addr().(*net.TCPAddr).Port))
	done := make(chan error, 1)
	go func() { done <- s.Send(getValidContainer()) }()
	select {
	case err := <-done:
		if err == nil {
			t.Error("SQL.Send succeeded against a database that stopped answering")
		}
	case <-time.After(5 * time.Second):
		t.Error("SQL.Send still waiting after 5s with a timeout of 1s")
	}
}

// With a limit on the connections, the sends that find them all in use wait
// for one. The database here says nothing, so none is handed on.
func TestSQL_maxconns(t *testing.T) {
	const senders = 10
	for conf, want := range map[string]int32{
		"":              senders,
		`"maxconns":2,`: 2,
	} {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatalf("Failed to listen: %v", err)
		}
		defer ln.Close()
		var conns atomic.Int32
		go func() {
			for {
				conn, err := ln.Accept()
				if err != nil {
					return
				}
				defer conn.Close()
				conns.Add(1)
			}
		}()

		s := sqlSender(t, fmt.Sprintf(`"driver":"postgres",%s"connstr":"host=127.0.0.1 port=%d user=x dbname=skogul sslmode=disable","timeout":"2s","query":"INSERT INTO test VALUES(${name});"`, conf, ln.Addr().(*net.TCPAddr).Port))
		done := make(chan error, senders)
		for range senders {
			go func() { done <- s.Send(getValidContainer()) }()
		}
		time.Sleep(time.Second)
		if got := conns.Load(); got != want {
			t.Errorf("%d sends at once with %q opened %d connections, want %d", senders, conf, got, want)
		}
		for range senders {
			if err := <-done; err == nil {
				t.Error("SQL.Send succeeded against a database that says nothing")
			}
		}
	}
}

func TestSQL_maxconns_negative(t *testing.T) {
	s := sender.SQL{ConnStr: "x", Query: "x", Driver: "postgres", MaxConns: -1}
	if err := s.Verify(); err == nil {
		t.Error("Verify accepted a negative MaxConns")
	}
}
