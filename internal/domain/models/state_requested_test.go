package models

import (
	"slices"
	"testing"
	"time"
)

func TestLocalState_Requested(t *testing.T) {
	var s LocalState
	s.AddRequested([]string{"web"}, false)
	s.AddRequested([]string{"db", "web"}, false)
	if !slices.Equal(s.Requested, []string{"db", "web"}) {
		t.Fatalf("Requested = %v, want the union", s.Requested)
	}
	if !s.LeftOut("worker") || s.LeftOut("web") {
		t.Error("only worker was left out")
	}

	s.DropRequested("db")
	s.DropRequested("web")
	if s.Requested == nil || s.LeftOut("worker") {
		t.Errorf("Requested = %#v: empty is known, and excuses nothing", s.Requested)
	}
}

func TestLocalState_RequestedUnknownUntilFullUp(t *testing.T) {
	s := LocalState{LastUp: time.Now()}
	s.AddRequested([]string{"web"}, false)
	if s.Requested != nil {
		t.Fatalf("Requested = %v: what ran before is unknown", s.Requested)
	}
	s.DropRequested("web")
	if s.Requested != nil {
		t.Fatal("dropping a name must not turn unknown into known")
	}
	s.AddRequested([]string{"web", "worker"}, true)
	if len(s.Requested) != 2 {
		t.Fatalf("Requested = %v, want both", s.Requested)
	}
}
