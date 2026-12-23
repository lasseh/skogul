/*
 * skogul, Prometheus parser test
 *
 * Copyright (c) 2022 Telenor Norge AS
 * Author(s):
 *  - Roshini Narasimha Raghavan <roshiragavi@gmail.com>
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
package parser_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"testing"
	"time"

	"github.com/telenornms/skogul"
	"github.com/telenornms/skogul/parser"
)

func TestPrometheus(t *testing.T) {
	b, err := os.ReadFile("./testdata/prometheus_testdata")
	if err != nil {
		t.Errorf("Failed to read test data file: %v", err)
		return
	}
	// convert byte array to json
	p := parser.Prometheus{}

	container, err := p.Parse(b)
	if err != nil {
		t.Logf("Error while parsing the data. %v", err)
		t.FailNow()
	}

	// expectedTime := 1608520832877
	metricKey1 := "dialer_name"
	metricValue1 := "federate"
	metricKey2 := "instance"
	metricValue2 := "localhost:9090"
	metricKey3 := "job"
	metricValue3 := "prometheus"
	var data1Value, data2Value, data3Value float64
	data1Value = 1
	data1Key := "net_conntrack_dialer_conn_attempted_total"
	data2Key := "conntrack_dialer_conn_attempted_total"
	data2Value = 1
	data3Key := "dialer_conn_attempted_total"
	data3Value = 1

	if container == nil || container.Metrics == nil || len(container.Metrics) == 0 {
		t.Logf("Expected parsed prometheus to return a container with at least 1 metric. Container: %v", container.Describe())
		t.FailNow()
	}
	if len(container.Metrics) != 3 {
		t.Errorf("Expected exactly 3 metrics, got %d", len(container.Metrics))
	}

	var m1 *skogul.Metric
	var m2 *skogul.Metric
	var m3 *skogul.Metric
	for _, m := range container.Metrics {
		if m.Data["net_conntrack_dialer_conn_attempted_total"] != nil {
			m1 = m
		}
		if m.Data["conntrack_dialer_conn_attempted_total"] != nil {
			m2 = m
		}
		if m.Data["dialer_conn_attempted_total"] != nil {
			m3 = m
		}
	}

	if m1 == nil || m2 == nil || m3 == nil {
		t.Errorf("missing metrics?")
	}
	if m1.Metadata[metricKey1] != metricValue1 {
		t.Logf("Expected parsed prometheus to return a metadata field value")
		t.FailNow()
	}

	if m1.Metadata[metricKey2] != metricValue2 {
		t.Logf("Expected parsed prometheus to return a metadata field value")
		t.FailNow()
	}

	if m1.Metadata[metricKey3] != metricValue3 {
		t.Logf("Expected parsed prometheus to return a metadata field value")
		t.FailNow()
	}
	if m1.Data[data1Key] != data1Value {
		t.Logf("Expected parsed prometheus to return a data field %s value, got %v. ", data1Key, m1.Data[data1Key])
		t.Logf("container: %s", container.Describe())
		t.FailNow()
	}
	if m2.Data[data2Key] != data2Value {
		t.Logf("Expected parsed prometheus to return a data field value %v", m2.Data[data2Key])
		t.FailNow()
	}
	if m3.Data[data3Key] != data3Value {
		t.Logf("Expected parsed prometheus to return a data field value %v", m3.Data[data3Key])
		t.FailNow()
	}
	if len(m1.Metadata) != 3 || len(m2.Metadata) != 0 || len(m3.Metadata) != 3 {
		t.Logf("container: %s", container.Describe())
		t.Logf("Length of the container Metrics Metadata fields are not correct %v, %v, %v", len(m1.Metadata), len(m2.Metadata), len(m3.Metadata))
		t.FailNow()
	}
	if len(container.Metrics[0].Data) != 1 || len(container.Metrics[1].Data) != 1 || len(container.Metrics[2].Data) != 1 {
		t.Logf("container: %s", container.Describe())
		t.Logf("Length of the container Metrics data are not correct %v, %v, %v", len(container.Metrics[0].Data), len(container.Metrics[1].Data), len(container.Metrics[2].Data))
		t.FailNow()
	}
}

// What an ordinary exporter sends: types, and more than one line of each.
func TestPrometheus_types(t *testing.T) {
	container, err := parser.Prometheus{}.Parse([]byte(`# HELP reqs_total Requests.
# TYPE reqs_total counter
reqs_total{code="200"} 5 1000
reqs_total{code="500"} 6 2000
# TYPE temp gauge
temp -1.5
# TYPE took histogram
took_bucket{le="0.1"} 1
took_bucket{le="+Inf"} 3
took_sum 4.5
took_count 3
# TYPE gc summary
gc{quantile="0.5"} NaN
gc{quantile="1"} 0.25
gc_sum 7
gc_count 8
# TYPE max gauge
max +Inf
other 9
other_bucket{le="1"} 10
`))
	if err != nil {
		t.Fatalf("failed to parse: %v", err)
	}
	want := map[string]float64{
		"reqs_total map[code:200]": 5,
		"reqs_total map[code:500]": 6,
		"temp map[]":               -1.5,
		"took_bucket map[le:0.1]":  1,
		"took_bucket map[le:+Inf]": 3,
		"took_sum map[]":           4.5,
		"took_count map[]":         3,
		"gc map[quantile:1]":       0.25,
		"gc_sum map[]":             7,
		"gc_count map[]":           8,
		"other map[]":              9,
		"other_bucket map[le:1]":   10,
	}
	times := map[string]int64{"reqs_total map[code:200]": 1000, "reqs_total map[code:500]": 2000}
	got := make(map[string]float64)
	for _, m := range container.Metrics {
		for name, value := range m.Data {
			key := fmt.Sprint(name, " ", m.Metadata)
			got[key], _ = value.(float64)
			if ms, ok := times[key]; ok && m.Time.UnixMilli() != ms {
				t.Errorf("%s has the time %v, want %d ms", key, m.Time, ms)
			} else if !ok && time.Since(*m.Time).Abs() > time.Minute {
				t.Errorf("%s has the time %v, want now", key, m.Time)
			}
		}
	}
	if len(container.Metrics) != len(want) || !maps.Equal(got, want) {
		t.Errorf("got %d metrics: %v\nwant %v", len(container.Metrics), got, want)
	}
	if err := container.Validate(false); err != nil {
		t.Errorf("not valid: %v", err)
	}
	if _, err := json.Marshal(container); err != nil {
		t.Errorf("can't be written as JSON: %v", err)
	}
}
