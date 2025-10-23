module github.com/therealwardo/namecheap-cli

go 1.24.1

require (
	github.com/namecheap/go-namecheap-sdk/v2 v2.4.1
	github.com/spf13/cobra v1.10.1
)

require (
	github.com/hashicorp/go-cleanhttp v0.5.2 // indirect
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/spf13/pflag v1.0.9 // indirect
	github.com/weppos/publicsuffix-go v0.40.2 // indirect
	golang.org/x/net v0.34.0 // indirect
	golang.org/x/text v0.21.0 // indirect
)

replace github.com/namecheap/go-namecheap-sdk/v2 => github.com/therealwardo/go-namecheap-sdk/v2 v2.5.0
