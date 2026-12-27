package pantech

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestValkeyEvictionPolicyAndConnectionURI(t *testing.T) {
	rec := newRecorder(t,
		status(202, `{"database_id":"db_1"}`),
		ok(`{"id":"db_1","engine":"valkey","port":6379,"eviction_policy":"allkeys-lru","connection_uri":"rediss://dbadmin@db-1.example.net:6379/0"}`),
		ok(`{"id":"db_1","engine":"valkey","eviction_policy":"volatile-ttl","connection_uri":"rediss://dbadmin@db-1.example.net:6379/0"}`),
		status(422, `{"title":"Invalid","code":"ENGINE_FEATURE_UNSUPPORTED","detail":"Valkey has no read replicas."}`),
		status(422, `{"title":"Invalid","code":"INVALID_DATABASE_EVICTION_POLICY","detail":"Use noeviction, allkeys-lru, volatile-lru, allkeys-lfu, volatile-lfu or volatile-ttl."}`),
		ok(`{"data":[{"engine":"valkey","display_name":"Valkey","port":6379,"eviction_policies":["noeviction","allkeys-lru"],"default_eviction_policy":"noeviction","versions":[],"storage":[]},
{"engine":"postgresql","display_name":"PostgreSQL","port":5432,"eviction_policies":[],"default_eviction_policy":null,"versions":[],"storage":[]}],"next_cursor":null}`),
	)
	c := newTestClientAt(t, rec.srv.URL)
	ctx := context.Background()
	if _, err := c.Databases.Create(ctx, CreateDatabaseRequest{Name: "cache", Engine: DatabaseEngineValkey, Version: "8", PlanSlug: "db-small",
		ZoneID: "af-abj-1", EvictionPolicy: Ptr(EvictionPolicyAllKeysLRU)}); err != nil {
		t.Fatal(err)
	}
	var sent map[string]any
	_ = json.Unmarshal([]byte(rec.bodies[0]), &sent)
	if sent["engine"] != "valkey" || sent["eviction_policy"] != "allkeys-lru" {
		t.Fatalf("body %s", rec.bodies[0])
	}
	db, err := c.Databases.Get(ctx, "db_1")
	if err != nil || *db.EvictionPolicy != EvictionPolicyAllKeysLRU || !strings.HasPrefix(*db.ConnectionURI, "rediss://dbadmin@") {
		t.Fatalf("db %+v err %v", db, err)
	}
	db, err = c.Databases.Update(ctx, "db_1", UpdateDatabaseRequest{EvictionPolicy: Ptr(EvictionPolicyVolatileTTL)})
	if err != nil || *db.EvictionPolicy != "volatile-ttl" || rec.bodies[2] != `{"eviction_policy":"volatile-ttl"}` {
		t.Fatalf("update %+v err %v body %s", db, err, rec.bodies[2])
	}
	if _, err := c.Databases.Update(ctx, "db_1", UpdateDatabaseRequest{PITREnabled: Ptr(true)}); !IsCode(err, CodeEngineFeatureUnsupported) {
		t.Fatalf("err %v", err)
	}
	if _, err := c.Databases.Update(ctx, "db_1", UpdateDatabaseRequest{EvictionPolicy: Ptr("random")}); !IsCode(err, CodeInvalidDatabaseEvictionPolicy) {
		t.Fatalf("err %v", err)
	}
	engines, err := c.Catalog.ListDatabaseEngines(ctx)
	if err != nil || len(engines[0].EvictionPolicies) != 2 || *engines[0].DefaultEvictionPolicy != EvictionPolicyNoEviction || engines[1].DefaultEvictionPolicy != nil {
		t.Fatalf("engines %+v err %v", engines, err)
	}
}

