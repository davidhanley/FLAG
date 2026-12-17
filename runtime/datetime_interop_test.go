package runtime

import (
	"testing"
	"time"
)

func TestAnyToValueTemporal(t *testing.T) {
	tm := time.Date(2026, 3, 8, 1, 2, 3, 4, time.UTC)
	if got := anyToValue(tm); !isType[*dateImpl](got) {
		t.Fatalf("time.Time -> %v", "?")
	}
	if got := anyToValue(&tm); got.String() != anyToValue(tm).String() {
		t.Fatalf("*time.Time mismatch: %s", got.String())
	}
	var nilTime *time.Time
	if got := anyToValue(nilTime); !IsNil(got) {
		t.Fatalf("nil *time.Time should be nil, got %v", got)
	}
	d := anyToValue(90 * time.Minute)
	if d.String() != "1h30m0s" {
		t.Fatalf("duration string %q", d.String())
	}
}

func TestLoadZoneVariants(t *testing.T) {
	if loadZone("UTC") != time.UTC || loadZone("Z") != time.UTC {
		t.Fatal("UTC aliases")
	}
	if _, off := time.Now().In(loadZone("+05:30")).Zone(); off != 5*3600+1800 {
		t.Fatalf("offset %d", off)
	}
	if _, off := time.Now().In(loadZone("-08:00")).Zone(); off != -8*3600 {
		t.Fatalf("offset %d", off)
	}
	if loadZone("Asia/Tokyo").String() != "Asia/Tokyo" {
		t.Fatal("iana")
	}
}
