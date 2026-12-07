package pantech

import (
	"context"
	"net/http"
	"testing"
)

const sizingTooBigBody = `{"instance_id":"vm_1","plan":{"id":"plan_4","name":"Business"},"monthly_price":{"amount_minor":3400000,"currency":"NGN"},
"month_to_date":{"amount_minor":412345,"currency":"NGN"},
"usage":{"window_days":7,"cpu_avg_percent":4.2,"cpu_p95_percent":11.8,"memory_avg_percent":18.5,"memory_p95_percent":22.4,"disk_used_percent":31},
"verdict":"too_big","reason":"It uses at most 12% of its CPU and 22% of its memory.",
"partner_recommendation":false,"suggestion":{"plan":{"id":"plan_2","name":"Starter"},"monthly_price":{"amount_minor":1700000,"currency":"NGN"},"monthly_difference":{"amount_minor":-1700000,"currency":"NGN"},"how":"new_instance"},
"source":"measured_in_vm","as_of":"2026-12-04T10:00:00Z"}`

func TestInstancesGetSizing(t *testing.T) {
	rec := newRecorder(t, ok(sizingTooBigBody))
	c := newTestClientAt(t, rec.srv.URL)
	s, err := c.Instances.GetSizing(context.Background(), "vm_1")
	if err != nil {
		t.Fatal(err)
	}
	if r := rec.request(0); r.Method != "GET" || r.URL.Path != "/public/v1/instances/vm_1/sizing" {
		t.Fatalf("sent %s %s", r.Method, r.URL.Path)
	}
	if s.InstanceID != "vm_1" || s.Plan.Name != "Business" || s.MonthlyPrice == nil || *s.MonthlyPrice != (InstanceInsightMoney{3400000, "NGN"}) || s.MonthToDate == nil || s.MonthToDate.AmountMinor != 412345 {
		t.Fatalf("cost %+v", s)
	}
	if u := s.Usage; u.WindowDays != 7 || *u.CPUP95Percent != 11.8 || *u.MemoryAvgPercent != 18.5 || *u.DiskUsedPercent != 31 {
		t.Fatalf("usage %+v", s.Usage)
	}
	if s.Verdict != InstanceSizeTooBig || s.Reason == "" || s.Source != InstanceMeasuredInVM || s.AsOf == nil || s.AsOf.Hour() != 10 {
		t.Fatalf("verdict %+v", s)
	}
	if g := s.Suggestion; g == nil || g.Plan.ID != "plan_2" || g.MonthlyPrice.AmountMinor != 1700000 || g.MonthlyDifference.AmountMinor != -1700000 || g.How != InstanceSizeByNewInstance {
		t.Fatalf("suggestion %+v", s.Suggestion)
	}
}

func TestInstancesGetSizingNotEnoughData(t *testing.T) {
	rec := newRecorder(t, ok(`{"instance_id":"vm_1","plan":{"id":"plan_2","name":"Starter"},"monthly_price":null,"month_to_date":null,
"usage":{"window_days":0,"cpu_avg_percent":null,"cpu_p95_percent":null,"memory_avg_percent":null,"memory_p95_percent":null,"disk_used_percent":null},
"verdict":"not_enough_data","reason":"It has run for less than a day.","suggestion":null,"source":"measured_by_platform","as_of":"2026-12-04T10:00:00Z"}`))
	c := newTestClientAt(t, rec.srv.URL)
	s, err := c.Instances.GetSizing(context.Background(), "vm_1")
	if err != nil {
		t.Fatal(err)
	}
	if s.Verdict != InstanceSizeNotEnoughData || s.Suggestion != nil || s.MonthlyPrice != nil || s.MonthToDate != nil || s.Usage.CPUAvgPercent != nil || s.Source != InstanceMeasuredByPlatform {
		t.Fatalf("sizing %+v", s)
	}
}

