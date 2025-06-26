<img src="https://dev.rootstock.io/img/2_rootstock_logo_og.png" alt="RSK Logo" style="width:100%; height: auto;" />

# Rootstock Go CLI

A command-line interface (CLI) tool written in Go for interacting with the Rootstock (Rootstock) blockchain.  
This tool provides comprehensive functionality to connect to an Ethereum-compatible RPC endpoint and manage wallets, query balances, send transactions, and interact with the Rootstock network.

## Features

### Wallet Management
- **Create Wallet**: Generate new wallets with password protection
- **Import Wallet**: Import existing wallets using private keys
- **List Wallets**: View all available wallets with optional names
- **Export Wallet**: Export wallet information
- **Unlock Wallet**: Securely unlock wallets for transactions
- **Wallet Naming**: Assign custom names to wallets for easier identification

### Transaction Operations
- **Check Balance**: Query RBTC balance for any wallet address
- **Send Transactions**: Transfer RBTC between wallets with configurable gas settings
- **Gas Management**: Set custom gas limits and gas prices for transactions

### Security Features
- **Password Protection**: All wallets are encrypted with user-defined passwords
- **Secure Keystore**: Wallets are stored in encrypted keystore files
- **Private Key Management**: Secure handling of private keys with optional display

## Prerequisites

- Go 1.24.4 or higher
- Access to an Rootstock RPC endpoint

## Installation

### Option 1: Build from Source

1. Clone the repository:
```bash
git clone https://github.com/rsksmart/rsk-go-cli.git
cd rsk-go-cli
```

2. Build the application:
```bash
make build
```

Or build manually:
```bash
go build -o rsk-go-cli main.go
```

3. Make the binary executable:
```bash
chmod +x rsk-go-cli
```

### Option 2: Run Directly

You can also run the application directly without building:
```bash
go run main.go
```

## Environment Setup

### Required Environment Variables

Create a `.env` file in the project root with the following variables:

```bash
# RSK RPC endpoint (required)
RPC_URL=https://public-node.testnet.rsk.co
```

### RPC URL Options

You can use different Rootstock RPC endpoints:

- **Mainnet**: `https://public-node.rsk.co`
- **Testnet**: `https://public-node.testnet.rsk.co`

### Example .env File

```bash
# RSK Testnet
RPC_URL=https://public-node.testnet.rsk.co

# Or for Mainnet
# RPC_URL=https://public-node.rsk.co
```

## Usage

### Basic Commands

```bash
# Show help
./rsk-go-cli --help

# Show wallet commands
./rsk-go-cli wallet --help
```

### Wallet Management

#### Create a New Wallet
```bash
./rsk-go-cli wallet create
```

Create with private key display:
```bash
./rsk-go-cli wallet create --show-private-key
```

#### Import Existing Wallet
```bash
./rsk-go-cli wallet import --private-key 0xYOUR_PRIVATE_KEY
```

#### List All Wallets
```bash
./rsk-go-cli wallet list
```

#### Check Wallet Balance
```bash
# By address
./rsk-go-cli wallet balance --address 0xWALLET_ADDRESS

# By wallet name
./rsk-go-cli wallet balance --name "My Wallet"
```

#### Transfer RBTC
```bash
# Basic transfer
./rsk-go-cli wallet transfer --from-address 0xFROM_ADDRESS --to-address 0xTO_ADDRESS --amount 0.1

# Transfer with custom gas settings
./rsk-go-cli wallet transfer --from-address 0xFROM_ADDRESS --to-address 0xTO_ADDRESS --amount 0.1 --gas-limit 50000 --gas-price 20

# Transfer using wallet names
./rsk-go-cli wallet transfer --from-name "My Wallet" --to-address 0xTO_ADDRESS --amount 0.1
```

### Command Options

#### Transfer Command Options
- `--from-address` or `-f`: Source wallet address
- `--from-name` or `-n`: Source wallet name
- `--to-address` or `-t`: Destination wallet address (required)
- `--amount`: Amount to send in RBTC (required)
- `--gas-limit` or `-g`: Gas limit (default: 21000)
- `--gas-price`: Gas price in Gwei (optional, uses network suggestion if not specified)

#### Balance Command Options
- `--address` or `-a`: Wallet address to check
- `--name` or `-n`: Wallet name to check

## Development

### Running Tests
```bash
go test ./...
```

### Linting
```bash
make lint
```

### Project Structure
```
rsk-go-cli/
├── cmd/                    # CLI commands
│   ├── root.go            # Root command
│   ├── wallet.go          # Wallet command group
│   ├── wallet_create.go   # Create wallet command
│   ├── wallet_import.go   # Import wallet command
│   ├── wallet_list.go     # List wallets command
│   ├── wallet_balance.go  # Check balance command
│   ├── wallet_transfer.go # Transfer command
│   ├── wallet_export.go   # Export wallet command
│   └── wallet_unlock.go   # Unlock wallet command
├── pkg/                   # Package libraries
│   ├── constants/         # Application constants
│   ├── keystoreutil/      # Keystore utilities
│   ├── rsk/              # RSK blockchain interaction
│   ├── rskclient/        # RSK client implementation
│   ├── utils/            # Utility functions
│   └── walletmeta/       # Wallet metadata management
├── main.go               # Application entry point
├── go.mod               # Go module file
├── Makefile             # Build and development tasks
└── README.md            # This file
```

## Security Considerations

- **Password Security**: Use strong, unique passwords for your wallets
- **Private Key Safety**: Never share your private keys or keystore files
- **Network Security**: Ensure you're connecting to legitimate Rootstock RPC endpoints
- **File Permissions**: The application creates a `.rsk-go-cli` directory in your home folder with restricted permissions

## Troubleshooting

### Common Issues

1. **RPC_URL not set**: Ensure your `.env` file contains the `RPC_URL` variable
2. **Connection errors**: Verify your RPC endpoint is accessible and correct
3. **Permission errors**: Check that the application has write permissions to your home directory
4. **Wallet not found**: Ensure the wallet address or name is correct

### Getting Help

- Check the help command: `./rsk-go-cli --help`
- Review command-specific help: `./rsk-go-cli wallet --help`
- Ensure your `.env` file is properly configured

## Contributing

Please read [CONTRIBUTING.md](CONTRIBUTING.md) for details on our code of conduct and the process for submitting pull requests.

## License

This project is licensed under the terms specified in the [LICENSE](LICENSE) file.

## Support

For support and questions:
- Check the [Rootstock documentation](https://dev.rootstock.io/)
- Open an issue on this repository