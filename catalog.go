package pantech

import (
	"context"
	"net/url"
)

// CatalogService is what you can buy and what it costs: regions, plans, images, disk offerings, database engines, Kubernetes versions and price estimates.
type CatalogService struct{ c *Client }

// ListRegions lists regions: GET /regions.
// Scope: read.
// It follows next_cursor until the list ends, so the slice holds every item.
func (s *CatalogService) ListRegions(ctx context.Context, opts ...RequestOption) ([]Region, error) {
	return listAll[Region](ctx, s.c, "/regions", nil, opts...)
}

// ListPlans lists plans: GET /plans.
// Scope: read.
// It follows next_cursor until the list ends, so the slice holds every item.
func (s *CatalogService) ListPlans(ctx context.Context, params *ListPlansParams, opts ...RequestOption) ([]Plan, error) {
	return listAll[Plan](ctx, s.c, "/plans", params.values(), opts...)
}

// ListImages lists images: GET /images, the catalogue and, where custom
// images are enabled, your custom images.
// Scope: read.
// It follows next_cursor until the list ends, so the slice holds every item.
//
// Deprecated: use Images.List, which can filter by visibility.
func (s *CatalogService) ListImages(ctx context.Context, opts ...RequestOption) ([]Image, error) {
	return listAll[Image](ctx, s.c, "/images", nil, opts...)
}

// ListDiskOfferings lists disk offerings with their hourly and monthly
// prices, in the organization's currency: GET /disk-offerings.
// Scope: read.
// It follows next_cursor until the list ends, so the slice holds every item.
// Use ListDiskOfferingsWithParams to price them in another currency.
func (s *CatalogService) ListDiskOfferings(ctx context.Context, opts ...RequestOption) ([]DiskOffering, error) {
	return s.ListDiskOfferingsWithParams(ctx, nil, opts...)
}

// ListDiskOfferingsWithParams lists disk offerings like ListDiskOfferings,
// with query parameters: GET /disk-offerings. params may be nil; Currency
// prices them in `NGN` or `USD` instead of the organization's currency.
// Scope: read.
// It follows next_cursor until the list ends, so the slice holds every item.
func (s *CatalogService) ListDiskOfferingsWithParams(ctx context.Context, params *ListDiskOfferingsParams, opts ...RequestOption) ([]DiskOffering, error) {
	return listAll[DiskOffering](ctx, s.c, "/disk-offerings", params.values(), opts...)
}

// QuoteDiskOffering prices a volume: GET /disk-offerings/{slug}/quote.
// Scope: read.
func (s *CatalogService) QuoteDiskOffering(ctx context.Context, slug string, params *DiskOfferingQuoteParams, opts ...RequestOption) (*DiskOfferingQuote, error) {
	var out DiskOfferingQuote
	if err := s.c.Do(ctx, "GET", "/disk-offerings/"+url.PathEscape(slug)+"/quote", params.values(), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListDatabaseEngines lists database engines: GET /database-engines.
// Scope: read.
// It follows next_cursor until the list ends, so the slice holds every item.
func (s *CatalogService) ListDatabaseEngines(ctx context.Context, opts ...RequestOption) ([]DatabaseEngine, error) {
	return listAll[DatabaseEngine](ctx, s.c, "/database-engines", nil, opts...)
}

// ListKubernetesVersions lists Kubernetes versions: GET /kubernetes-versions.
// Scope: read.
func (s *CatalogService) ListKubernetesVersions(ctx context.Context, params *ListKubernetesVersionsParams, opts ...RequestOption) (*KubernetesVersionList, error) {
	var out KubernetesVersionList
	if err := s.c.Do(ctx, "GET", "/kubernetes-versions", params.values(), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// EstimatePrice estimates a monthly bill: POST /pricing/estimate. It prices
// instances, extra storage, VPC networks, snapshots, object storage,
// databases, load balancers, public IPs, DNS zones, Kubernetes clusters and
// functions in one call, and with IncludeVAT adds VAT and the total. It
// creates nothing. Lines that cannot be priced are listed in UnpricedLines
// rather than failing the whole estimate.
// Scope: read.
func (s *CatalogService) EstimatePrice(ctx context.Context, req PricingEstimateRequest, opts ...RequestOption) (*PricingEstimate, error) {
	var out PricingEstimate
	if err := s.c.Do(ctx, "POST", "/pricing/estimate", nil, &req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetRateCard gets every public price: GET /pricing/rate-card. Meters with
// their unit prices, every plan's monthly server and Kubernetes node price,
// and the fixed amounts (appliance load balancer, object storage monthly
// minimum, free DNS zones, VAT rate), in each currency. Prices are before
// VAT. Use EstimatePrice for the total of a planned set of resources.
// Scope: read.
func (s *CatalogService) GetRateCard(ctx context.Context, opts ...RequestOption) (*RateCard, error) {
	var out RateCard
	if err := s.c.Do(ctx, "GET", "/pricing/rate-card", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}
