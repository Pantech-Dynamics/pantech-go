package pantech

import (
	"context"
	"net/url"
)

// Kubernetes cost insights: what a cluster's nodes cost and how that splits
// between your workloads, idle capacity and the cluster itself, request
// recommendations, and the per-cluster collection setting. Figures come
// from a read-only cost add-on in the cluster every five minutes. Reading
// needs kubernetes:ReadCosts; the setting needs kubernetes:ManageInsights.
// The API never caches these answers.

func kubernetesClusterPath(clusterID string) string {
	return "/kubernetes-clusters/" + url.PathEscape(clusterID)
}

// GetCosts gets a cluster's cost breakdown over a window of days:
// GET /kubernetes-clusters/{cluster_id}/costs. AllocatedMinor + IdleMinor +
// SharedMinor = TotalMinor, the items add up to AllocatedMinor, and each day
// adds up too. Amounts are before VAT and nil when Priced is false; usage
// figures are still given. A window whose usage is too large answers 422
// KUBERNETES_COST_WINDOW_TOO_LARGE: ask for a shorter one.
// Scope: read.
func (s *KubernetesService) GetCosts(ctx context.Context, clusterID string, params *KubernetesCostsParams, opts ...RequestOption) (*KubernetesClusterCosts, error) {
	var out KubernetesClusterCosts
	if err := s.c.Do(ctx, "GET", kubernetesClusterPath(clusterID)+"/costs", params.values(), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetCostRecommendations gets a cluster's cost recommendations over the last
// week: GET /kubernetes-clusters/{cluster_id}/cost-recommendations. Each
// workload recommendation says to increase, decrease or keep a container's
// CPU request (cores) or memory request (bytes), and each node pool gets a
// verdict. Nothing is changed for you: apply a change in your manifests.
// Scope: read.
func (s *KubernetesService) GetCostRecommendations(ctx context.Context, clusterID string, opts ...RequestOption) (*KubernetesClusterCostRecommendations, error) {
	var out KubernetesClusterCostRecommendations
	if err := s.c.Do(ctx, "GET", kubernetesClusterPath(clusterID)+"/cost-recommendations", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetCostInsights gets whether a cluster's costs are collected, and how
// collection is going: GET /kubernetes-clusters/{cluster_id}/cost-insights.
// Collection is on for every cluster until you turn it off.
// Scope: read.
func (s *KubernetesService) GetCostInsights(ctx context.Context, clusterID string, opts ...RequestOption) (*KubernetesClusterCostInsights, error) {
	var out KubernetesClusterCostInsights
	if err := s.c.Do(ctx, "GET", kubernetesClusterPath(clusterID)+"/cost-insights", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// SetCostInsights turns a cluster's cost collection on or off:
// PUT /kubernetes-clusters/{cluster_id}/cost-insights. Off stops collecting
// and removes the cluster's read-only cost add-on within about five
// minutes; figures already collected are kept for 90 days. On installs the
// add-on again. Setting it to what it already is changes nothing.
// Scope: write.
func (s *KubernetesService) SetCostInsights(ctx context.Context, clusterID string, req SetKubernetesCostInsightsRequest, opts ...RequestOption) (*KubernetesClusterCostInsights, error) {
	var out KubernetesClusterCostInsights
	if err := s.c.Do(ctx, "PUT", kubernetesClusterPath(clusterID)+"/cost-insights", nil, &req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}
