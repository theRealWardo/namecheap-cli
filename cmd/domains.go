package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/namecheap/go-namecheap-sdk/v2/namecheap"
	"github.com/spf13/cobra"
)

var domainsCmd = &cobra.Command{
	Use:   "domains",
	Short: "Manage domains",
	Long:  `Commands for managing Namecheap domains`,
}

var domainsCheckCmd = &cobra.Command{
	Use:   "check <domain> [domain...]",
	Short: "Check domain availability",
	Long:  `Checks the availability of one or more domains`,
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		result, err := client.Domains.Check(args)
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

var domainsGetListCmd = &cobra.Command{
	Use:   "get-list",
	Short: "Get list of domains",
	Long:  `Returns a list of domains for the particular user`,
	RunE: func(cmd *cobra.Command, args []string) error {
		listType, _ := cmd.Flags().GetString("list-type")
		searchTerm, _ := cmd.Flags().GetString("search-term")
		page, _ := cmd.Flags().GetInt("page")
		pageSize, _ := cmd.Flags().GetInt("page-size")
		sortBy, _ := cmd.Flags().GetString("sort-by")

		getListArgs := &namecheap.DomainsGetListArgs{}
		if listType != "" {
			getListArgs.ListType = namecheap.String(listType)
		}
		if searchTerm != "" {
			getListArgs.SearchTerm = namecheap.String(searchTerm)
		}
		if page > 0 {
			getListArgs.Page = namecheap.Int(page)
		}
		if pageSize > 0 {
			getListArgs.PageSize = namecheap.Int(pageSize)
		}
		if sortBy != "" {
			getListArgs.SortBy = namecheap.String(sortBy)
		}

		result, err := client.Domains.GetList(getListArgs)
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

var domainsGetInfoCmd = &cobra.Command{
	Use:   "get-info <domain>",
	Short: "Get domain information",
	Long:  `Gets information about a specific domain`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		result, err := client.Domains.GetInfo(args[0])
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

var domainsGetContactsCmd = &cobra.Command{
	Use:   "get-contacts <domain>",
	Short: "Get domain contacts",
	Long:  `Gets contact information for the requested domain`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		result, err := client.Domains.GetContacts(args[0])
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

var domainsCreateCmd = &cobra.Command{
	Use:   "create <domain>",
	Short: "Register a new domain",
	Long:  `Registers a new domain with Namecheap`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		years, _ := cmd.Flags().GetInt("years")
		promotionCode, _ := cmd.Flags().GetString("promotion-code")
		addFreeWhoisguard, _ := cmd.Flags().GetBool("add-free-whoisguard")
		wgEnabled, _ := cmd.Flags().GetBool("wg-enabled")
		nameservers, _ := cmd.Flags().GetString("nameservers")
		idnCode, _ := cmd.Flags().GetString("idn-code")
		isPremium, _ := cmd.Flags().GetBool("is-premium")
		premiumPrice, _ := cmd.Flags().GetString("premium-price")
		eapFee, _ := cmd.Flags().GetString("eap-fee")

		regFirstName, _ := cmd.Flags().GetString("registrant-first-name")
		regLastName, _ := cmd.Flags().GetString("registrant-last-name")
		regAddress1, _ := cmd.Flags().GetString("registrant-address1")
		regAddress2, _ := cmd.Flags().GetString("registrant-address2")
		regCity, _ := cmd.Flags().GetString("registrant-city")
		regState, _ := cmd.Flags().GetString("registrant-state")
		regPostalCode, _ := cmd.Flags().GetString("registrant-postal-code")
		regCountry, _ := cmd.Flags().GetString("registrant-country")
		regPhone, _ := cmd.Flags().GetString("registrant-phone")
		regEmail, _ := cmd.Flags().GetString("registrant-email")

		createArgs := &namecheap.CreateArgs{
			DomainName: namecheap.String(args[0]),
			Years:      namecheap.Int(years),
			Registrant: &namecheap.ContactInfo{
				FirstName:     namecheap.String(regFirstName),
				LastName:      namecheap.String(regLastName),
				Address1:      namecheap.String(regAddress1),
				City:          namecheap.String(regCity),
				StateProvince: namecheap.String(regState),
				PostalCode:    namecheap.String(regPostalCode),
				Country:       namecheap.String(regCountry),
				Phone:         namecheap.String(regPhone),
				EmailAddress:  namecheap.String(regEmail),
			},
			Tech:       &namecheap.ContactInfo{},
			Admin:      &namecheap.ContactInfo{},
			AuxBilling: &namecheap.ContactInfo{},
		}

		if regAddress2 != "" {
			createArgs.Registrant.Address2 = namecheap.String(regAddress2)
		}

		*createArgs.Tech = *createArgs.Registrant
		*createArgs.Admin = *createArgs.Registrant
		*createArgs.AuxBilling = *createArgs.Registrant

		if promotionCode != "" {
			createArgs.PromotionCode = namecheap.String(promotionCode)
		}
		if cmd.Flags().Changed("add-free-whoisguard") {
			createArgs.AddFreeWhoisguard = namecheap.Bool(addFreeWhoisguard)
		}
		if cmd.Flags().Changed("wg-enabled") {
			createArgs.WGEnabled = namecheap.Bool(wgEnabled)
		}
		if nameservers != "" {
			createArgs.Nameservers = namecheap.String(nameservers)
		}
		if idnCode != "" {
			createArgs.IdnCode = namecheap.String(idnCode)
		}
		if cmd.Flags().Changed("is-premium") {
			createArgs.IsPremiumDomain = namecheap.Bool(isPremium)
		}
		if premiumPrice != "" {
			createArgs.PremiumPrice = namecheap.String(premiumPrice)
		}
		if eapFee != "" {
			createArgs.EapFee = namecheap.String(eapFee)
		}

		result, err := client.Domains.Create(createArgs)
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

var domainsReactivateCmd = &cobra.Command{
	Use:   "reactivate <domain>",
	Short: "Reactivate an expired domain",
	Long:  `Reactivates an expired domain`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		promotionCode, _ := cmd.Flags().GetString("promotion-code")
		yearsToAdd, _ := cmd.Flags().GetInt("years-to-add")
		isPremium, _ := cmd.Flags().GetBool("is-premium")
		premiumPrice, _ := cmd.Flags().GetString("premium-price")

		reactivateArgs := &namecheap.ReactivateArgs{}
		if promotionCode != "" {
			reactivateArgs.PromotionCode = namecheap.String(promotionCode)
		}
		if yearsToAdd > 0 {
			reactivateArgs.YearsToAdd = namecheap.Int(yearsToAdd)
		}
		if cmd.Flags().Changed("is-premium") {
			reactivateArgs.IsPremiumDomain = namecheap.Bool(isPremium)
		}
		if premiumPrice != "" {
			reactivateArgs.PremiumPrice = namecheap.String(premiumPrice)
		}

		result, err := client.Domains.Reactivate(args[0], reactivateArgs)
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

var domainsRenewCmd = &cobra.Command{
	Use:   "renew <domain>",
	Short: "Renew an expiring domain",
	Long:  `Renews an expiring domain`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		years, _ := cmd.Flags().GetInt("years")
		promotionCode, _ := cmd.Flags().GetString("promotion-code")
		isPremium, _ := cmd.Flags().GetBool("is-premium")
		premiumPrice, _ := cmd.Flags().GetString("premium-price")

		renewArgs := &namecheap.RenewArgs{
			Years: namecheap.Int(years),
		}
		if promotionCode != "" {
			renewArgs.PromotionCode = namecheap.String(promotionCode)
		}
		if cmd.Flags().Changed("is-premium") {
			renewArgs.IsPremiumDomain = namecheap.Bool(isPremium)
		}
		if premiumPrice != "" {
			renewArgs.PremiumPrice = namecheap.String(premiumPrice)
		}

		result, err := client.Domains.Renew(args[0], renewArgs)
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

var domainsGetRegistrarLockCmd = &cobra.Command{
	Use:   "get-registrar-lock <domain>",
	Short: "Get registrar lock status",
	Long:  `Gets the Registrar Lock status for the requested domain`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		result, err := client.Domains.GetRegistrarLock(args[0])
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

var domainsSetRegistrarLockCmd = &cobra.Command{
	Use:   "set-registrar-lock <domain>",
	Short: "Set registrar lock status",
	Long:  `Sets the Registrar Lock status for a domain`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		action, _ := cmd.Flags().GetString("action")

		var lockAction *namecheap.LockAction
		if action != "" {
			la := namecheap.LockAction(action)
			lockAction = &la
		}

		result, err := client.Domains.SetRegistrarLock(args[0], lockAction)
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

var domainsGetTldListCmd = &cobra.Command{
	Use:   "get-tld-list",
	Short: "Get list of TLDs",
	Long:  `Returns a list of TLDs`,
	RunE: func(cmd *cobra.Command, args []string) error {
		result, err := client.Domains.GetTldList()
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
	rootCmd.AddCommand(domainsCmd)

	domainsCmd.AddCommand(domainsCheckCmd)
	domainsCmd.AddCommand(domainsGetListCmd)
	domainsGetListCmd.Flags().String("list-type", "", "List type: ALL, EXPIRING, or EXPIRED")
	domainsGetListCmd.Flags().String("search-term", "", "Keyword to search for")
	domainsGetListCmd.Flags().Int("page", 0, "Page number")
	domainsGetListCmd.Flags().Int("page-size", 0, "Number of domains per page (10-100)")
	domainsGetListCmd.Flags().String("sort-by", "", "Sort by: NAME, NAME_DESC, EXPIREDATE, EXPIREDATE_DESC, CREATEDATE, CREATEDATE_DESC")

	domainsCmd.AddCommand(domainsGetInfoCmd)
	domainsCmd.AddCommand(domainsGetContactsCmd)

	domainsCmd.AddCommand(domainsCreateCmd)
	domainsCreateCmd.Flags().Int("years", 1, "Number of years to register")
	domainsCreateCmd.Flags().String("promotion-code", "", "Promotion code")
	domainsCreateCmd.Flags().Bool("add-free-whoisguard", false, "Add free WhoisGuard")
	domainsCreateCmd.Flags().Bool("wg-enabled", false, "Enable WhoisGuard")
	domainsCreateCmd.Flags().String("nameservers", "", "Comma-separated nameservers")
	domainsCreateCmd.Flags().String("idn-code", "", "IDN code")
	domainsCreateCmd.Flags().Bool("is-premium", false, "Is premium domain")
	domainsCreateCmd.Flags().String("premium-price", "", "Premium price")
	domainsCreateCmd.Flags().String("eap-fee", "", "EAP fee")

	domainsCreateCmd.Flags().String("registrant-first-name", "", "Registrant first name")
	domainsCreateCmd.Flags().String("registrant-last-name", "", "Registrant last name")
	domainsCreateCmd.Flags().String("registrant-address1", "", "Registrant address line 1")
	domainsCreateCmd.Flags().String("registrant-address2", "", "Registrant address line 2")
	domainsCreateCmd.Flags().String("registrant-city", "", "Registrant city")
	domainsCreateCmd.Flags().String("registrant-state", "", "Registrant state/province")
	domainsCreateCmd.Flags().String("registrant-postal-code", "", "Registrant postal code")
	domainsCreateCmd.Flags().String("registrant-country", "", "Registrant country")
	domainsCreateCmd.Flags().String("registrant-phone", "", "Registrant phone")
	domainsCreateCmd.Flags().String("registrant-email", "", "Registrant email")

	domainsCreateCmd.MarkFlagRequired("registrant-first-name")
	domainsCreateCmd.MarkFlagRequired("registrant-last-name")
	domainsCreateCmd.MarkFlagRequired("registrant-address1")
	domainsCreateCmd.MarkFlagRequired("registrant-city")
	domainsCreateCmd.MarkFlagRequired("registrant-state")
	domainsCreateCmd.MarkFlagRequired("registrant-postal-code")
	domainsCreateCmd.MarkFlagRequired("registrant-country")
	domainsCreateCmd.MarkFlagRequired("registrant-phone")
	domainsCreateCmd.MarkFlagRequired("registrant-email")

	domainsCmd.AddCommand(domainsReactivateCmd)
	domainsReactivateCmd.Flags().String("promotion-code", "", "Promotion code")
	domainsReactivateCmd.Flags().Int("years-to-add", 0, "Number of years to add")
	domainsReactivateCmd.Flags().Bool("is-premium", false, "Is premium domain")
	domainsReactivateCmd.Flags().String("premium-price", "", "Premium price")

	domainsCmd.AddCommand(domainsRenewCmd)
	domainsRenewCmd.Flags().Int("years", 1, "Number of years to renew")
	domainsRenewCmd.Flags().String("promotion-code", "", "Promotion code")
	domainsRenewCmd.Flags().Bool("is-premium", false, "Is premium domain")
	domainsRenewCmd.Flags().String("premium-price", "", "Premium price")
	domainsRenewCmd.MarkFlagRequired("years")

	domainsCmd.AddCommand(domainsGetRegistrarLockCmd)

	domainsCmd.AddCommand(domainsSetRegistrarLockCmd)
	domainsSetRegistrarLockCmd.Flags().String("action", "", "Lock action: LOCK or UNLOCK")
	domainsSetRegistrarLockCmd.MarkFlagRequired("action")

	domainsCmd.AddCommand(domainsGetTldListCmd)
}
