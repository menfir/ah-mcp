package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	appie "github.com/gwillem/appie-go"
)

// maxBonusPages caps the bonus search scan (AH BE lists ~16 pages of 100).
const maxBonusPages = 40

// bonusSearchItem is the subset of a bonus-filtered search result we need.
// appie-go's search mapping drops bonusSegmentId, so we decode it ourselves.
type bonusSearchItem struct {
	WebshopID        int           `json:"webshopId"`
	Title            string        `json:"title"`
	SalesUnitSize    string        `json:"salesUnitSize"`
	PriceBeforeBonus float64       `json:"priceBeforeBonus"`
	CurrentPrice     float64       `json:"currentPrice"`
	BonusMechanism   string        `json:"bonusMechanism"`
	BonusSegmentID   int           `json:"bonusSegmentId"`
	Images           []appie.Image `json:"images"`
}

// bonusGroupFromSearch returns the products of a bonus group by scanning the
// bonus-filtered product search. Used when AH's group query returns nothing,
// which is always the case on ah.be.
func bonusGroupFromSearch(ctx context.Context, c *appie.Client, segmentID string) ([]appie.Product, error) {
	items, err := allBonusSearchItems(ctx, c)
	if err != nil {
		return nil, err
	}
	var out []appie.Product
	for _, it := range items {
		if strconv.Itoa(it.BonusSegmentID) == segmentID {
			out = append(out, it.toProduct())
		}
	}
	return out, nil
}

// allBonusSearchItems scans every page of the bonus search, cached for CacheTTLProduct.
func allBonusSearchItems(ctx context.Context, c *appie.Client) ([]bonusSearchItem, error) {
	const key = "bonus_search_all"
	var items []bonusSearchItem
	if data, ok := GlobalCache.Get(key); ok {
		if err := json.Unmarshal(data, &items); err != nil {
			return nil, fmt.Errorf("decode cached bonus search: %w", err)
		}
		return items, nil
	}
	for page, pages := 0, 1; page < pages; page++ {
		var res struct {
			Page     struct{ TotalPages int } `json:"page"`
			Products []bonusSearchItem        `json:"products"`
		}
		q := url.Values{"query": {""}, "page": {strconv.Itoa(page)}, "size": {"100"}, "sortOn": {"RELEVANCE"}, "filters": {"bonus=Bonus"}}
		if err := c.DoRequest(ctx, http.MethodGet, "/mobile-services/product/search/v2?"+q.Encode(), nil, &res); err != nil {
			return nil, fmt.Errorf("bonus search page %d: %w", page, err)
		}
		if pages = res.Page.TotalPages; pages > maxBonusPages {
			return nil, fmt.Errorf("bonus search has %d pages, more than the %d we scan", pages, maxBonusPages)
		}
		items = append(items, res.Products...)
	}
	if data, err := json.Marshal(items); err == nil {
		GlobalCache.Set(key, data, CacheTTLProduct)
	}
	return items, nil
}

func (it bonusSearchItem) toProduct() appie.Product {
	now := it.CurrentPrice
	if now == 0 {
		now = it.PriceBeforeBonus
	}
	return appie.Product{
		ID: it.WebshopID, Title: it.Title, UnitSize: it.SalesUnitSize, Images: it.Images,
		IsBonus: true, BonusMechanism: it.BonusMechanism,
		Price: appie.Price{Now: now, Was: it.PriceBeforeBonus},
	}
}
