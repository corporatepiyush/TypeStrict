package rt

import (
	"math"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestRT1_JSONWhitespace(t *testing.T) {
	if r := BoolSchema.Decode(Untrusted{[]byte(" true ")}); r.IsErr || !r.Value {
		t.Fatalf("BoolSchema whitespace failed: %+v", r)
	}
	if r := TextSchema.Decode(Untrusted{[]byte(" \"hi\"\n ")}); r.IsErr || r.Value != "hi" {
		t.Fatalf("TextSchema whitespace failed: %+v", r)
	}
	if r := IntSchema.Decode(Untrusted{[]byte(" 42\r\n")}); r.IsErr || r.Value != 42 {
		t.Fatalf("IntSchema whitespace failed: %+v", r)
	}
}

func TestRT2_DeepJSONErrorLinear(t *testing.T) {
	// Nested schema List[List[...Int]]: 40 levels of nesting would be 2^40 under O(2^D) re-parse,
	// but O(D) bottom-up path propagation finishes in sub-millisecond time.
	var rec Schema[any]
	later := Later(&rec)
	rec = OneOfSchema(
		Alt('0', IntSchema),
		Alt('[', ListSchema(later)),
	)
	payload := strings.Repeat("[", 40) + `"bad"` + strings.Repeat("]", 40)
	start := time.Now()
	r := rec.Decode(Untrusted{[]byte(payload)})
	if !r.IsErr {
		t.Fatalf("expected decode error")
	}
	if time.Since(start) > time.Second {
		t.Fatalf("deep JSON decode took too long: %v", time.Since(start))
	}
}

func TestRT3_StructuralListEquality(t *testing.T) {
	eq := Derive[Option[List[Int]]]().Equals
	a := Range(0, 9).Append(9)
	b := ListOf[Int](0, 1, 2, 3, 4, 5, 6, 7, 8, 9)
	if !eq(Some(a), Some(b)) {
		t.Fatalf("expected identical lists with different List.end pointers to be equal")
	}
	_ = a.Append(10) // mutates a.end atomically
	if !eq(Some(a), Some(b)) {
		t.Fatalf("expected list equality to ignore shared append counter changes")
	}
}

func TestRT4_TaskTrapPropagatesToCaller(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Fatalf("expected trap from Both child to propagate via panic")
		}
		if !strings.Contains(r.(string), "boom") {
			t.Fatalf("unexpected panic: %v", r)
		}
	}()
	_, _ = Both(
		func(Env) (Int, any) { Trap("boom"); return 0, nil },
		Pure(Int(1)),
		func(a, b Int) Int { return a + b },
	)(nil)
}

func TestRT5_SeenRedactsSecrets(t *testing.T) {
	type box struct {
		Tok Secret[string]
	}
	got := seen(reflect.ValueOf(box{Tok: NewSecret("TOP_SECRET_123")}), 0)
	if strings.Contains(got, "TOP_SECRET_123") {
		t.Fatalf("seen leaked secret plaintext: %s", got)
	}
	if !strings.Contains(got, "[secret]") {
		t.Fatalf("expected [secret] placeholder, got: %s", got)
	}
}

func TestRT6_SecretBytesMatches(t *testing.T) {
	s := NewSecret(Utf8("hunter2"))
	if !s.Matches(Utf8("hunter2")) {
		t.Fatalf("expected Secret[Bytes].Matches to return true on equal bytes")
	}
	if s.Matches(Utf8("wrong")) {
		t.Fatalf("expected Secret[Bytes].Matches to return false on unequal bytes")
	}
}

func TestRT7_DictChangeOwnedSnapshotIsolation(t *testing.T) {
	d0 := NewDict[Int, Int](IntOrd)
	for i := Int(1); i <= 40; i++ {
		d0.Put(i, i*10)
	}
	var snap Dict[Int, Int]
	d1 := d0.ChangeOwned(1, func(old Option[Int]) Int {
		snap = d0.Set(40, 4000)
		return 999
	})
	if got := snap.Get(1); !got.Some || got.Value != 10 {
		t.Fatalf("ChangeOwned corrupted snapshot taken inside callback: snap.Get(1) = %+v", got)
	}
	if got := d1.Get(1); !got.Some || got.Value != 999 {
		t.Fatalf("expected d1.Get(1) == 999, got %+v", got)
	}
}

