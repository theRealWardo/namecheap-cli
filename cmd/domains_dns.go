package cmd

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/namecheap/go-namecheap-sdk/v2/namecheap"
	"github.com/spf13/cobra"
)

var domainsDNSCmd = &cobra.Command{
	Use:   "dns",
	Short: "Manage domain DNS settings",
	Long:  `Commands for managing Namecheap domain DNS settings`,
}

var domainsDNSGetHostsCmd = &cobra.Command{
	Use:   "get-hosts <domain>",
	Short: "Get DNS host records",
	Long:  `Retrieves DNS host record settings for the requested domain`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		result, err := client.DomainsDNS.GetHosts(args[0])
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

var domainsDNSGetListCmd = &cobra.Command{
	Use:   "get-list <domain>",
	Short: "Get DNS servers list",
	Long:  `Gets a list of DNS servers associated with the requested domain`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		result, err := client.DomainsDNS.GetList(args[0])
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

var domainsDNSGetEmailForwardingCmd = &cobra.Command{
	Use:   "get-email-forwarding <domain>",
	Short: "Get email forwarding settings",
	Long:  `Gets email forwarding settings for the requested domain`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		result, err := client.DomainsDNS.GetEmailForwarding(args[0])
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

var domainsDNSSetDefaultCmd = &cobra.Command{
	Use:   "set-default <domain>",
	Short: "Set default DNS servers",
	Long:  `Sets domain to use Namecheap default DNS servers`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		result, err := client.DomainsDNS.SetDefault(args[0])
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

var domainsDNSSetCustomCmd = &cobra.Command{
	Use:   "set-custom <domain> <nameserver1> [nameserver2] [nameserver3] ...",
	Short: "Set custom DNS servers",
	Long:  `Sets domain to use custom DNS servers`,
	Args:  cobra.MinimumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		domain := args[0]
		nameservers := args[1:]

		result, err := client.DomainsDNS.SetCustom(domain, nameservers)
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

var domainsDNSSetHostsCmd = &cobra.Command{
	Use:   "set-hosts <domain>",
	Short: "Set DNS host records",
	Long:  `Sets DNS host records settings for the requested domain`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		recordsFlag, _ := cmd.Flags().GetStringArray("record")
		emailType, _ := cmd.Flags().GetString("email-type")
		flag, _ := cmd.Flags().GetInt("flag")
		tag, _ := cmd.Flags().GetString("tag")

		if len(recordsFlag) == 0 {
			return fmt.Errorf("at least one --record is required")
		}

		records := []namecheap.DomainsDNSHostRecord{}
		for i, recordStr := range recordsFlag {
			parts := strings.Split(recordStr, ",")
			if len(parts) < 3 {
				return fmt.Errorf("record %d: invalid format, expected: hostname,type,address[,mxpref][,ttl]", i+1)
			}

			record := namecheap.DomainsDNSHostRecord{
				HostName:   namecheap.String(parts[0]),
				RecordType: namecheap.String(parts[1]),
				Address:    namecheap.String(parts[2]),
			}

			if len(parts) > 3 && parts[3] != "" {
				mxpref, err := strconv.ParseUint(parts[3], 10, 8)
				if err != nil {
					return fmt.Errorf("record %d: invalid MXPref: %v", i+1, err)
				}
				record.MXPref = namecheap.UInt8(uint8(mxpref))
			}

			if len(parts) > 4 && parts[4] != "" {
				ttl, err := strconv.Atoi(parts[4])
				if err != nil {
					return fmt.Errorf("record %d: invalid TTL: %v", i+1, err)
				}
				record.TTL = namecheap.Int(ttl)
			}

			records = append(records, record)
		}

		setHostsArgs := &namecheap.DomainsDNSSetHostsArgs{
			Domain:  namecheap.String(args[0]),
			Records: &records,
		}

		if emailType != "" {
			setHostsArgs.EmailType = namecheap.String(emailType)
		}
		if cmd.Flags().Changed("flag") {
			setHostsArgs.Flag = namecheap.UInt8(uint8(flag))
		}
		if tag != "" {
			setHostsArgs.Tag = namecheap.String(tag)
		}

		result, err := client.DomainsDNS.SetHosts(setHostsArgs)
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

var domainsDNSSetEmailForwardingCmd = &cobra.Command{
	Use:   "set-email-forwarding <domain>",
	Short: "Set email forwarding",
	Long:  `Sets email forwarding for a domain name`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		rulesFlag, _ := cmd.Flags().GetStringArray("rule")

		if len(rulesFlag) == 0 {
			return fmt.Errorf("at least one --rule is required")
		}

		rules := []namecheap.EmailForwardingEntry{}
		for i, ruleStr := range rulesFlag {
			parts := strings.Split(ruleStr, ",")
			if len(parts) != 2 {
				return fmt.Errorf("rule %d: invalid format, expected: mailbox,forwardto", i+1)
			}

			rules = append(rules, namecheap.EmailForwardingEntry{
				Mailbox:   parts[0],
				ForwardTo: parts[1],
			})
		}

		result, err := client.DomainsDNS.SetEmailForwarding(args[0], rules)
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
	rootCmd.AddCommand(domainsDNSCmd)

	domainsDNSCmd.AddCommand(domainsDNSGetHostsCmd)
	domainsDNSCmd.AddCommand(domainsDNSGetListCmd)
	domainsDNSCmd.AddCommand(domainsDNSGetEmailForwardingCmd)
	domainsDNSCmd.AddCommand(domainsDNSSetDefaultCmd)
	domainsDNSCmd.AddCommand(domainsDNSSetCustomCmd)

	domainsDNSCmd.AddCommand(domainsDNSSetHostsCmd)
	domainsDNSSetHostsCmd.Flags().StringArray("record", []string{}, "DNS record in format: hostname,type,address[,mxpref][,ttl] (can be specified multiple times)")
	domainsDNSSetHostsCmd.Flags().String("email-type", "", "Email type: NONE, MXE, MX, FWD, OX, GMAIL")
	domainsDNSSetHostsCmd.Flags().Int("flag", 0, "CAA flag (0-255)")
	domainsDNSSetHostsCmd.Flags().String("tag", "", "CAA tag: issue, issuewild, iodef")

	domainsDNSCmd.AddCommand(domainsDNSSetEmailForwardingCmd)
	domainsDNSSetEmailForwardingCmd.Flags().StringArray("rule", []string{}, "Email forwarding rule in format: mailbox,forwardto (can be specified multiple times)")
}
