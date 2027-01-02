//go:build grove_preview

package main

import (
	"reflect"
	"testing"
	"time"
)

func TestPreviewExposesOnlySimulatedReads(t *testing.T) {
	d := &Desktop{now: time.Unix(1700000000, 0)}
	typ := reflect.TypeOf(d)
	if typ.NumMethod() != 3 {
		t.Fatalf("unexpected preview bindings: %v", typ.NumMethod())
	}
	view := d.Status()
	key := view["ConnectionKey"].(string)
	if key == "" || view["Stage"] != "ready" || d.Account()["ConnectionKey"] != key || len(d.Activity(key)) < 2 {
		t.Fatal("missing simulated account or activity")
	}
	if len(d.Activity("other")) != 0 {
		t.Fatal("returned activity for unknown account")
	}
}
