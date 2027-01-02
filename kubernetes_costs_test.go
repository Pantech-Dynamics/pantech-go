package pantech

import (
	"context"
	"testing"
)

const costStatusJSON = `{"state":"collecting","enabled":true,"usage_available":true,"last_sample_at":"2027-01-02T10:00:00Z"}`

const clusterCostsJSON = `{"cluster_id":"k8s_1","currency":"NGN","from":"2026-12-03","to":"2027-01-03","group_by":"workload",
"status":` + costStatusJSON + `,"priced":true,"total_minor":1000000,"allocated_minor":600000,"idle_minor":300000,"shared_minor":100000,
"items":[{"namespace":"shop","workload":"api","kind":"Deployment","cost_minor":600000,"cpu_cost_minor":400000,"memory_cost_minor":200000,
"cpu_request_core_hours":120.5,"cpu_used_core_hours":40.25,"memory_request_gib_hours":300,"memory_used_gib_hours":150.5,"restarts":2,"oom_kills":1}],
"daily":[{"date":"2027-01-02","total_minor":32000,"allocated_minor":20000,"idle_minor":9000,"shared_minor":3000}],
"forecast":{"month":"2027-01","month_to_date_minor":64000,"projected_month_minor":992000,"basis_days":7},
"coverage":{"observed_node_hours":744.5}}`

const unpricedCostsJSON = `{"cluster_id":"k8s_1","currency":null,"from":"2026-12-03","to":"2027-01-03","group_by":"namespace",
"status":{"state":"waiting","enabled":true,"usage_available":false,"last_sample_at":null},"priced":false,
"total_minor":null,"allocated_minor":null,"idle_minor":null,"shared_minor":null,
"items":[{"namespace":null,"workload":null,"kind":null,"cost_minor":null,"cpu_cost_minor":null,"memory_cost_minor":null,
"cpu_request_core_hours":1,"cpu_used_core_hours":0,"memory_request_gib_hours":2,"memory_used_gib_hours":0,"restarts":0,"oom_kills":0}],
"daily":[],"forecast":null,"coverage":{"observed_node_hours":0}}`

const costAdviceJSON = `{"cluster_id":"k8s_1","status":` + costStatusJSON + `,"currency":"USD",
"workloads":[{"namespace":"shop","workload":"api","kind":"Deployment","container":"app","resource":"memory","unit":"bytes",
"current_request":1073741824,"recommended_request":536870912,"limit":0,"change_percent":-50,"action":"decrease",
"reason":"It used at most 310 MiB over the week.","monthly_saving_minor":450},
{"namespace":"shop","workload":"worker","kind":"Deployment","container":"app","resource":"cpu","unit":"cores",
"current_request":0.1,"recommended_request":null,"limit":1,"change_percent":null,"action":"keep","reason":"Not enough data.","monthly_saving_minor":null}],
"node_pools":[{"pool_id":null,"name":"default","workers":3,"verdict":"too_big","reason":"Under 35% of both.",
"cpu_allocated_percent":20.5,"memory_allocated_percent":30,"suggested_workers":2},
{"pool_id":"k8spool_1","name":"gpu","workers":1,"verdict":"not_enough_data","reason":"Under three days of figures.",
"cpu_allocated_percent":null,"memory_allocated_percent":null,"suggested_workers":null}]}`

func TestKubernetesCosts(t *testing.T) {
	rec := newRecorder(t, ok(clusterCostsJSON), ok(unpricedCostsJSON))
	c := newTestClientAt(t, rec.srv.URL)
	ctx := context.Background()
	costs, err := c.Kubernetes.GetCosts(ctx, "k8s_1", &KubernetesCostsParams{From: "2026-12-03", To: "2027-01-03", GroupBy: "workload"})
	if err != nil {
		t.Fatal(err)
	}
	if *costs.Currency != "NGN" || !costs.Priced || *costs.TotalMinor != 1000000 ||
		*costs.AllocatedMinor+*costs.IdleMinor+*costs.SharedMinor != *costs.TotalMinor || costs.Status.State != KubernetesCostStateCollecting ||
		costs.Status.LastSampleAt == nil || costs.Forecast.ProjectedMonthMinor != 992000 || costs.Forecast.BasisDays != 7 ||
		costs.Coverage.ObservedNodeHours != 744.5 || costs.Daily[0].Date != "2027-01-02" {
		t.Fatalf("costs %+v", costs)
	}
	it := costs.Items[0]
	if *it.Workload != "api" || *it.Kind != "Deployment" || *it.CPUCostMinor != 400000 || it.CPUUsedCoreHours != 40.25 || it.OOMKills != 1 {
		t.Fatalf("item %+v", it)
	}
	r := rec.request(0)
	if r.URL.Path != "/public/v1/kubernetes-clusters/k8s_1/costs" || r.URL.Query().Get("from") != "2026-12-03" ||
		r.URL.Query().Get("to") != "2027-01-03" || r.URL.Query().Get("group_by") != "workload" {
		t.Fatalf("costs sent %s?%s", r.URL.Path, r.URL.RawQuery)
	}

	// Unpriced: every amount is nil, usage is still given.
	costs, err = c.Kubernetes.GetCosts(ctx, "k8s_1", nil)
	if err != nil || costs.Priced || costs.Currency != nil || costs.TotalMinor != nil || costs.Forecast != nil ||
		costs.Items[0].CostMinor != nil || costs.Items[0].Namespace != nil || costs.Items[0].MemoryRequestGiBHours != 2 ||
		costs.Status.LastSampleAt != nil || rec.request(1).URL.RawQuery != "" {
		t.Fatalf("unpriced %+v err %v", costs, err)
	}
}

