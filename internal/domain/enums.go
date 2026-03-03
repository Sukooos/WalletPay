package domain

// ──────────────────────────────────────────────────────────
// Network & Currency enums
// ──────────────────────────────────────────────────────────

// Network represents a blockchain network.
type Network string

const (
	NetworkTRON     Network = "TRON"
	NetworkEthereum Network = "ETHEREUM"
	NetworkBitcoin  Network = "BITCOIN"
)

// ValidNetworks lists all supported networks.
var ValidNetworks = map[Network]bool{
	NetworkTRON:     true,
	NetworkEthereum: true,
	NetworkBitcoin:  true,
}

// IsValid checks if the network is supported.
func (n Network) IsValid() bool {
	return ValidNetworks[n]
}

// CryptoCurrency represents a supported cryptocurrency.
type CryptoCurrency string

const (
	CurrencyUSDT CryptoCurrency = "USDT"
	CurrencyETH  CryptoCurrency = "ETH"
	CurrencyBTC  CryptoCurrency = "BTC"
)

// ValidCurrencies lists all supported currencies.
var ValidCurrencies = map[CryptoCurrency]bool{
	CurrencyUSDT: true,
	CurrencyETH:  true,
	CurrencyBTC:  true,
}

// IsValid checks if the currency is supported.
func (c CryptoCurrency) IsValid() bool {
	return ValidCurrencies[c]
}
