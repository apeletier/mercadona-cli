package cmd

import (
	"encoding/csv"
	"fmt"
	"os"

	"github.com/alfonmga/mercadona-cli/internal/pkg/mercadona"
	"github.com/spf13/cobra"
)

var catalogCmd = &cobra.Command{
	Use:   "catalog",
	Short: "Browse public catalogue",
	Long:  `Browse public catalogue`,
}

func init() {
	rootCmd.AddCommand(catalogCmd)
	catalogCmd.AddCommand(catalogCategoriesCmd())
	catalogCmd.AddCommand(catalogProductCmd())
	catalogCmd.AddCommand(catalogSearchCmd())
	catalogCmd.AddCommand(catalogListCmd())
}

func catalogCategoriesCmd() *cobra.Command {
	var jsonOutput bool
	cmd := &cobra.Command{
		Use:   "categories [category_id]",
		Short: "Show catalogue categories",
		Long:  `Show catalogue categories`,
		Args:  cobra.MaximumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			if len(args) == 1 {
				category := mercadona.GetCatalogCategory(args[0])
				fmt.Println(mercadona.CatalogToJSON(category))
				return
			}
			categories := mercadona.CatalogCategories()
			if jsonOutput {
				fmt.Println(mercadona.CatalogToJSON(map[string]interface{}{"results": categories}))
				return
			}
			for _, top := range categories {
				fmt.Printf("[%d] %s\n", top.Id, top.Name)
				for _, child := range top.Categories {
					fmt.Printf("  [%d] %s\n", child.Id, child.Name)
				}
			}
		},
	}
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Print JSON")
	return cmd
}

func catalogProductCmd() *cobra.Command {
	var summary bool
	cmd := &cobra.Command{
		Use:   "product <product_id>",
		Short: "Show product details",
		Long:  `Show product details`,
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			if summary {
				fmt.Println(mercadona.CatalogToJSON(mercadona.GetCatalogProduct(args[0])))
				return
			}
			fmt.Println(mercadona.CatalogToJSON(mercadona.CatalogProductRaw(args[0])))
		},
	}
	cmd.Flags().BoolVar(&summary, "summary", false, "Print product summary only")
	return cmd
}

func catalogSearchCmd() *cobra.Command {
	var limit int
	var jsonOutput bool
	cmd := &cobra.Command{
		Use:   "search <query>",
		Short: "Search catalogue products",
		Long:  `Search catalogue products`,
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			matches := mercadona.CatalogSearch(args[0], limit)
			if jsonOutput {
				fmt.Println(mercadona.CatalogToJSON(matches))
				return
			}
			for _, match := range matches {
				price := match.Price
				if price == "" {
					price = "?"
				}
				qty := "?"
				if match.UnitSize != nil {
					qty = fmt.Sprintf("%v %s", match.UnitSize, match.SizeFormat)
				}
				ref := ""
				if match.ReferencePrice != "" {
					ref = fmt.Sprintf("; %s €/%s", match.ReferencePrice, match.ReferenceFormat)
				}
				fmt.Printf("%s: %s — %s — %s €%s\n", match.Id, match.Name, qty, price, ref)
			}
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 10, "Maximum number of results")
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Print JSON")
	return cmd
}

func catalogListCmd() *cobra.Command {
	var jsonOutput bool
	var csvOutput bool
	var output string
	var kgOnly bool
	cmd := &cobra.Command{
		Use:   "list <category_id...>",
		Short: "List/export products from categories",
		Long:  `List/export products from one or more category ids`,
		Args:  cobra.MinimumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			products := mercadona.CatalogListProducts(args)
			if jsonOutput {
				fmt.Println(mercadona.CatalogToJSON(products))
				return
			}

			rows := productRows(products, kgOnly)
			if output != "" {
				file, err := os.Create(output)
				cobra.CheckErr(err)
				defer file.Close()
				writeProductCSV(file, rows)
				fmt.Println(output)
				return
			}
			if csvOutput {
				writeProductCSV(os.Stdout, rows)
				return
			}
			for _, row := range rows {
				perKg := "?"
				if row[4] != "" {
					perKg = fmt.Sprintf("%s €/%s", row[4], row[6])
				}
				final := "?"
				if row[5] != "" {
					final = fmt.Sprintf("%s €", row[5])
				}
				fmt.Printf("%s: %s — %s — %s\n", row[3], row[2], perKg, final)
			}
		},
	}
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Print JSON")
	cmd.Flags().BoolVar(&csvOutput, "csv", false, "Print CSV to stdout")
	cmd.Flags().StringVarP(&output, "output", "o", "", "Write CSV to this path")
	cmd.Flags().BoolVar(&kgOnly, "kg-only", false, "Only include products whose reference format is kg")
	return cmd
}

func productRows(products []mercadona.CatalogProductSummary, kgOnly bool) [][]string {
	var rows [][]string
	for _, product := range products {
		if kgOnly && product.ReferenceFormat != "kg" {
			continue
		}
		pricePerKg := product.BulkPrice
		if pricePerKg == "" {
			pricePerKg = product.ReferencePrice
		}
		approxSize := "no"
		if product.ApproxSize {
			approxSize = "yes"
		}
		rows = append(rows, []string{
			product.Category,
			product.Subcategory,
			product.Name,
			product.Id,
			pricePerKg,
			product.Price,
			product.ReferenceFormat,
			valueToString(product.UnitSize),
			valueToString(product.PackSize),
			approxSize,
		})
	}
	return rows
}

func writeProductCSV(file *os.File, rows [][]string) {
	writer := csv.NewWriter(file)
	defer writer.Flush()
	cobra.CheckErr(writer.Write([]string{"category", "subcategory", "name", "id", "price_per_kg", "final_price", "reference_format", "unit_size", "pack_size", "approx_size"}))
	cobra.CheckErr(writer.WriteAll(rows))
}

func valueToString(value interface{}) string {
	if value == nil {
		return ""
	}
	return fmt.Sprintf("%v", value)
}
