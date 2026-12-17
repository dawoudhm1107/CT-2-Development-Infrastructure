package hello

import "testing"

func TestMessage(t *testing.T) {
	got := Message()
	want := "hello world"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
