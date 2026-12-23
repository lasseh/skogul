/*
 * skogul, http receiver internal tests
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
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/telenornms/skogul"
	"github.com/telenornms/skogul/parser"
	"github.com/telenornms/skogul/sender"
)

func httpAnswer(t *testing.T, s skogul.Sender, body io.Reader) *httptest.ResponseRecorder {
	t.Helper()
	h := skogul.Handler{Sender: s}
	if err := h.SetParser(parser.JSON{}); err != nil {
		t.Fatalf("failed to set the parser: %v", err)
	}
	w := httptest.NewRecorder()
	r := receiver{Handler: &h, settings: &HTTP{stats: &httpStats{}}}
	r.ServeHTTP(w, httptest.NewRequest("POST", "/", body))
	return w
}

// Bad data is up to the client, a sender that fails is not.
func TestHTTPStatus(t *testing.T) {
	const good = `{"metrics":[{"timestamp":"2026-12-23T12:00:00Z","data":{"a":1}}]}`
	ok := &sender.Null{}
	fails := &sender.ForwardAndFail{Next: skogul.SenderRef{S: ok}}
	for name, c := range map[string]struct {
		sender skogul.Sender
		body   string
		code   int
		answer string
	}{
		"ok":           {ok, good, 204, ""},
		"not json":     {ok, "junk", 400, "parsing failed"},
		"no metrics":   {ok, `{}`, 400, "validation failed"},
		"sender fails": {fails, good, 502, `{"Message":"sender failed"}`},
	} {
		t.Run(name, func(t *testing.T) {
			w := httpAnswer(t, c.sender, strings.NewReader(c.body))
			if w.Code != c.code || !strings.Contains(w.Body.String(), c.answer) {
				t.Errorf("got %d %q, want %d and %q", w.Code, w.Body, c.code, c.answer)
			}
		})
	}
}

// A chunked request doesn't say how long it is.
func TestHTTPUnknownLength(t *testing.T) {
	for body, code := range map[string]int{
		`{"metrics":[{"timestamp":"2026-12-23T12:00:00Z","data":{"a":1}}]}`: 204,
		"": 400,
	} {
		// httptest only knows the length of the readers it knows
		w := httpAnswer(t, &sender.Null{}, io.MultiReader(strings.NewReader(body)))
		if w.Code != code {
			t.Errorf("got %d %q for %q, want %d", w.Code, w.Body, body, code)
		}
	}
}
