package main

import "testing"
import "bytes"

func TestEncodeDnsName(t *testing.T) {
  input := "google.com"
  want := "6google3com0"

  got := encodeDnsName(input)

  if got != want {
    t.Errorf("Got %s; Want %s", got, want)
  }
}

func TestBuildQuery(t *testing.T) {
  input := "example.com"
  // want := "b'D\xcb\x01\x00\x00\x01\x00\x00\x00\x00\x00\x00\x07example\x03com\x00\x00\x01\x00\x01'"
  want := []byte{1,2,3}

  got := buildQuery(input, 1)

  if !bytes.Equal(got, want) {
    t.Errorf("Got %s; Want %s", got, want)
  }
}
