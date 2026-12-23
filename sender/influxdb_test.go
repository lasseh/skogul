/*
 * skogul, influxdb tests
 *
 * Copyright (c) 2019 Telenor Norge AS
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

package sender_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	log "github.com/sirupsen/logrus"
	"github.com/telenornms/skogul"
	"github.com/telenornms/skogul/config"
	"github.com/telenornms/skogul/sender"
)

func TestInfluxDB(t *testing.T) {
	_, err := config.Bytes([]byte(`
{
   "senders": {
     "ok1": {
       "type": "influxdb",
       "url": "http://localhost/write?db=foo",
       "measurement": "bar"
     },
     "ok2": {
       "type": "influxdb",
       "url": "http://localhost/write?db=foo",
       "measurementfrommetadata": "bar"
     },
     "ok1": {
       "type": "influxdb",
       "url": "http://localhost/write?db=foo",
       "measurement": "bar",
       "measurementfrommetadata": "baz"
     }
   }
}`))
	if err != nil {
		t.Errorf("Failed to load config for influxdb test: %v", err)
		return
	}
}

func TestInfluxDB_fail(t *testing.T) {
	log.SetLevel(log.TraceLevel)
	if _, err := config.Bytes([]byte(`
{
   "senders": {
     "bad": {
       "type": "influxdb",
       "url": "http://localhost/write?db=foo"
     }
   }
}`)); err == nil {
		t.Errorf("Loaded config despite it being invalid.")
		return
	}
	if _, err := config.Bytes([]byte(`
{
   "senders": {
     "bad": {
       "type": "influxdb"
     }
   }
}`)); err == nil {
		t.Errorf("Loaded config despite it being invalid.")
		return
	}
	if _, err := config.Bytes([]byte(`
{
   "senders": {
     "bad": {
       "type": "influxdb",
       "url": "http://localhost/write?db=foo",
       "measurement": { "foo": "bar" }
     }
   }
}`)); err == nil {
		t.Errorf("Loaded config despite it being invalid.")
		return
	}
}

func TestInfluxDBEscape(t *testing.T) {
	var body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		body = string(b)
	}))
	defer srv.Close()
	now := time.Unix(1, 0)
	send := func(s *sender.InfluxDB, meta, data map[string]any) string {
		t.Helper()
		c := skogul.Container{Metrics: []*skogul.Metric{{Time: &now, Metadata: meta, Data: data}}}
		if err := s.Send(&c); err != nil {
			t.Fatalf("Send failed: %v", err)
		}
		return body
	}

	s := &sender.InfluxDB{URL: srv.URL, MeasurementFromMetadata: "name"}
	got := send(s, map[string]any{"name": "a b,c\nd"}, map[string]any{"x\ny": int64(1)})
	want := `a\ b\,c\nd,name=a\ b\,c\nd x\ny=1i 1000000000` + "\n"
	if got != want {
		t.Errorf("wanted\n%s, got\n%s", want, got)
	}

	// Written by whoever made the configuration, so not ours to change
	s = &sender.InfluxDB{URL: srv.URL, Measurement: "cpu,site=here"}
	got = send(s, nil, map[string]any{"x": int64(1)})
	want = "cpu,site=here x=1i 1000000000\n"
	if got != want {
		t.Errorf("wanted\n%s, got\n%s", want, got)
	}
}
