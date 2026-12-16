package api

import "testing"

func TestReaderStatus(t *testing.T) {
	c := newServer(t).client(t)
	if status := c.do("GET", "/api/reader-status", nil, nil); status != 401 {
		t.Fatalf("reader status anonymous: %d", status)
	}
	c.setup()
	var info map[string]any
	if status := c.do("GET", "/api/reader-status", nil, &info); status != 200 {
		t.Fatal(status)
	}
	if info["enabled"] != false {
		t.Fatalf("disabled reader: %v", info)
	}
	for _, key := range []string{"apiKey", "password", "token"} {
		if _, ok := info[key]; ok {
			t.Fatalf("credential field %s exposed", key)
		}
	}
}
