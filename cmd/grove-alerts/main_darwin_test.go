//go:build cgo

package main

import "testing"

func TestAlertRouting(t *testing.T) {
	for _, tc := range []struct {
		id, op, title, body string
		account             int
	}{
		{"1.failure", "failure", "Grove sync failed · Account 1", "Open Grove to check sync status and recovery.", 1},
		{"2.failure", "authorization", "Grove needs Google Drive access · Account 2", "Check your Google authorization in Grove.", 2},
		{"2.conflicts", "conflicts", "Grove found conflicting changes · Account 2", "Open Grove to review unresolved conflicts.", 2},
		{"1.conflicts", "clear", "", "", 1},
	} {
		title, body, ok := alertText(tc.id, tc.op)
		if !ok || title != tc.title || body != tc.body || alertAccount(tc.id) != tc.account {
			t.Fatal("wrong message or account", tc.id)
		}
	}
	for _, id := range []string{"", "3.failure", "2.failure.private", "1.private", "../2.conflicts"} {
		if alertAccount(id) != 0 {
			t.Fatal("accepted foreign identifier")
		}
	}
	for _, op := range []string{"conflicts", "private error", "/tmp/private", ""} {
		if _, _, ok := alertText("1.failure", op); ok {
			t.Fatal("accepted unsafe payload")
		}
	}
}
