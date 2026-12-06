package pantech

import (
	"context"
	"testing"
)

func TestResourceMapGet(t *testing.T) {
	rec := newRecorder(t, ok(`{"nodes":[
{"id":"vm_1","kind":"instance","name":"web-1","status":"running","zone":"lagos-1","monthly_cost":{"amount_minor":412345,"currency":"NGN"}},
{"id":"vm_2","kind":"instance","name":"db-1","status":"running","zone":"lagos-1","monthly_cost":null},
{"id":"vol_1","kind":"volume","name":"data","status":"attached","zone":"lagos-1","monthly_cost":{"amount_minor":50000,"currency":"NGN"}},
{"id":"bkt_1","kind":"bucket","name":"assets","status":"active","zone":null,"monthly_cost":null}],
"edges":[
{"from":"vol_1","to":"vm_1","kind":"attached_to","how_known":"configured","bytes_from_to":null,"bytes_to_from":null},
{"from":"vm_1","to":"vm_2","kind":"traffic","how_known":"measured","bytes_from_to":1048576,"bytes_to_from":2048}],
"partial":["function","traffic"]}`))
	c := newTestClientAt(t, rec.srv.URL)
	m, err := c.ResourceMap.Get(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if r := rec.request(0); r.Method != "GET" || r.URL.Path != "/public/v1/resource-map" || r.URL.RawQuery != "" {
		t.Fatalf("sent %s %s?%s", r.Method, r.URL.Path, r.URL.RawQuery)
	}
	if len(m.Nodes) != 4 || m.Nodes[0].Kind != ResourceMapInstance || m.Nodes[0].Zone == nil || *m.Nodes[0].Zone != "lagos-1" {
		t.Fatalf("nodes %+v", m.Nodes)
	}
	if mc := m.Nodes[0].MonthlyCost; mc == nil || *mc != (Money{412345, "NGN"}) {
		t.Fatalf("cost %+v", m.Nodes[0].MonthlyCost)
	}
	if m.Nodes[1].MonthlyCost != nil || m.Nodes[3].Kind != ResourceMapBucket || m.Nodes[3].Zone != nil {
		t.Fatalf("nullable fields %+v %+v", m.Nodes[1], m.Nodes[3])
	}
	if e := m.Edges[0]; e.Kind != ResourceMapAttachedTo || e.HowKnown != ResourceMapConfigured || e.BytesFromTo != nil || e.BytesToFrom != nil {
		t.Fatalf("configured edge %+v", e)
	}
	if e := m.Edges[1]; e.Kind != ResourceMapTraffic || e.HowKnown != ResourceMapMeasured || *e.BytesFromTo != 1048576 || *e.BytesToFrom != 2048 {
		t.Fatalf("measured edge %+v", e)
	}
	if len(m.Partial) != 2 || m.Partial[0] != ResourceMapFunction || m.Partial[1] != ResourceMapPartialTraffic {
		t.Fatalf("partial %v", m.Partial)
	}
}

func TestResourceMapGetComplete(t *testing.T) {
	rec := newRecorder(t, ok(`{"nodes":[],"edges":[],"partial":[]}`))
	m, err := newTestClientAt(t, rec.srv.URL).ResourceMap.Get(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if m.Nodes == nil || m.Edges == nil || m.Partial == nil || len(m.Partial) != 0 {
		t.Fatalf("map %+v", m)
	}
}

func TestResourceMapGetError(t *testing.T) {
	rec := newRecorder(t, status(403, `{"type":"about:blank","title":"Access denied","status":403,"code":"ACCESS_DENIED","detail":"instances:Read is not allowed."}`))
	_, err := newTestClientAt(t, rec.srv.URL).ResourceMap.Get(context.Background())
	if !IsCode(err, CodeAccessDenied) {
		t.Fatalf("err %v", err)
	}
}
