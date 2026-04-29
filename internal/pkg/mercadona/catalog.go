package mercadona

import (
	"encoding/json"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"

	"github.com/go-resty/resty/v2"
)

type CatalogCategory struct {
	Id         int               `json:"id"`
	Name       string            `json:"name"`
	Categories []CatalogCategory `json:"categories"`
	Products   []CatalogProduct  `json:"products"`
}

type catalogRootResponse struct {
	Results []CatalogCategory `json:"results"`
}

type CatalogProduct struct {
	Id                string                   `json:"id"`
	DisplayName       string                   `json:"display_name"`
	Name              string                   `json:"name"`
	Slug              string                   `json:"slug"`
	Packaging         string                   `json:"packaging"`
	ShareURL          string                   `json:"share_url"`
	PriceInstructions CatalogPriceInstructions `json:"price_instructions"`
}

type CatalogPriceInstructions struct {
	ApproxSize      bool        `json:"approx_size"`
	BulkPrice       string      `json:"bulk_price"`
	DrainedWeight   interface{} `json:"drained_weight"`
	PackSize        interface{} `json:"pack_size"`
	ReferenceFormat string      `json:"reference_format"`
	ReferencePrice  string      `json:"reference_price"`
	SizeFormat      string      `json:"size_format"`
	UnitPrice       string      `json:"unit_price"`
	UnitSize        interface{} `json:"unit_size"`
}

type CatalogProductSummary struct {
	Category        string      `json:"category,omitempty"`
	Subcategory     string      `json:"subcategory,omitempty"`
	Id              string      `json:"id"`
	Name            string      `json:"name"`
	Price           string      `json:"price"`
	BulkPrice       string      `json:"bulk_price"`
	ReferencePrice  string      `json:"reference_price"`
	ReferenceFormat string      `json:"reference_format"`
	UnitSize        interface{} `json:"unit_size"`
	PackSize        interface{} `json:"pack_size"`
	SizeFormat      string      `json:"size_format"`
	ApproxSize      bool        `json:"approx_size"`
	DrainedWeight   interface{} `json:"drained_weight"`
	Packaging       string      `json:"packaging"`
	Path            []string    `json:"path,omitempty"`
	URL             string      `json:"url"`
}

type CatalogSearchMatch struct {
	CatalogProductSummary
	Score int `json:"score"`
}

func getPublicCatalogClient() *resty.Client {
	return resty.New().SetHeader("Accept", "application/json").SetHeader("User-Agent", "mercadona-cli/0.1")
}

func publicCatalogGet(path string, result interface{}) {
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	resp, err := getPublicCatalogClient().R().SetResult(result).Get(fmt.Sprintf("%s%s", strings.TrimRight(apiBaseEndpoint, "/"), path))
	if err != nil {
		log.Fatalf("catalog request error: %v", err)
	}
	if resp.StatusCode() != 200 {
		log.Printf("catalog resp body: %s", string(resp.Body()))
		log.Fatalf("catalog resp.StatusCode error: %v", resp.StatusCode())
	}
}

func CatalogCategories() []CatalogCategory {
	var result catalogRootResponse
	publicCatalogGet("/categories/", &result)
	return result.Results
}

func GetCatalogCategory(categoryId string) CatalogCategory {
	var result CatalogCategory
	publicCatalogGet(fmt.Sprintf("/categories/%s/", categoryId), &result)
	return result
}

func CatalogProductRaw(productId string) map[string]interface{} {
	var result map[string]interface{}
	publicCatalogGet(fmt.Sprintf("/products/%s/", productId), &result)
	return result
}

func GetCatalogProduct(productId string) CatalogProductSummary {
	var result CatalogProduct
	publicCatalogGet(fmt.Sprintf("/products/%s/", productId), &result)
	return summarizeCatalogProduct(result, "", "", nil)
}

func CatalogCategoryProducts(categoryId string) []CatalogProductSummary {
	category := GetCatalogCategory(categoryId)
	var products []CatalogProductSummary
	for _, leaf := range category.Categories {
		for _, product := range leaf.Products {
			products = append(products, summarizeCatalogProduct(product, category.Name, leaf.Name, nil))
		}
	}
	return products
}

