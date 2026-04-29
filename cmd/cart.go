package cmd

import (
	"fmt"
	"strconv"

	"github.com/alfonmga/mercadona-cli/internal/pkg/mercadona"
	"github.com/spf13/cobra"
)

var cartCmd = &cobra.Command{
	Use:   "cart",
	Short: "Manage cart",
	Long:  `Manage cart`,
}

var cartShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Show current cart",
	Long:  `Show current cart`,
	Run: func(cmd *cobra.Command, args []string) {
		printCart(mercadona.Cart())
	},
}

var cartAddCmd = &cobra.Command{
	Use:   "add <product_id> [quantity]",
	Short: "Add product to cart",
	Long:  `Add product to cart`,
	Args:  cobra.RangeArgs(1, 2),
	Run: func(cmd *cobra.Command, args []string) {
		quantity := 1.0
		if len(args) == 2 {
			parsedQuantity, err := strconv.ParseFloat(args[1], 64)
			if err != nil {
				cobra.CheckErr(fmt.Errorf("invalid quantity: %w", err))
			}
			quantity = parsedQuantity
		}

		printCart(mercadona.AddProductToCart(args[0], quantity))
	},
}

var cartRemoveCmd = &cobra.Command{
	Use:     "remove <product_id>",
	Aliases: []string{"rm"},
	Short:   "Remove product from cart",
	Long:    `Remove product from cart`,
	Args:    cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		printCart(mercadona.RemoveProductFromCart(args[0]))
	},
}

func init() {
	rootCmd.AddCommand(cartCmd)
	cartCmd.AddCommand(cartShowCmd)
	cartCmd.AddCommand(cartAddCmd)
	cartCmd.AddCommand(cartRemoveCmd)
}

func printCart(cart mercadona.MercadonaCart) {
	fmt.Printf("Cart %s (version %d)\n", cart.Id, cart.Version)
	fmt.Printf("Products: %d\n", cart.ProductsCount)
	fmt.Printf("Total: %s EUR\n", cart.Summary.Total)

	if len(cart.Lines) == 0 {
		fmt.Println("Cart is empty.")
		return
	}

	fmt.Println()
	for _, line := range cart.Lines {
		product := line.Product
		price := product.PriceInstructions
		fmt.Printf("- %s (%s)\n", product.DisplayName, product.Id)
		fmt.Printf("  Quantity: %g\n", line.Quantity)
		fmt.Printf("  Unit price: %s EUR\n", price.UnitPrice)
		if price.ReferencePrice != "" && price.ReferenceFormat != "" {
			fmt.Printf("  Reference price: %s EUR/%s\n", price.ReferencePrice, price.ReferenceFormat)
		}
		if price.UnitSize != 0 && price.SizeFormat != "" {
			fmt.Printf("  Unit size: %g %s\n", price.UnitSize, price.SizeFormat)
		}
	}
}