func TestRateCard(t *testing.T) {
	rec := newRecorder(t, ok(`{"nominal_month_hours":730,"vat_rate_basis_points":750,"prices_include_vat":false,
"meters":[{"meter":"snapshot_gb_hour","product":"block_storage","name":"Snapshots","kind":"charge","reference_quantity":1,"reference_unit":"GB-month",
"prices":[{"currency":"NGN","priced":true,"unit_price_micros":136986,"reference_amount_micros":100000000,"reference_amount_minor":10000},
{"currency":"USD","priced":false,"unit_price_micros":null,"reference_amount_micros":null,"reference_amount_minor":null}]}],
"plans":[{"slug":"individual","name":"Individual","vcpu":1,"memory_mb":1024,"disk_gb":25,"prices":[{"currency":"NGN",
"server":{"priced":true,"amount_minor":500000,"unpriced_reason":null},"server_without_public_address":{"priced":true,"amount_minor":450000,"unpriced_reason":null},
"kubernetes_node":{"priced":false,"amount_minor":null,"unpriced_reason":"not_priced"}}]}],
"appliance_load_balancer":[{"currency":"NGN","priced":true,"amount_minor":600000,"unpriced_reason":null}],"dns_free_zones":5,
"kubernetes_control_plane_minor":0,"object_storage_monthly_minimum":[{"currency":"USD","priced":true,"amount_minor":500,"unpriced_reason":null}]}`))
	c := newTestClientAt(t, rec.srv.URL)
	rc, err := c.Catalog.GetRateCard(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if rec.request(0).URL.Path != "/public/v1/pricing/rate-card" || rec.request(0).Method != "GET" {
		t.Fatalf("sent %s %s", rec.request(0).Method, rec.request(0).URL.Path)
	}
	m := rc.Meters[0]
	if rc.VATRateBasisPoints != 750 || rc.PricesIncludeVAT || *m.Prices[0].UnitPriceMicros != 136986 || m.Prices[1].Priced ||
		m.Prices[1].UnitPriceMicros != nil || *rc.Plans[0].Prices[0].Server.AmountMinor != 500000 ||
		*rc.Plans[0].Prices[0].KubernetesNode.UnpricedReason != "not_priced" || rc.ApplianceLoadBalancer[0].Currency != "NGN" ||
		*rc.ApplianceLoadBalancer[0].AmountMinor != 600000 || rc.DNSFreeZones != 5 || *rc.ObjectStorageMonthlyMinimum[0].AmountMinor != 500 {
		t.Fatalf("rate card %+v", rc)
	}
}

func TestEstimatePriceExtended(t *testing.T) {
	rec := newRecorder(t, ok(`{"currency":"NGN","nominal_month_hours":730,"machines":[],"pricing_complete":false,"priced_subtotal_minor":1000,
"object_storage":{"storage_gb":100,"egress_gb":10,"write_requests":1000,"read_requests":5000,"storage":{"priced":true,"amount_minor":100,"unpriced_reason":null},
"egress":{"priced":true,"amount_minor":100,"unpriced_reason":null},"writes":{"priced":true,"amount_minor":1,"unpriced_reason":null},
"reads":{"priced":true,"amount_minor":1,"unpriced_reason":null},"minimum_top_up":{"priced":true,"amount_minor":0,"unpriced_reason":null},
"total":{"priced":true,"amount_minor":202,"unpriced_reason":null}},
"databases":[{"plan_slug":"db-small","quantity":1,"running_hours":730,"storage_gb":25,"standby":true,"connection_pooler":false,"public_endpoint":false,
"servers":{"priced":true,"amount_minor":700,"unpriced_reason":null},"pooler":{"priced":true,"amount_minor":0,"unpriced_reason":null},
"endpoint_address":{"priced":true,"amount_minor":0,"unpriced_reason":null},"total":{"priced":true,"amount_minor":700,"unpriced_reason":null}}],
"load_balancers":[{"kind":"appliance","count":1,"total":{"priced":true,"amount_minor":98,"unpriced_reason":null}}],
"public_ips":{"count":2,"total":{"priced":true,"amount_minor":0,"unpriced_reason":null}},
"dns_zones":{"count":6,"free_zones":5,"billable_zones":1,"total":{"priced":true,"amount_minor":0,"unpriced_reason":null}},
"kubernetes_clusters":[{"node_plan_slug":"bad","node_count":3,"running_hours":730,"public_endpoint":true,"control_plane_minor":0,
"nodes":{"priced":false,"amount_minor":null,"unpriced_reason":"plan_not_found"},"endpoint_address":{"priced":true,"amount_minor":0,"unpriced_reason":null},
"total":{"priced":false,"amount_minor":null,"unpriced_reason":"plan_not_found"}}],
"functions":null,"unpriced_lines":[{"line":"kubernetes_clusters[0]","reason":"plan_not_found"}],
"vat":{"rate_basis_points":750,"amount_minor":75},"total_minor":1075}`),
		status(422, `{"title":"Invalid","code":"VALIDATION_FAILED","detail":"machines: select at least one line.","errors":[{"field":"machines","code":"NOTHING_TO_PRICE","message":"select at least one line"}]}`))
	c := newTestClientAt(t, rec.srv.URL)
	ctx := context.Background()
	est, err := c.Catalog.EstimatePrice(ctx, PricingEstimateRequest{
		Currency:           "NGN",
		ObjectStorage:      &PricingObjectStorageRequest{StorageGB: Ptr(100), EgressGB: Ptr(10), WriteRequests: Ptr(1000), ReadRequests: Ptr(5000)},
		Databases:          &[]PricingDatabaseRequest{{PlanSlug: "db-small", Quantity: 1, RunningHours: 730, Standby: Ptr(true)}},
		LoadBalancers:      &[]PricingLoadBalancerRequest{{Kind: "appliance", Count: 1}},
		PublicIPCount:      Ptr(2),
		DNSZoneCount:       Ptr(6),
		KubernetesClusters: &[]PricingKubernetesClusterRequest{{NodePlanSlug: "bad", NodeCount: 3, RunningHours: 730, PublicEndpoint: Ptr(true)}},
		IncludeVAT:         Ptr(true),
	})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"currency":"NGN","object_storage":{"storage_gb":100,"egress_gb":10,"write_requests":1000,"read_requests":5000},` +
		`"databases":[{"plan_slug":"db-small","quantity":1,"running_hours":730,"standby":true}],"load_balancers":[{"kind":"appliance","count":1}],` +
		`"public_ip_count":2,"dns_zone_count":6,"kubernetes_clusters":[{"node_plan_slug":"bad","node_count":3,"running_hours":730,"public_endpoint":true}],` +
		`"include_vat":true}`
	if rec.bodies[0] != want {
		t.Fatalf("body %s", rec.bodies[0])
	}
	if est.PricingComplete || *est.ObjectStorage.Total.AmountMinor != 202 || !est.Databases[0].Standby || est.LoadBalancers[0].Kind != "appliance" ||
		est.PublicIPs.Count != 2 || est.DNSZones.BillableZones != 1 || est.KubernetesClusters[0].Total.Priced || est.Functions != nil ||
		est.UnpricedLines[0].Line != "kubernetes_clusters[0]" || est.VAT.AmountMinor != 75 || *est.TotalMinor != 1075 {
		t.Fatalf("estimate %+v", est)
	}
	_, err = c.Catalog.EstimatePrice(ctx, PricingEstimateRequest{Currency: "NGN"})
	if e, ok := AsError(err); !ok || !e.HasField("machines", CodeNothingToPrice) {
		t.Fatalf("err %v", err)
	}
}

func TestDiskOfferingsCurrency(t *testing.T) {
	rec := newRecorder(t, ok(`{"data":[{"slug":"ssd","name":"SSD","size_gb":null,"custom_size":true,"storage_type":"shared","currency":"USD",
"hourly_price_minor":1,"monthly_price_minor":10,"price_per_gb_hour_micros":13699}],"next_cursor":null}`), ok(`{}`),
		status(422, `{"title":"Invalid","code":"UNSUPPORTED_CURRENCY","detail":"Use NGN or USD."}`))
	c := newTestClientAt(t, rec.srv.URL)
	ctx := context.Background()
	offs, err := c.Catalog.ListDiskOfferingsWithParams(ctx, &ListDiskOfferingsParams{Currency: "USD"})
	if err != nil || offs[0].MonthlyPriceMinor != 10 || offs[0].PricePerGBHourMicros != 13699 || rec.request(0).URL.Query().Get("currency") != "USD" {
		t.Fatalf("offerings %+v err %v", offs, err)
	}
	if _, err := c.Catalog.QuoteDiskOffering(ctx, "ssd", &DiskOfferingQuoteParams{SizeGB: 50, Currency: "NGN"}); err != nil {
		t.Fatal(err)
	}
	if q := rec.request(1).URL.Query(); q.Get("currency") != "NGN" || q.Get("size_gb") != "50" {
		t.Fatalf("quote query %q", rec.request(1).URL.RawQuery)
	}
	if _, err := c.Catalog.ListDiskOfferingsWithParams(ctx, &ListDiskOfferingsParams{Currency: "EUR"}); !IsCode(err, CodeUnsupportedCurrency) {
		t.Fatalf("err %v", err)
	}
}

// ListDiskOfferings keeps its v0.16 signature: no params, no currency query.
func TestDiskOfferingsBackwardsCompatible(t *testing.T) {
	rec := newRecorder(t, ok(`{"data":[{"slug":"ssd","name":"SSD","currency":"NGN","monthly_price_minor":2000}],"next_cursor":null}`))
	c := newTestClientAt(t, rec.srv.URL)
	var list func(context.Context, ...RequestOption) ([]DiskOffering, error) = c.Catalog.ListDiskOfferings
	offs, err := list(context.Background())
	if err != nil || len(offs) != 1 || offs[0].MonthlyPriceMinor != 2000 {
		t.Fatalf("offerings %+v err %v", offs, err)
	}
	if q := rec.request(0).URL.RawQuery; strings.Contains(q, "currency") {
		t.Fatalf("query %q", q)
	}
}

func TestIAMActionsDestructive(t *testing.T) {
	rec := newRecorder(t, ok(`{"data":[{"action":"tunnels:Delete","service":"tunnels","description":"Delete a tunnel","resource_types":["tunnel"],"read":false,"destructive":true},
{"action":"members:ReadSignIns","service":"members","description":"","resource_types":[],"read":true,"managers_only":true,"destructive":false}],"next_cursor":null}`))
	c := newTestClientAt(t, rec.srv.URL)
	acts, err := c.IAM.ListActions(context.Background())
	if err != nil || !acts[0].Destructive || acts[1].Destructive || !acts[1].ManagersOnly {
		t.Fatalf("actions %+v err %v", acts, err)
	}
}

// The API no longer requires an Idempotency-Key on DELETE; the SDK keeps
// sending one, and reuses it on a retry, so a retried delete is answered from
// the idempotency record instead of acting twice.
func TestDeleteStillSendsAReusedIdempotencyKey(t *testing.T) {
	rec := newRecorder(t, status(503, `{}`), status(204, ``))
	c := newTestClientAt(t, rec.srv.URL)
	if err := c.Tunnels.Delete(context.Background(), "tun_1"); err != nil {
		t.Fatal(err)
	}
	k0, k1 := rec.request(0).Header.Get("Idempotency-Key"), rec.request(1).Header.Get("Idempotency-Key")
	if rec.count() != 2 || k0 == "" || k0 != k1 {
		t.Fatalf("%d requests, keys %q %q", rec.count(), k0, k1)
	}
}