func TestInstancesGetActivity(t *testing.T) {
	rec := newRecorder(t, ok(`{"as_of":"2026-12-04T10:00:00Z","cpu_percent":93.4,"memory_percent":71,"disk_percent":null,"network_in_bps":1048576,"network_out_bps":2048,
"programs":[{"name":"postgres","cpu_percent":81.2,"memory_mb":912},{"name":"nginx","cpu_percent":3.1,"memory_mb":44}],"source":"measured_in_vm"}`))
	c := newTestClientAt(t, rec.srv.URL)
	a, err := c.Instances.GetActivity(context.Background(), "vm_1")
	if err != nil {
		t.Fatal(err)
	}
	if r := rec.request(0); r.Method != "GET" || r.URL.Path != "/public/v1/instances/vm_1/activity" {
		t.Fatalf("sent %s %s", r.Method, r.URL.Path)
	}
	if *a.CPUPercent != 93.4 || *a.MemoryPercent != 71 || a.DiskPercent != nil || *a.NetworkInBPS != 1048576 || *a.NetworkOutBPS != 2048 || a.AsOf == nil {
		t.Fatalf("activity %+v", a)
	}
	if len(a.Programs) != 2 || a.Programs[0].Name != "postgres" || a.Programs[0].CPUPercent != 81.2 || a.Programs[1].MemoryMB != 44 {
		t.Fatalf("programs %+v", a.Programs)
	}
}

func TestInstancesGetActivityNothingMeasured(t *testing.T) {
	rec := newRecorder(t, ok(`{"as_of":"2026-12-04T10:00:00Z","cpu_percent":null,"memory_percent":null,"disk_percent":null,"network_in_bps":null,"network_out_bps":null,"programs":[],"source":"measured_by_platform"}`))
	a, err := newTestClientAt(t, rec.srv.URL).Instances.GetActivity(context.Background(), "vm_1")
	if err != nil {
		t.Fatal(err)
	}
	if a.CPUPercent != nil || a.MemoryPercent != nil || a.DiskPercent != nil || a.NetworkInBPS != nil || a.NetworkOutBPS != nil || len(a.Programs) != 0 {
		t.Fatalf("activity %+v", a)
	}
}

func TestInstancesSizingAndActivityErrors(t *testing.T) {
	calls := map[string]func(*Client) error{
		"sizing":   func(c *Client) error { _, err := c.Instances.GetSizing(context.Background(), "vm_1"); return err },
		"activity": func(c *Client) error { _, err := c.Instances.GetActivity(context.Background(), "vm_1"); return err },
	}
	for name, call := range calls {
		for status, code := range map[int]string{401: "UNAUTHENTICATED", 403: "FORBIDDEN", 404: "RESOURCE_NOT_FOUND", 503: "SERVICE_UNAVAILABLE"} {
			rec := newRecorder(t, cannedResponse{status: status, header: map[string]string{"Content-Type": "application/problem+json"},
				body: `{"title":"` + http.StatusText(status) + `","code":"` + code + `"}`})
			if err := call(newTestClientAt(t, rec.srv.URL)); !IsCode(err, code) {
				t.Errorf("%s %d: err %v", name, status, err)
			}
			if retried := rec.count() > 1; retried != (status == 503) {
				t.Errorf("%s %d: %d requests", name, status, rec.count())
			}
		}
	}
}

func TestInstancesGetSizingIdle(t *testing.T) {
	rec := newRecorder(t, ok(`{"instance_id":"vm_1","plan":{"id":"plan_2","name":"Starter"},"monthly_price":{"amount_minor":1700000,"currency":"NGN"},"month_to_date":null,
"usage":{"window_days":7,"cpu_avg_percent":0.4,"cpu_p95_percent":1.1,"memory_avg_percent":9,"memory_p95_percent":10,"disk_used_percent":12},
"verdict":"idle","reason":"It has done almost nothing for a week.","partner_recommendation":true,"suggestion":null,"source":"measured_in_vm","as_of":"2026-12-04T10:00:00Z"}`))
	s, err := newTestClientAt(t, rec.srv.URL).Instances.GetSizing(context.Background(), "vm_1")
	if err != nil {
		t.Fatal(err)
	}
	if s.Verdict != InstanceSizeIdle || s.Suggestion != nil || !s.PartnerRecommendation {
		t.Fatalf("sizing %+v", s)
	}
}
