package main

import (
	"encoding/hex"
	"fmt"
	"testing"
)

// func TestEncodeDnsName(t *testing.T) {
// 	input := "google.com"
// 	want := "6google3com0"

// 	got := encodeDnsName(input)

// 	if got != want {
// 		t.Errorf("Got %s; Want %s", got, want)
// 	}
// }

func TestBuildQuery(t *testing.T) {
	input := "www.example.com"
	want := "3c5f0100000100000000000003777777076578616d706c6503636f6d0000010001"

	got, _ := buildQuery(input, 1)

	fmt.Println(hex.EncodeToString(got))
	fmt.Println(want)
	if hex.EncodeToString(got) != want {
		t.Errorf("Got %s; Want %s", got, want)
	}
}
