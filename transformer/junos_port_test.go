/*
 * skogul, junos port sensor test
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

package transformer_test

import (
	"testing"

	pb "github.com/telenornms/skogul/gen/junos/telemetry"
	"google.golang.org/protobuf/proto"
)

// What docs/examples/juniper does to a port sensor
// (/junos/system/linecard/interface/), written out here since the example
// handles every other sensor too.
const junosPortConf = `{
	"handlers": {
		"juniperxform": {
			"parser": "protobuf",
			"transformers": ["interface_stats", "flatten", "extract_names", "remove", "flatten_systemId"],
			"sender": "null"
		}
	},
	"transformers": {
		"interface_stats": {"type": "split", "field": ["interface_stats"]},
		"flatten": {"type": "data", "flatten": [["ingress_stats"], ["egress_stats"]]},
		"extract_names": {"type": "metadata", "copyFromData": [{"source": "if_name", "delete": true}]},
		"remove": {"type": "data", "remove": ["ingress_stats", "egress_stats"]},
		"flatten_systemId": {"type": "replace", "regex": "-.*$", "source": "systemId"}
	},
	"senders": {"null": {"type": "null"}}
}`

// A port sensor carries one interface_stats entry per interface, and each
// of them has to come out as a metric of its own.
func TestJunosPortSensor(t *testing.T) {
	conf := testConfOk(t, junosPortConf)
	h := conf.Handlers["juniperxform"].Handler

	names := []string{"et-0/0/0", "et-0/0/1"}
	in := []uint64{100, 200}
	out := []uint64{101, 201}
	port := pb.Port{}
	for i := range names {
		port.InterfaceStats = append(port.InterfaceStats, &pb.InterfaceInfos{
			IfName:       &names[i],
			IngressStats: &pb.InterfaceStats{IfPkts: &in[i]},
			EgressStats:  &pb.InterfaceStats{IfPkts: &out[i]},
		})
	}
	jnpr := pb.JuniperNetworksSensors{}
	proto.SetExtension(&jnpr, pb.E_JnprInterfaceExt, &port)
	eps := pb.EnterpriseSensors{}
	proto.SetExtension(&eps, pb.E_JuniperNetworks, &jnpr)
	systemID, sensor, now := "router-re0", "sensor:/junos/system/linecard/interface/:/junos/system/linecard/interface/:PFE", uint64(1766579696000)
	b, err := proto.Marshal(&pb.TelemetryStream{SystemId: &systemID, SensorName: &sensor, Timestamp: &now, Enterprise: &eps})
	if err != nil {
		t.Fatalf("failed to marshal the port sensor: %v", err)
	}

	c, err := h.Parse(b)
	if err != nil {
		t.Fatalf("failed to parse the port sensor: %v", err)
	}
	if err := h.Transform(c); err != nil {
		t.Fatalf("failed to transform the port sensor: %v", err)
	}
	if err := c.Validate(false); err != nil {
		t.Fatalf("port sensor did not validate: %v", err)
	}
	if len(c.Metrics) != len(names) {
		t.Fatalf("wanted %d metrics, one per interface, got %d", len(names), len(c.Metrics))
	}
	for i, m := range c.Metrics {
		checkM(t, m, "if_name", names[i])
		checkM(t, m, "systemId", "router")
		for field, want := range map[string]interface{}{
			"ingress_stats__if_pkts": float64(in[i]),
			"egress_stats__if_pkts":  float64(out[i]),
			"if_name":                nil,
			"ingress_stats":          nil,
			"egress_stats":           nil,
		} {
			if m.Data[field] != want {
				t.Errorf("metric %d: wanted data field %s to be %#v, got %#v", i, field, want, m.Data[field])
			}
		}
	}
}
