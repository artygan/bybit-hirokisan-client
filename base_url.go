package bybit

// Hosts of the regional sites. An account works only with the hosts of the site where it is registered. Accounts of
// Brazil and Argentina use the default hosts.
//
// Pass them to Client.WithBaseURL and WebSocketClient.WithBaseURL. For testnet see TestNetBaseURL and
// TestWebsocketBaseURL.
const (
	// DemoBaseURL : demo trading of mainnet, it needs an API key created in the demo trading mode
	DemoBaseURL = "https://api-demo.bybit.com"
	// DemoWebsocketBaseURL : only the private topics, the public ones are at WebsocketBaseURL
	DemoWebsocketBaseURL = "wss://stream-demo.bybit.com"

	// TurkeyBaseURL : www.bybit.tr
	TurkeyBaseURL = "https://api.bybit.tr"
	// TurkeyWebsocketBaseURL :
	TurkeyWebsocketBaseURL = "wss://stream.bybit.tr"

	// KazakhstanBaseURL : www.bybit.kz
	KazakhstanBaseURL = "https://api.bybit.kz"
	// KazakhstanWebsocketBaseURL :
	KazakhstanWebsocketBaseURL = "wss://stream.bybit.kz"

	// EUBaseURL : www.bybit.eu
	EUBaseURL = "https://api.bybit.eu"
	// EUWebsocketBaseURL :
	EUWebsocketBaseURL = "wss://stream.bybit.eu"

	// GeorgiaBaseURL : www.bybitgeorgia.ge
	GeorgiaBaseURL = "https://api.bybitgeorgia.ge"
	// GeorgiaWebsocketBaseURL :
	GeorgiaWebsocketBaseURL = "wss://stream.bybitgeorgia.ge"

	// IndonesiaBaseURL : www.bybit.id
	IndonesiaBaseURL = "https://api.bybit.id"
	// IndonesiaWebsocketBaseURL :
	IndonesiaWebsocketBaseURL = "wss://stream.bybit.id"

	// UAEBaseURL : United Arab Emirates. The documentation gives no WebSocket host for this site.
	UAEBaseURL = "https://api.bybit.ae"

	// JapanBaseURL : www.manepa.jp
	JapanBaseURL = "https://api.manepa.jp"
	// JapanWebsocketBaseURL :
	JapanWebsocketBaseURL = "wss://stream.manepa.jp"

	// SparkFintechBaseURL : www.spark-fintech.com, Hong Kong
	SparkFintechBaseURL = "https://api.spark-fintech.com"
	// SparkFintechWebsocketBaseURL :
	SparkFintechWebsocketBaseURL = "wss://stream.spark-fintech.com"
)