func TestRT8_TagOfBuiltinsAndRecords(t *testing.T) {
	if got := TagOf(Unit{}); got != "unit" {
		t.Fatalf("TagOf(Unit) = %q", got)
	}
	if got := TagOf(Some(Int(1))); got != "some" {
		t.Fatalf("TagOf(Some) = %q", got)
	}
	if got := TagOf(None[Int]()); got != "none" {
		t.Fatalf("TagOf(None) = %q", got)
	}
	if got := TagOf(Ok(Int(1))); got != "ok" {
		t.Fatalf("TagOf(Ok) = %q", got)
	}
	if got := TagOf(Err[Int]("e")); got != "err" {
		t.Fatalf("TagOf(Err) = %q", got)
	}
	type plain struct{ Tag string }
	if got := TagOf(plain{Tag: "custom"}); got != "custom" {
		t.Fatalf("TagOf(plain) = %q", got)
	}
}

func TestRT10_TimeInvariants(t *testing.T) {
	assertTraps := func(name string, fn func()) {
		t.Helper()
		defer func() {
			if recover() == nil {
				t.Fatalf("%s: expected trap", name)
			}
		}()
		fn()
	}
	tokyo := ZoneNamed("Asia/Tokyo").Value
	assertTraps("year -1 UTC", func() {
		DateOf(0, 1, 1).Value.StartIn(tokyo)
	})
	assertTraps("year 10000 DateTime.Date", func() {
		ParseInstant("9999-12-31T23:00:00Z").Value.At(tokyo).Date()
	})
	assertTraps("Since overflow", func() {
		a := ParseInstant("0001-01-01T00:00:00Z").Value
		b := ParseInstant("2000-01-01T00:00:00Z").Value
		_ = a.Since(b)
	})
	assertTraps("Minus(MinInt64)", func() {
		a := ParseInstant("2000-01-01T00:00:00Z").Value
		_ = a.Minus(Duration{math.MinInt64})
	})
}

func TestRT12_HistogramSubnormal(t *testing.T) {
	h := Histogram(ListOf(0.0, math.SmallestNonzeroFloat64/2), 0, math.SmallestNonzeroFloat64, 10)
	if h.Len() != 10 {
		t.Fatalf("unexpected histogram len: %d", h.Len())
	}
}

func TestRT20_RoutesAndSpan(t *testing.T) {
	r := NewRoute("GET", "/files/:name", func(p []string, req Request) IO[Response] {
		return Pure(Response{Status: 200, Body: p[0]})
	})
	if _, ok := r.match("GET", []string{"", "files", ".."}); ok {
		t.Fatalf("expected .. segment to be rejected")
	}
	if got := span(-100); got != 0 {
		t.Fatalf("expected negative span to clamp to 0, got %v", got)
	}
}

func TestRT21_Base64AndShow(t *testing.T) {
	if FromBase64("YWJj\n").Some {
		t.Fatalf("expected embedded newline in base64 to be rejected")
	}
	if !FromBase64("YWJj").Some {
		t.Fatalf("expected valid base64 to decode")
	}
	inst := ParseInstant("2025-01-02T03:04:05Z").Value
	if got := Shown(inst); got != "2025-01-02T03:04:05Z" {
		t.Fatalf("Shown(Instant) = %q", got)
	}
	if got := Shown(Unit{}); got != "unit" {
		t.Fatalf("Shown(Unit) = %q", got)
	}
}

func TestRT22_PushClearsEnd(t *testing.T) {
	l := Range(0, 10).Append(10)
	if l.end == nil {
		t.Fatalf("expected non-nil end after growing list")
	}
	l.Push(11)
	if l.end != nil {
		t.Fatalf("expected Push to clear stale end pointer")
	}
}