func CatalogListProducts(categoryIds []string) []CatalogProductSummary {
	seen := map[string]bool{}
	var products []CatalogProductSummary
	for _, categoryId := range categoryIds {
		for _, product := range CatalogCategoryProducts(categoryId) {
			if seen[product.Id] {
				continue
			}
			seen[product.Id] = true
			products = append(products, product)
		}
	}
	sort.Slice(products, func(i, j int) bool {
		left := strings.Join([]string{products[i].Category, products[i].Subcategory, products[i].Name}, "\x00")
		right := strings.Join([]string{products[j].Category, products[j].Subcategory, products[j].Name}, "\x00")
		return left < right
	})
	return products
}

func CatalogSearch(query string, limit int) []CatalogSearchMatch {
	if limit <= 0 {
		limit = 10
	}
	root := CatalogCategories()
	productsById := map[string]CatalogProductSummary{}
	for _, top := range root {
		for _, mid := range top.Categories {
			category := GetCatalogCategory(fmt.Sprintf("%d", mid.Id))
			for _, leaf := range category.Categories {
				for _, product := range leaf.Products {
					path := []string{top.Name, category.Name, leaf.Name}
					summary := summarizeCatalogProduct(product, category.Name, leaf.Name, path)
					productsById[summary.Id] = summary
				}
			}
			time.Sleep(40 * time.Millisecond)
		}
	}

	var matches []CatalogSearchMatch
	for _, product := range productsById {
		score := scoreCatalogProduct(query, product)
		if score > 0 {
			matches = append(matches, CatalogSearchMatch{CatalogProductSummary: product, Score: score})
		}
	}
	sort.Slice(matches, func(i, j int) bool {
		if matches[i].Score == matches[j].Score {
			return matches[i].Name < matches[j].Name
		}
		return matches[i].Score > matches[j].Score
	})
	if len(matches) > limit {
		matches = matches[:limit]
	}
	return matches
}

func summarizeCatalogProduct(product CatalogProduct, category string, subcategory string, path []string) CatalogProductSummary {
	name := product.DisplayName
	if name == "" {
		name = product.Name
	}
	if name == "" {
		name = product.Slug
	}
	price := product.PriceInstructions
	return CatalogProductSummary{
		Category:        category,
		Subcategory:     subcategory,
		Id:              product.Id,
		Name:            name,
		Price:           price.UnitPrice,
		BulkPrice:       price.BulkPrice,
		ReferencePrice:  price.ReferencePrice,
		ReferenceFormat: price.ReferenceFormat,
		UnitSize:        price.UnitSize,
		PackSize:        price.PackSize,
		SizeFormat:      price.SizeFormat,
		ApproxSize:      price.ApproxSize,
		DrainedWeight:   price.DrainedWeight,
		Packaging:       product.Packaging,
		Path:            path,
		URL:             product.ShareURL,
	}
}

func scoreCatalogProduct(query string, product CatalogProductSummary) int {
	tokens := strings.Fields(strings.ReplaceAll(strings.ToLower(query), ",", " "))
	name := strings.ToLower(product.Name)
	haystackParts := []string{name, strings.ToLower(product.Packaging)}
	for _, pathPart := range product.Path {
		haystackParts = append(haystackParts, strings.ToLower(pathPart))
	}
	haystack := strings.Join(haystackParts, " ")
	score := 0
	for _, token := range tokens {
		if strings.Contains(name, token) {
			score += 4
		} else if strings.Contains(haystack, token) {
			score += 1
		} else {
			score -= 2
		}
	}
	q := strings.ToLower(query)
	if strings.Contains(name, q) {
		score += 10
	}
	if strings.Contains(q, "vacuno") && !strings.Contains(q, "cerdo") && strings.Contains(name, "cerdo") {
		score -= 8
	}
	if strings.Contains(q, "cerdo") && !strings.Contains(q, "vacuno") && strings.Contains(name, "vacuno") {
		score -= 8
	}
	return score
}

func CatalogToJSON(v interface{}) string {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		log.Fatalf("catalog json marshal error: %v", err)
	}
	return string(data)
}
