package store

import (
	"testing"

	"github.com/hualong/patrol/internal/domain"
)

// TestReserveVehicleNeverLeavesOverlappingOccupations describes the expected
// occupancy invariant when one request overlaps several occupations that do not
// overlap each other.
//
// Input: vehicle V1 already carries two back-to-back reservations that do not
// touch each other — G-MORNING for 08:00-10:00 submitted at 07:00, and
// G-NOON for 10:00-12:00 submitted at 09:00. A third group then asks for
// 09:00-11:00, which straddles both, with a submission stamp of 08:00 (later
// than G-MORNING, earlier than G-NOON).
//
// Expected output: the request loses, because an overlapping reservation
// (G-MORNING) was submitted before it. The caller gets a conflict notice naming
// that earlier holder plus idle-vehicle recommendations, and the committed
// occupancy for V1 stays exactly the two original windows. In no case may the
// vehicle end up with two occupations whose time windows overlap.
func TestReserveVehicleNeverLeavesOverlappingOccupations(t *testing.T) {
	s := newTestStore(t)
	s.RegisterVehicle("V1")
	s.RegisterVehicle("V2")

	morning := domain.Occupation{
		VehicleID: "V1", GroupID: "G-MORNING",
		Start:       mustTime("2026-08-16T08:00:00Z"),
		End:         mustTime("2026-08-16T10:00:00Z"),
		SubmittedAt: mustTime("2026-08-16T07:00:00Z"),
	}
	noon := domain.Occupation{
		VehicleID: "V1", GroupID: "G-NOON",
		Start:       mustTime("2026-08-16T10:00:00Z"),
		End:         mustTime("2026-08-16T12:00:00Z"),
		SubmittedAt: mustTime("2026-08-16T09:00:00Z"),
	}
	if d := s.ReserveVehicle(morning); !d.Granted {
		t.Fatalf("morning reservation should be granted: %+v", d)
	}
	if d := s.ReserveVehicle(noon); !d.Granted {
		t.Fatalf("noon reservation should be granted (windows only touch): %+v", d)
	}
	if got := len(s.Occupations("V1")); got != 2 {
		t.Fatalf("expected 2 committed occupations before the straddling request, got %d", got)
	}

	straddle := domain.Occupation{
		VehicleID: "V1", GroupID: "G-STRADDLE",
		Start:       mustTime("2026-08-16T09:00:00Z"),
		End:         mustTime("2026-08-16T11:00:00Z"),
		SubmittedAt: mustTime("2026-08-16T08:00:00Z"),
	}
	dec := s.ReserveVehicle(straddle)
	if dec.Granted {
		t.Fatalf("the straddling request must lose to the earlier-submitted holder, got granted with evicted=%+v",
			dec.Evicted)
	}
	if dec.Conflict == nil {
		t.Fatal("a rejected reservation must report the conflicting occupation")
	}
	if dec.Conflict.GroupID != "G-MORNING" {
		t.Fatalf("expected the conflict to name the earliest-submitted holder G-MORNING, got %s",
			dec.Conflict.GroupID)
	}
	if len(dec.Recommendations) == 0 || dec.Recommendations[0] != "V2" {
		t.Fatalf("expected idle-vehicle recommendation V2, got %v", dec.Recommendations)
	}

	occ := s.Occupations("V1")
	if len(occ) != 2 {
		t.Fatalf("expected the two original occupations to survive, got %d: %+v", len(occ), occ)
	}
	groups := map[string]bool{}
	for _, o := range occ {
		groups[o.GroupID] = true
	}
	if !groups["G-MORNING"] || !groups["G-NOON"] {
		t.Fatalf("expected G-MORNING and G-NOON to remain, got %+v", occ)
	}
	for i := 0; i < len(occ); i++ {
		for j := i + 1; j < len(occ); j++ {
			if occ[i].Overlaps(occ[j]) {
				t.Fatalf("vehicle V1 must never hold overlapping occupations: %+v and %+v", occ[i], occ[j])
			}
		}
	}
}

// TestReserveVehicleStraddlingRequestWinsWhenEarliest covers the mirror case:
// a straddling request submitted before every overlapping holder must win and
// evict all of them, again leaving no overlapping occupations behind.
func TestReserveVehicleStraddlingRequestWinsWhenEarliest(t *testing.T) {
	s := newTestStore(t)
	s.RegisterVehicle("V1")

	first := domain.Occupation{
		VehicleID: "V1", GroupID: "G-MORNING",
		Start:       mustTime("2026-08-16T08:00:00Z"),
		End:         mustTime("2026-08-16T10:00:00Z"),
		SubmittedAt: mustTime("2026-08-16T07:30:00Z"),
	}
	second := domain.Occupation{
		VehicleID: "V1", GroupID: "G-NOON",
		Start:       mustTime("2026-08-16T10:00:00Z"),
		End:         mustTime("2026-08-16T12:00:00Z"),
		SubmittedAt: mustTime("2026-08-16T07:45:00Z"),
	}
	s.ReserveVehicle(first)
	s.ReserveVehicle(second)

	straddle := domain.Occupation{
		VehicleID: "V1", GroupID: "G-EARLY",
		Start:       mustTime("2026-08-16T09:00:00Z"),
		End:         mustTime("2026-08-16T11:00:00Z"),
		SubmittedAt: mustTime("2026-08-16T07:00:00Z"),
	}
	dec := s.ReserveVehicle(straddle)
	if !dec.Granted {
		t.Fatalf("the earliest-submitted request must win: %+v", dec)
	}
	if len(dec.Evicted) != 2 {
		t.Fatalf("expected both later holders to be evicted, got %+v", dec.Evicted)
	}

	occ := s.Occupations("V1")
	if len(occ) != 1 || occ[0].GroupID != "G-EARLY" {
		t.Fatalf("expected G-EARLY as the sole occupant, got %+v", occ)
	}
}

// TestReserveVehicleTieKeepsIncumbent covers the tie-breaking rule: an equal
// submission stamp leaves the existing holder in place.
func TestReserveVehicleTieKeepsIncumbent(t *testing.T) {
	s := newTestStore(t)
	s.RegisterVehicle("V1")
	stamp := mustTime("2026-08-16T07:00:00Z")

	held := domain.Occupation{
		VehicleID: "V1", GroupID: "G-HELD",
		Start:       mustTime("2026-08-16T08:00:00Z"),
		End:         mustTime("2026-08-16T10:00:00Z"),
		SubmittedAt: stamp,
	}
	if d := s.ReserveVehicle(held); !d.Granted {
		t.Fatalf("first reservation should be granted: %+v", d)
	}

	tie := domain.Occupation{
		VehicleID: "V1", GroupID: "G-TIE",
		Start:       mustTime("2026-08-16T09:00:00Z"),
		End:         mustTime("2026-08-16T11:00:00Z"),
		SubmittedAt: stamp,
	}
	dec := s.ReserveVehicle(tie)
	if dec.Granted {
		t.Fatalf("an equal submission stamp must not displace the holder: %+v", dec)
	}
	if dec.Conflict == nil || dec.Conflict.GroupID != "G-HELD" {
		t.Fatalf("expected conflict with G-HELD, got %+v", dec.Conflict)
	}
	if occ := s.Occupations("V1"); len(occ) != 1 || occ[0].GroupID != "G-HELD" {
		t.Fatalf("expected G-HELD to remain the sole occupant, got %+v", occ)
	}
}
