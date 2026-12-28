package bybit

// Error codes of the V5 API. API errors are returned as *ErrorResponse, whose RetCode can be compared with these
// constants. The rate limit codes are returned as *RateLimitV5Error.
//
// The complete list is in https://bybit-exchange.github.io/docs/v5/error.
const (
	// RetCodeV5ParamError : Request parameter error
	RetCodeV5ParamError = 10001
	// RetCodeV5TooManyVisits : Too many visits. Exceeded the API rate limit
	RetCodeV5TooManyVisits = 10006
	// RetCodeV5IPRateLimit : Exceeded the IP rate limit. Bybit no longer uses it
	RetCodeV5IPRateLimit = 10018
	// RetCodeV5OrderValueTooLow : Order notional value below the lower limit
	RetCodeV5OrderValueTooLow = 110094
	// RetCodeV5RPINotAllowed : RPI orders are restricted to approved market makers only
	RetCodeV5RPINotAllowed = 110119
	// RetCodeV5TradingTermsNotAgreed : You must agree to the Trading Terms
	RetCodeV5TradingTermsNotAgreed = 110123
	// RetCodeV5ContractTradingTermsNotAgreed : You must agree to the Trading Terms before trading this contract
	RetCodeV5ContractTradingTermsNotAgreed = 110125
	// RetCodeV5SpotOrderValueTooLow : Order value exceeded lower limit
	RetCodeV5SpotOrderValueTooLow = 170140
	// RetCodeV5SpotRPINotAllowed : RPI orders are restricted to approved market makers only
	RetCodeV5SpotRPINotAllowed = 170355
	// RetCodeV5SpotOrderQtyTooLarge : Order quantity too large
	RetCodeV5SpotOrderQtyTooLarge = 170381
	// RetCodeV5SpotOrderQtyTooLarge2 : Order quantity too large
	RetCodeV5SpotOrderQtyTooLarge2 = 170382
	// RetCodeV5CoinNotExist : The coin does not exist
	RetCodeV5CoinNotExist = 3100101
)
