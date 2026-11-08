package data

import (
	"context"
	"strings"

	"github.com/PuerkitoBio/goquery"

	"github.com/moebiusmania/atmmi-info-ui/internal/atm"
	"github.com/moebiusmania/atmmi-info-ui/internal/jsutil"
)

const (
	newsSelector    = "#slwp_ctl00_PlaceHolderMain_SummaryLinkFieldControl2_SummaryLinkFieldControl2 > tbody > tr td div.item > div.link-item > a"
	trafficSelector = "#cbqwp_ctl00_SPWebPartManager1_g_c8e995f5_72a5_4f90_88dd_ae34a9352dfa div.news-item a"
)

// homepage holds the sections scraped from the ATM homepage, which is fetched and parsed once
// for all of them.
type homepage struct {
	Statuses      Result[[]ScrapedLineStatus]
	Traffic, News Result[[]News]
}

var atmHome = newCache(transitTTL, func(ctx context.Context) (homepage, error) {
	page, err := atm.GetPage(ctx)
	if err != nil {
		return homepage{}, err
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(page))
	if err != nil {
		return homepage{}, err
	}
	var h homepage
	h.Statuses.Value, h.Statuses.Err = parseStatuses(doc), nil
	h.Traffic.Value, h.Traffic.Err = scrapeLinks(doc, trafficSelector)
	h.News.Value, h.News.Err = scrapeLinks(doc, newsSelector)
	return h, nil
})

// GetAtmNews scrapes the "ATM informa" news from the ATM homepage.
func GetAtmNews(ctx context.Context) ([]News, error) {
	h, err := atmHome.get(ctx)
	if err != nil {
		return nil, err
	}
	return h.News.Value, h.News.Err
}

// GetTrafficNews scrapes the planned service changes from the ATM homepage.
func GetTrafficNews(ctx context.Context) ([]News, error) {
	h, err := atmHome.get(ctx)
	if err != nil {
		return nil, err
	}
	return h.Traffic.Value, h.Traffic.Err
}

// GetV1Statuses scrapes the metro lines status from the ATM homepage.
func GetV1Statuses(ctx context.Context) ([]ScrapedLineStatus, error) {
	h, err := atmHome.get(ctx)
	if err != nil {
		return nil, err
	}
	return h.Statuses.Value, h.Statuses.Err
}

func parseStatuses(doc *goquery.Document) []ScrapedLineStatus {
	items := []ScrapedLineStatus{}
	for _, row := range GetRows(doc) {
		status := GetContent(row, ".StatusLinee_StatoScritta")
		items = append(items, ScrapedLineStatus{Line: GetLine(row, "img"), Text: status, Status: status})
	}
	return items
}

// scrapeLinks parses the links matching selector, resolving relative URLs.
func scrapeLinks(doc *goquery.Document, selector string) ([]News, error) {
	items := parseLinks(doc, selector)
	// Some links on the ATM homepage are relative (e.g. "/it/AtmNews/...").
	for i := range items {
		var err error
		if items[i].URL, err = jsutil.ResolveURL(items[i].URL, atm.Website); err != nil {
			return nil, err
		}
	}
	return items, nil
}
