// Copyright 2026 calel33. Licensed under Apache-2.0. See LICENSE.
// PATCH: Added --specs flag support — fetches HTML page and regex-extracts
// property specs (price, beds, baths, sqft, acres, etc.) that the WordPress
// REST API does not expose as structured fields.

package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"terracore-pp-cli/internal/client"
)

// extractPropertySpecs scans HTML page content for property specification
// patterns rendered by the WP Residence theme. These values are NOT available
// in the WordPress REST API — they're embedded in HTML templates only.
//
// Patterns observed across terracore.bz property pages:
//
//	Header:    BZ $ 65,000 / US $ 32,500  (or "BZ each $ 30,000")
//	Overview:  7,500 ft² / 2 Rooms / 3 Bathrooms / Year Built: 2018
//	Details:   <strong>Price:</strong> / <strong>Rooms:</strong> / etc.
func extractPropertySpecs(html string) map[string]string {
	specs := make(map[string]string)

	// Helper: find first match and store in map
	tryExtract := func(pattern string, key string) {
		re := regexp.MustCompile(pattern)
		matches := re.FindStringSubmatch(html)
		if len(matches) >= 2 {
			specs[key] = strings.TrimSpace(matches[1])
		}
	}

	// --- Header prices (rendered by WP Residence theme) ---
	// Pattern: <span class="price_label ...">BZ</span> $ 1,500,000
	// Pattern: <span class="price_label ...">BZ each</span> $ 30,000
	// Pattern: <span class="price_label ...">US</span> $ 32,500
	// Pattern: <span class="price_label ...">US each</span> $ 15,000
	tryExtract(`(?i)<span[^>]*>\s*BZ[^<]*</span>[^<]*\$\s*([\d,]+)`, "price_bzd")
	tryExtract(`(?i)<span[^>]*>\s*US[^<]*</span>[^<]*\$\s*([\d,]+)`, "price_usd")

	// --- Details section (<strong>Label:</strong> Value) ---
	// This is the most reliable source on the site
	// Price: <strong>Price:</strong> <span class="price_label...">US</span> $ 750,000
	tryExtract(`(?i)<strong>Price Info:</strong>.*?<span[^>]*>\s*BZ[^<]*</span>[^<]*\$\s*([\d,]+)`, "price_info_bzd")
	tryExtract(`(?i)<strong>Price:</strong>.*?<span[^>]*>\s*US[^<]*</span>[^<]*\$\s*([\d,]+)`, "price_usd")
	tryExtract(`(?i)<strong>Property Lot Size:</strong>\s*(?:<span>)?\s*([\d,]+)\s*(?:ft²|ft2|sq\.?\s*ft|acres?|ft<sup>2</sup>)`, "lot_size")
	tryExtract(`(?i)<strong>Property Size:</strong>\s*(?:<span>)?\s*([\d,]+)\s*(?:ft²|ft2|sq\.?\s*ft|ft<sup>2</sup>)`, "building_size")
	tryExtract(`(?i)<strong>Rooms:</strong>\s*(\d+)`, "rooms")
	tryExtract(`(?i)<strong>Bathrooms:</strong>\s*(\d+)`, "bathrooms")
	tryExtract(`(?i)<strong>Year Built:</strong>\s*(\d{4})`, "year_built")
	tryExtract(`(?i)<strong>Property Type:</strong>\s*(.+?)(?:</dd>|</div>|\s*$)`, "property_type")
	tryExtract(`(?i)<strong>Garage Size:</strong>\s*([\d,]+)`, "garage_size")
	tryExtract(`(?i)<strong>External Construction:</strong>\s*(.+?)(?:</dd>|</div>|\s*$)`, "construction")
	tryExtract(`(?i)<strong>Structure Type:</strong>\s*(.+?)(?:</dd>|</div>|\s*$)`, "structure_type")

	// --- Overview section (icons with labels) ---
	// "7,500 ft²" in overview area
	tryExtract(`(?i)([\d,]+)\s*(?:ft²|ft2|sq\.?\s*ft)\s*</div>`, "overview_size")

	// "2 Rooms" in overview area
	tryExtract(`(?i)(\d+)\s*Rooms\b`, "overview_rooms")
	// "3 Bathrooms" in overview area
	tryExtract(`(?i)(\d+)\s*Bathrooms\b`, "overview_bathrooms")

	return specs
}

// fetchHTML fetches the property page HTML. Uses a short timeout since this
// is an additive enrichment, not the primary data source.
func fetchHTML(c *client.Client, url string) (string, error) {
	// Build an HTTP request using the client's HTTPClient to benefit from
	// its configuration (timeout, transport).
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", fmt.Errorf("building HTML request: %w", err)
	}
	req.Header.Set("User-Agent", "terracore-pp-cli/1.0.0")
	req.Header.Set("Accept", "text/html,application/xhtml+xml")

	// Use a short timeout for this additive call — 15s is enough for HTML
	c.HTTPClient.Timeout = 15 * time.Second
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("fetching HTML page: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTML page returned HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("reading HTML body: %w", err)
	}

	return string(body), nil
}

// mergeSpecsIntoJSON takes the raw API JSON response and merges extracted
// specs into it as a top-level "specs" object. Returns the merged JSON.
func mergeSpecsIntoJSON(apiJSON json.RawMessage, specs map[string]string) json.RawMessage {
	if len(specs) == 0 {
		return apiJSON
	}

	// Unmarshal the API response
	var result map[string]any
	if err := json.Unmarshal(apiJSON, &result); err != nil {
		// If it's an array (list response), wrap each item
		var arr []map[string]any
		if json.Unmarshal(apiJSON, &arr) == nil {
			for i := range arr {
				arr[i]["specs"] = specs
			}
			merged, _ := json.Marshal(arr)
			return merged
		}
		return apiJSON
	}

	result["specs"] = specs
	merged, err := json.Marshal(result)
	if err != nil {
		return apiJSON
	}
	return merged
}

// extractSpecsFromJSON tries to get the property link/slug from the API JSON,
// fetches the HTML page, and returns the merged result.
func enrichWithSpecs(apiJSON json.RawMessage, c *client.Client) json.RawMessage {
	// Get the link from the API response
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(apiJSON, &obj); err != nil {
		return apiJSON
	}

	// Try "link" field first
	var link string
	if linkRaw, ok := obj["link"]; ok {
		json.Unmarshal(linkRaw, &link)
	}

	// Fall back to constructing from slug
	if link == "" {
		var slug string
		if slugRaw, ok := obj["slug"]; ok {
			json.Unmarshal(slugRaw, &slug)
		}
		if slug != "" {
			link = "https://terracore.bz/estate_property/" + slug + "/"
		}
	}

	if link == "" {
		return apiJSON
	}

	html, err := fetchHTML(c, link)
	if err != nil {
		// Non-fatal: return original data without specs
		return apiJSON
	}

	specs := extractPropertySpecs(html)
	return mergeSpecsIntoJSON(apiJSON, specs)
}