func TestKubernetesCostRecommendations(t *testing.T) {
	rec := newRecorder(t, ok(costAdviceJSON))
	c := newTestClientAt(t, rec.srv.URL)
	adv, err := c.Kubernetes.GetCostRecommendations(context.Background(), "k8s_1")
	if err != nil || rec.request(0).URL.Path != "/public/v1/kubernetes-clusters/k8s_1/cost-recommendations" {
		t.Fatalf("err %v", err)
	}
	w := adv.Workloads[0]
	if *adv.Currency != "USD" || w.Unit != "bytes" || w.CurrentRequest != 1073741824 || *w.RecommendedRequest != 536870912 ||
		*w.ChangePercent != -50 || w.Action != "decrease" || *w.MonthlySavingMinor != 450 {
		t.Fatalf("workload %+v", w)
	}
	if k := adv.Workloads[1]; k.RecommendedRequest != nil || k.ChangePercent != nil || k.MonthlySavingMinor != nil || k.CurrentRequest != 0.1 {
		t.Fatalf("keep %+v", k)
	}
	p := adv.NodePools[0]
	if p.PoolID != nil || p.Verdict != KubernetesNodePoolTooBig || *p.SuggestedWorkers != 2 || *p.CPUAllocatedPercent != 20.5 {
		t.Fatalf("pool %+v", p)
	}
	if q := adv.NodePools[1]; *q.PoolID != "k8spool_1" || q.SuggestedWorkers != nil || q.CPUAllocatedPercent != nil {
		t.Fatalf("pool %+v", q)
	}
}

func TestKubernetesCostInsights(t *testing.T) {
	off := `{"cluster_id":"k8s_1","enabled":false,"status":{"state":"off","enabled":false,"usage_available":false,"last_sample_at":null}}`
	rec := newRecorder(t, ok(`{"cluster_id":"k8s_1","enabled":true,"status":`+costStatusJSON+`}`), ok(off),
		status(400, `{"title":"Invalid window","code":"INVALID_COST_WINDOW"}`),
		status(503, `{"title":"Cost insights unavailable","code":"KUBERNETES_COSTS_UNAVAILABLE"}`),
		status(503, `{"title":"Cost insights unavailable","code":"KUBERNETES_COSTS_UNAVAILABLE"}`),
		status(503, `{"title":"Cost insights unavailable","code":"KUBERNETES_COSTS_UNAVAILABLE"}`),
		status(503, `{"title":"Cost insights unavailable","code":"KUBERNETES_COSTS_UNAVAILABLE"}`))
	c := newTestClientAt(t, rec.srv.URL)
	ctx := context.Background()
	in, err := c.Kubernetes.GetCostInsights(ctx, "k8s_1")
	if err != nil || !in.Enabled || in.Status.State != KubernetesCostStateCollecting ||
		rec.request(0).URL.Path != "/public/v1/kubernetes-clusters/k8s_1/cost-insights" {
		t.Fatalf("get %+v err %v", in, err)
	}
	in, err = c.Kubernetes.SetCostInsights(ctx, "k8s_1", SetKubernetesCostInsightsRequest{Enabled: false})
	if err != nil || in.Enabled || in.Status.State != KubernetesCostStateOff {
		t.Fatalf("set %+v err %v", in, err)
	}
	// false is sent, not left out.
	if r := rec.request(1); r.Method != "PUT" || rec.bodies[1] != `{"enabled":false}` || r.Header.Get("Idempotency-Key") == "" {
		t.Fatalf("set sent %s %s", r.Method, rec.bodies[1])
	}
	if _, err := c.Kubernetes.GetCosts(ctx, "k8s_1", &KubernetesCostsParams{From: "2027-01-05", To: "2027-01-01"}); !IsCode(err, CodeInvalidCostWindow) {
		t.Fatalf("window: %v", err)
	}
	if _, err := c.Kubernetes.GetCostRecommendations(ctx, "k8s_1"); !IsCode(err, CodeKubernetesCostsUnavailable) {
		t.Fatalf("503: %v", err)
	}
}
