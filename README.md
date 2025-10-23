# Namecheap CLI

A command-line interface for interacting with the Namecheap API using the go-namecheap-sdk.

Please see the [Namecheap API documentation](https://www.namecheap.com/support/api/intro/) for more information about the sandbox enviornment and how to enable API access.

## Installation

Build the CLI from the repository root:

```bash
go build -o nameheap
```

Or install it to your `$GOPATH/bin`:

```bash
go build -o $(go env GOPATH)/bin/namecheap
```

## Authentication

The CLI requires authentication credentials which can be provided via environment variables or command-line flags:

### Environment Variables (Recommended)

```bash
export NAMECHEAP_API_KEY="your-api-key"
export NAMECHEAP_USERNAME="your-username"
export NAMECHEAP_CLIENT_IP="your-whitelisted-ip"
```

### Command-Line Flags

```bash
nameheap --api-key="your-api-key" --username="your-username" --client-ip="your-ip" [command]
```

### Sandbox Mode

To use the Namecheap sandbox environment:

```bash
nameheap --sandbox [command]
```

or you can use the environment variable `NAMECHEAP_SANDBOX=true`

## Usage

The CLI follows the pattern: `namecheap <service> <operation> <parameters> [flags]`

### Available Services

- **domains** - Manage domains
- **dns** - Manage domain DNS settings
- **ns** - Manage domain nameservers

## Command Examples

### Domains Service

#### List all domains

```bash
nameheap domains get-list
```

#### List domains with filters

```bash
# List expiring domains
nameheap domains get-list --list-type EXPIRING

# Search for specific domains
nameheap domains get-list --search-term example

# Paginate results
nameheap domains get-list --page 1 --page-size 50

# Sort by expiration date
nameheap domains get-list --sort-by EXPIREDATE
```

#### Get domain information

```bash
nameheap domains get-info example.com
```

#### Get domain contacts

```bash
nameheap domains get-contacts example.com
```

#### Register a new domain

```bash
nameheap domains create example.com \
  --years 2 \
  --registrant-first-name "John" \
  --registrant-last-name "Doe" \
  --registrant-address1 "123 Main St" \
  --registrant-city "New York" \
  --registrant-state "NY" \
  --registrant-postal-code "10001" \
  --registrant-country "US" \
  --registrant-phone "+1.2125551234" \
  --registrant-email "john@example.com" \
  --add-free-whoisguard \
  --wg-enabled
```

#### Register a domain with custom nameservers

```bash
nameheap domains create example.com \
  --years 1 \
  --registrant-first-name "John" \
  --registrant-last-name "Doe" \
  --registrant-address1 "123 Main St" \
  --registrant-city "New York" \
  --registrant-state "NY" \
  --registrant-postal-code "10001" \
  --registrant-country "US" \
  --registrant-phone "+1.2125551234" \
  --registrant-email "john@example.com" \
  --nameservers "ns1.example.com,ns2.example.com"
```

### Domains DNS Service

#### Get DNS host records

```bash
nameheap dns get-hosts example.com
```

#### Get DNS servers list

```bash
nameheap dns get-list example.com
```

#### Get email forwarding settings

```bash
nameheap dns get-email-forwarding example.com
```

#### Set default DNS servers

```bash
nameheap dns set-default example.com
```

#### Set custom DNS servers

```bash
nameheap dns set-custom example.com ns1.custom.com ns2.custom.com
```

#### Set DNS host records

```bash
# Add A record
nameheap dns set-hosts example.com \
  --record "@,A,192.0.2.1,,1800" \
  --record "www,A,192.0.2.1,,1800"

# Add CNAME record
nameheap dns set-hosts example.com \
  --record "blog,CNAME,example.com,,1800"

# Add MX records
nameheap dns set-hosts example.com \
  --record "@,MX,mail.example.com,10,1800" \
  --record "@,MX,mail2.example.com,20,1800" \
  --email-type MX

# Add TXT record
nameheap dns set-hosts example.com \
  --record "@,TXT,v=spf1 include:_spf.example.com ~all,,1800"

# Add CAA record
nameheap dns set-hosts example.com \
  --record "@,CAA,letsencrypt.org,,1800" \
  --flag 0 \
  --tag issue
```

#### Set email forwarding

```bash
nameheap dns set-email-forwarding example.com \
  --rule "info,john@example.com" \
  --rule "support,support@example.com"
```

### Domains NS Service

#### Get nameserver information

```bash
nameheap ns get-info example com ns1.example.com
```

#### Create a nameserver

```bash
nameheap ns create example com ns1.example.com 192.0.2.1
```

#### Update a nameserver

```bash
nameheap ns update example com ns1.example.com 192.0.2.1 192.0.2.2
```

#### Delete a nameserver

```bash
nameheap ns delete example com ns1.example.com
```

## Output Format

All commands output JSON for easy parsing and integration with other tools:

```bash
# Pretty-printed JSON output
nameheap domains get-info example.com

# Pipe to jq for filtering
nameheap domains get-list | jq '.Domains[] | select(.IsExpired == false)'
```

## Common Workflows

### Complete domain setup

```bash
# 1. Register domain
nameheap domains create example.com \
  --years 1 \
  --registrant-first-name "John" \
  --registrant-last-name "Doe" \
  --registrant-address1 "123 Main St" \
  --registrant-city "New York" \
  --registrant-state "NY" \
  --registrant-postal-code "10001" \
  --registrant-country "US" \
  --registrant-phone "+1.2125551234" \
  --registrant-email "john@example.com"

# 2. Set DNS records
nameheap dns set-hosts example.com \
  --record "@,A,192.0.2.1,,1800" \
  --record "www,A,192.0.2.1,,1800"

# 3. Configure email forwarding
nameheap dns set-email-forwarding example.com \
  --rule "info,john@example.com"
```

### Migrate to custom nameservers

```bash
# 1. Create nameservers
nameheap ns create example com ns1.example.com 192.0.2.1
nameheap ns create example com ns2.example.com 192.0.2.2

# 2. Set custom DNS
nameheap dns set-custom example.com ns1.example.com ns2.example.com
```

## Error Handling

The CLI returns non-zero exit codes on errors and prints error messages to stderr:

```bash
nameheap domains get-info nonexistent.com
# Error: Domain not found (2019166)
# Exit code: 1
```

## Help

Get help for any command:

```bash
nameheap --help
nameheap domains --help
nameheap domains create --help
```
