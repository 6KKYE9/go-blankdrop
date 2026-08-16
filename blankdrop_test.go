package main

import (
	"reflect"
	"testing"
)

func TestDrop(t *testing.T) {
	in := []string{"a", "", "b", "", "c"}
	got := Drop(in, false)
	want := []string{"a", "b", "c"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}

func TestDropTrim(t *testing.T) {
	in := []string{"a", "   ", "b"}
	got := Drop(in, true)
	want := []string{"a", "b"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}

func TestCollapse(t *testing.T) {
	in := []string{"a", "", "", "b", "", "c"}
	got := Collapse(in, false)
	want := []string{"a", "", "b", "", "c"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}

func TestKeep(t *testing.T) {
	in := []string{"a", "", "", "", "b"}
	got := Keep(in, false, 1)
	want := []string{"a", "", "b"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}

func TestKeepZero(t *testing.T) {
	in := []string{"a", "", "", "b"}
	got := Keep(in, false, 0)
	want := []string{"a", "b"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("keep=0 should equal Drop: got %v", got)
	}
}
