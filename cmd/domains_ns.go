package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
)

var domainsNSCmd = &cobra.Command{
	Use:   "ns",
	Short: "Manage domain nameservers",
	Long:  `Commands for managing Namecheap domain nameservers`,
}

var domainsNSGetInfoCmd = &cobra.Command{
	Use:   "get-info <sld> <tld> <nameserver>",
	Short: "Get nameserver info",
	Long:  `Gets information about a registered nameserver`,
	Args:  cobra.ExactArgs(3),
	RunE: func(cmd *cobra.Command, args []string) error {
		sld := args[0]
		tld := args[1]
		nameserver := args[2]

		result, err := client.DomainsNS.GetInfo(sld, tld, nameserver)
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

var domainsNSCreateCmd = &cobra.Command{
	Use:   "create <sld> <tld> <nameserver> <ip-address>",
	Short: "Create nameserver",
	Long:  `Creates a new nameserver`,
	Args:  cobra.ExactArgs(4),
	RunE: func(cmd *cobra.Command, args []string) error {
		sld := args[0]
		tld := args[1]
		nameserver := args[2]
		ipAddress := args[3]

		result, err := client.DomainsNS.Create(sld, tld, nameserver, ipAddress)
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

var domainsNSUpdateCmd = &cobra.Command{
	Use:   "update <sld> <tld> <nameserver> <old-ip> <new-ip>",
	Short: "Update nameserver",
	Long:  `Updates an existing nameserver`,
	Args:  cobra.ExactArgs(5),
	RunE: func(cmd *cobra.Command, args []string) error {
		sld := args[0]
		tld := args[1]
		nameserver := args[2]
		oldIP := args[3]
		newIP := args[4]

		result, err := client.DomainsNS.Update(sld, tld, nameserver, oldIP, newIP)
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

var domainsNSDeleteCmd = &cobra.Command{
	Use:   "delete <sld> <tld> <nameserver>",
	Short: "Delete nameserver",
	Long:  `Deletes a nameserver`,
	Args:  cobra.ExactArgs(3),
	RunE: func(cmd *cobra.Command, args []string) error {
		sld := args[0]
		tld := args[1]
		nameserver := args[2]

		result, err := client.DomainsNS.Delete(sld, tld, nameserver)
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
	rootCmd.AddCommand(domainsNSCmd)

	domainsNSCmd.AddCommand(domainsNSGetInfoCmd)
	domainsNSCmd.AddCommand(domainsNSCreateCmd)
	domainsNSCmd.AddCommand(domainsNSUpdateCmd)
	domainsNSCmd.AddCommand(domainsNSDeleteCmd)
}
