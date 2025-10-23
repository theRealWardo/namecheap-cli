package cmd

import (
	"fmt"
	"os"

	"github.com/namecheap/go-namecheap-sdk/v2/namecheap"
	"github.com/spf13/cobra"
)

var (
	apiKey     string
	apiUser    string
	userName   string
	clientIP   string
	useSandbox bool
	client     *namecheap.Client
)

var rootCmd = &cobra.Command{
	Use:   "namecheap",
	Short: "Namecheap API CLI",
	Long:  `A command-line interface for interacting with the Namecheap API`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		if apiKey == "" {
			apiKey = os.Getenv("NAMECHEAP_API_KEY")
			if apiKey == "" {
				return fmt.Errorf("NAMECHEAP_API_KEY environment variable is required")
			}
		}

		if userName == "" {
			userName = os.Getenv("NAMECHEAP_USERNAME")
			if userName == "" {
				return fmt.Errorf("NAMECHEAP_USERNAME environment variable is required or use --username flag")
			}
		}

		if apiUser == "" {
			apiUser = userName
		}

		if clientIP == "" {
			clientIP = os.Getenv("NAMECHEAP_CLIENT_IP")
			if clientIP == "" {
				return fmt.Errorf("NAMECHEAP_CLIENT_IP environment variable is required or use --client-ip flag")
			}
		}

		if !useSandbox && os.Getenv("NAMECHEAP_SANDBOX") == "true" {
			useSandbox = true
		}

		client = namecheap.NewClient(&namecheap.ClientOptions{
			UserName:   userName,
			ApiUser:    apiUser,
			ApiKey:     apiKey,
			ClientIp:   clientIP,
			UseSandbox: useSandbox,
		})

		return nil
	},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.PersistentFlags().StringVar(&apiKey, "api-key", "", "Namecheap API key (or set NAMECHEAP_API_KEY)")
	rootCmd.PersistentFlags().StringVar(&apiUser, "api-user", "", "Namecheap API user (defaults to username)")
	rootCmd.PersistentFlags().StringVar(&userName, "username", "", "Namecheap username (or set NAMECHEAP_USERNAME)")
	rootCmd.PersistentFlags().StringVar(&clientIP, "client-ip", "", "Client IP address (or set NAMECHEAP_CLIENT_IP)")
	rootCmd.PersistentFlags().BoolVar(&useSandbox, "sandbox", false, "Use sandbox environment (or set NAMECHEAP_SANDBOX=true)")
}
