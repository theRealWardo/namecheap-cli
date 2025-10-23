package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/namecheap/go-namecheap-sdk/v2/namecheap"
	"github.com/spf13/cobra"
)

var usersCmd = &cobra.Command{
	Use:   "users",
	Short: "Manage users",
	Long:  `Commands for managing Namecheap users`,
}

var usersGetBalancesCmd = &cobra.Command{
	Use:   "get-balances",
	Short: "Get account balance information",
	Long:  `Returns information about funds in the user's account`,
	RunE: func(cmd *cobra.Command, args []string) error {
		result, err := client.Users.GetBalances()
		if err != nil {
			return err
		}

		output, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(output))
		return nil
	},
}

var usersCreateAddFundsRequestCmd = &cobra.Command{
	Use:   "create-add-funds-request",
	Short: "Create add funds request",
	Long:  `Creates a request to add funds through a credit card`,
	RunE: func(cmd *cobra.Command, args []string) error {
		paymentType, _ := cmd.Flags().GetString("payment-type")
		amount, _ := cmd.Flags().GetFloat64("amount")
		returnURL, _ := cmd.Flags().GetString("return-url")

		createArgs := &namecheap.CreateAddFundsRequestArgs{
			PaymentType: namecheap.String(paymentType),
			Amount:      &amount,
			ReturnURL:   namecheap.String(returnURL),
		}

		result, err := client.Users.CreateAddFundsRequest(createArgs)
		if err != nil {
			return err
		}

		output, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(output))
		return nil
	},
}

var usersGetAddFundsStatusCmd = &cobra.Command{
	Use:   "get-add-funds-status <token-id>",
	Short: "Get add funds status",
	Long:  `Gets the status of add funds request`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		result, err := client.Users.GetAddFundsStatus(args[0])
		if err != nil {
			return err
		}

		output, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(output))
		return nil
	},
}

var usersGetPricingCmd = &cobra.Command{
	Use:   "get-pricing",
	Short: "Get pricing information",
	Long:  `Returns pricing information for a requested product type`,
	RunE: func(cmd *cobra.Command, args []string) error {
		productType, _ := cmd.Flags().GetString("product-type")
		productCategory, _ := cmd.Flags().GetString("product-category")
		promotionCode, _ := cmd.Flags().GetString("promotion-code")
		actionName, _ := cmd.Flags().GetString("action-name")
		productName, _ := cmd.Flags().GetString("product-name")

		pricingArgs := &namecheap.GetPricingArgs{
			ProductType: namecheap.ProductType(productType),
		}

		if productCategory != "" {
			pc := namecheap.ProductCategory(productCategory)
			pricingArgs.ProductCategory = &pc
		}
		if promotionCode != "" {
			pricingArgs.PromotionCode = namecheap.String(promotionCode)
		}
		if actionName != "" {
			an := namecheap.ActionName(actionName)
			pricingArgs.ActionName = &an
		}
		if productName != "" {
			pn := namecheap.ProductName(productName)
			pricingArgs.ProductName = &pn
		}

		result, err := client.Users.GetPricing(pricingArgs)
		if err != nil {
			return err
		}

		output, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(output))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(usersCmd)

	usersCmd.AddCommand(usersGetBalancesCmd)

	usersCmd.AddCommand(usersCreateAddFundsRequestCmd)
	usersCreateAddFundsRequestCmd.Flags().String("payment-type", "creditcard", "Payment type (only 'creditcard' is allowed)")
	usersCreateAddFundsRequestCmd.Flags().Float64("amount", 0, "Amount to add")
	usersCreateAddFundsRequestCmd.Flags().String("return-url", "", "Return URL after payment")
	usersCreateAddFundsRequestCmd.MarkFlagRequired("amount")
	usersCreateAddFundsRequestCmd.MarkFlagRequired("return-url")

	usersCmd.AddCommand(usersGetAddFundsStatusCmd)

	usersCmd.AddCommand(usersGetPricingCmd)
	usersGetPricingCmd.Flags().String("product-type", "", "Product type: DOMAIN or SSLCERTIFICATE")
	usersGetPricingCmd.Flags().String("product-category", "", "Product category (e.g., DOMAINS, COMODO)")
	usersGetPricingCmd.Flags().String("promotion-code", "", "Promotion code")
	usersGetPricingCmd.Flags().String("action-name", "", "Action name: REGISTER, RENEW, REACTIVATE, TRANSFER, or PURCHASE")
	usersGetPricingCmd.Flags().String("product-name", "", "Product name (e.g., COM, INSTANTSSL)")
	usersGetPricingCmd.MarkFlagRequired("product-type")
}
