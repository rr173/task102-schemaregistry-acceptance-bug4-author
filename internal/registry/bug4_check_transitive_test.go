package registry

import "testing"

func TestCheckCompatHonorsTransitiveHistory(t *testing.T) {
	r, _ := newRegistry(t, false)
	r.Register("s", schemaJSON(`{"name":"id","type":"string","required":true}`))
	if err := r.SetConfig("s", "NONE"); err != nil { t.Fatal(err) }
	r.Register("s", schemaJSON(`{"name":"id","type":"integer","required":true}`))
	if err := r.SetConfig("s", "BACKWARD_TRANSITIVE"); err != nil { t.Fatal(err) }
	res, err := r.CheckCompat("s", schemaJSON(`{"name":"id","type":"integer","required":true},{"name":"extra","type":"string"}`))
	if err != nil { t.Fatal(err) }
	if res.Compatible || res.Violation == nil || res.Violation.Version != 1 { t.Fatalf("expected version 1 violation: %+v", res) }
}
