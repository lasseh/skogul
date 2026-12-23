/*
 * skogul,  prometheus parser
 *
 * Copyright (c) 2022 Telenor Norge AS
 * Author(s):
 *  - Roshini Narasimha Raghavan <roshiragavi@gmail.com>
 *  - Kristian Lyngstøl <kly@kly.no>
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
package parser

import (
	"bytes"
	"maps"
	"math"
	"slices"

	"github.com/prometheus/common/expfmt"
	"github.com/prometheus/common/model"
	"github.com/telenornms/skogul"
)

type Prometheus struct{}

// Parse makes one metric of each line, with the labels as metadata. That
// goes for the lines of a histogram or a summary too, so it doesn't matter
// if the exporter says what type they are.
func (data Prometheus) Parse(b []byte) (*skogul.Container, error) {
	parser := expfmt.NewTextParser(model.LegacyValidation)
	families, err := parser.TextToMetricFamilies(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	now := model.TimeFromUnixNano(skogul.Now().UnixNano())
	samples, err := expfmt.ExtractSamples(&expfmt.DecodeOptions{Timestamp: now}, slices.Collect(maps.Values(families))...)
	if err != nil {
		return nil, err
	}
	container := skogul.Container{
		Metrics: make([]*skogul.Metric, 0, len(samples)),
	}
	for _, sample := range samples {
		value := float64(sample.Value)
		// NaN is how a summary says that it's empty. Neither JSON nor
		// Influx has a way to write these, and one of them would stop
		// the whole container.
		if math.IsNaN(value) || math.IsInf(value, 0) {
			continue
		}
		t := sample.Timestamp.Time()
		metric := skogul.Metric{
			Time:     &t,
			Metadata: make(map[string]interface{}),
			Data:     map[string]interface{}{string(sample.Metric[model.MetricNameLabel]): value},
		}
		for name, label := range sample.Metric {
			if name != model.MetricNameLabel {
				metric.Metadata[string(name)] = string(label)
			}
		}
		container.Metrics = append(container.Metrics, &metric)
	}
	return &container, nil
}
