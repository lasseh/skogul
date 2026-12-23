/*
 * skogul, linefile receiver internal tests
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
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/telenornms/skogul"
	"github.com/telenornms/skogul/parser"
	"github.com/telenornms/skogul/sender"
)

// Post must not get to remove what wasn't sent, and neither must the next
// file. A line that can't be parsed is no better the next time.
func TestLineFileAdvanced_unsent(t *testing.T) {
	const good, bad = `{"timestamp":"2026-12-23T12:00:00Z","data":{"a":1}}`, `junk`
	ok := &sender.Null{}
	fails := &sender.ForwardAndFail{Next: skogul.SenderRef{S: ok}}
	for name, c := range map[string]struct {
		sender  skogul.Sender
		content string
		kept    int
	}{
		"sent":         {ok, good, 0},
		"send fails":   {fails, good, 2},
		"can't parse":  {ok, bad, 0},
		"one of three": {fails, bad + "\n" + good + "\n" + bad, 2},
		"too long":     {ok, good + "\n" + strings.Repeat("x", 70000) + "\n" + good, 2},
	} {
		t.Run(name, func(t *testing.T) {
			h := skogul.Handler{Sender: c.sender}
			if err := h.SetParser(parser.JSONMetric{}); err != nil {
				t.Fatalf("failed to set the parser: %v", err)
			}
			moved := t.TempDir() + "/moved"
			lf := LineFileAdvanced{
				File:    t.TempDir() + "/in",
				NewFile: moved,
				Handler: skogul.HandlerRef{H: &h},
				Post:    "rm " + moved,
				Shell:   "/bin/sh -c",
			}
			for range 2 {
				if err := os.WriteFile(lf.File, []byte(c.content), 0o600); err != nil {
					t.Fatalf("failed to write: %v", err)
				}
				if err := lf.read(); (err != nil) != (c.kept > 0) {
					t.Errorf("read returned %v", err)
				}
			}
			kept, _ := filepath.Glob(moved + "*")
			if len(kept) != c.kept {
				t.Errorf("kept %v, want %d files", kept, c.kept)
			}
			for _, f := range kept {
				if b, _ := os.ReadFile(f); string(b) != c.content {
					t.Errorf("%s has %d bytes, want %d", f, len(b), len(c.content))
				}
			}
		})
	}
}
