package bybit

// MarginMode :
type MarginMode string

const (
	// MarginModeRegular :
	MarginModeRegular = MarginMode("REGULAR_MARGIN")
	// MarginModePortfolio :
	MarginModePortfolio = MarginMode("PORTFOLIO_MARGIN")
	// MarginModeIsolated :
	MarginModeIsolated = MarginMode("ISOLATED_MARGIN")
)

// CategoryV5 :
type CategoryV5 string

const (
	// CategoryV5Spot :
	CategoryV5Spot = CategoryV5("spot")
	// CategoryV5Linear :
	CategoryV5Linear = CategoryV5("linear")
	// CategoryV5Inverse :
	CategoryV5Inverse = CategoryV5("inverse")
	// CategoryV5Option :
	CategoryV5Option = CategoryV5("option")
)

// SymbolV5 :
type SymbolV5 string

// SymbolV5 :
const (
	// USDT Perpetual:

	SymbolV5BTCUSDT = SymbolV5("BTCUSDT")
	SymbolV5ETHUSDT = SymbolV5("ETHUSDT")

	// USDC Perpetual

	SymbolV5BTCPERP = SymbolV5("BTCPERP")
	SymbolV5ETHPERP = SymbolV5("ETHPERP")

	// Inverse Perpetual

	SymbolV5BTCUSD = SymbolV5("BTCUSD")
	SymbolV5ETHUSD = SymbolV5("ETHUSD")

	// Inverse Futures
	// SymbolV5BTCUSDH23 :
	//
	// Deprecated: the contract has expired. Pass the symbol as a string, e.g. SymbolV5("BTCUSDH27").
	SymbolV5BTCUSDH23 = SymbolV5("BTCUSDH23")
	// SymbolV5BTCUSDM23 :
	//
	// Deprecated: the contract has expired. Pass the symbol as a string, e.g. SymbolV5("BTCUSDH27").
	SymbolV5BTCUSDM23 = SymbolV5("BTCUSDM23")
	// SymbolV5BTCUSDU23 :
	//
	// Deprecated: the contract has expired. Pass the symbol as a string, e.g. SymbolV5("BTCUSDH27").
	SymbolV5BTCUSDU23 = SymbolV5("BTCUSDU23")
	// SymbolV5BTCUSDZ23 :
	//
	// Deprecated: the contract has expired. Pass the symbol as a string, e.g. SymbolV5("BTCUSDH27").
	SymbolV5BTCUSDZ23 = SymbolV5("BTCUSDZ23")

	// Spot

	SymbolV5ETHUSDC = SymbolV5("ETHUSDC")
)

// TriggerDirection :
type TriggerDirection int

const (
	// TriggerDirectionRise : triggered when market price rises
	TriggerDirectionRise = TriggerDirection(1)
	// TriggerDirectionFall : triggered when market price falls
	TriggerDirectionFall = TriggerDirection(2)
)

// IsLeverage : Valid for spot only
type IsLeverage int

const (
	// IsLeverageFalse : false then spot trading
	IsLeverageFalse = IsLeverage(0)
	// IsLeverageTrue : true then margin trading
	IsLeverageTrue = IsLeverage(1)
)

// OrderFilter :
type OrderFilter string

const (
	// OrderFilterOrder :
	OrderFilterOrder = OrderFilter("Order")
	// OrderFilterStopOrder :
	OrderFilterStopOrder = OrderFilter("StopOrder")
	// OrderFilterTpSlOrder :
	OrderFilterTpSlOrder = OrderFilter("tpslOrder")
	// OrderFilterOcoOrder : spot only
	OrderFilterOcoOrder = OrderFilter("OcoOrder")
	// OrderFilterBidirectionalTpSlOrder : spot only
	OrderFilterBidirectionalTpSlOrder = OrderFilter("BidirectionalTpslOrder")
	// OrderFilterOpenOrder : linear and inverse only
	OrderFilterOpenOrder = OrderFilter("OpenOrder")
)

// StopOrderTypeV5 :
type StopOrderTypeV5 string

const (
	// StopOrderTypeV5TakeProfit :
	StopOrderTypeV5TakeProfit = StopOrderTypeV5("TakeProfit")
	// StopOrderTypeV5StopLoss :
	StopOrderTypeV5StopLoss = StopOrderTypeV5("StopLoss")
	// StopOrderTypeV5TrailingStop :
	StopOrderTypeV5TrailingStop = StopOrderTypeV5("TrailingStop")
	// StopOrderTypeV5Stop :
	StopOrderTypeV5Stop = StopOrderTypeV5("Stop")
	// StopOrderTypeV5PartialTakeProfit :
	StopOrderTypeV5PartialTakeProfit = StopOrderTypeV5("PartialTakeProfit")
	// StopOrderTypeV5PartialStopLoss :
	StopOrderTypeV5PartialStopLoss = StopOrderTypeV5("PartialStopLoss")
	// StopOrderTypeV5TpSlOrder : spot TP/SL order
	StopOrderTypeV5TpSlOrder = StopOrderTypeV5("tpslOrder")
	// StopOrderTypeV5OcoOrder : spot OCO order
	StopOrderTypeV5OcoOrder = StopOrderTypeV5("OcoOrder")
	// StopOrderTypeV5MmRateClose : set on web or app to close the position by MMR
	StopOrderTypeV5MmRateClose = StopOrderTypeV5("MmRateClose")
	// StopOrderTypeV5BidirectionalTpSlOrder : spot bidirectional TP/SL order
	StopOrderTypeV5BidirectionalTpSlOrder = StopOrderTypeV5("BidirectionalTpslOrder")
)

// TriggerBy :
type TriggerBy string

const (
	// TriggerByLastPrice :
	TriggerByLastPrice = TriggerBy("LastPrice")
	// TriggerByIndexPrice :
	TriggerByIndexPrice = TriggerBy("IndexPrice")
	// TriggerByMarkPrice :
	TriggerByMarkPrice = TriggerBy("MarkPrice")
)

// PositionIdx :
type PositionIdx int

// PositionIdx :
const (
	PositionIdxOneWay    = PositionIdx(0)
	PositionIdxHedgeBuy  = PositionIdx(1)
	PositionIdxHedgeSell = PositionIdx(2)
)

// ContractType :
type ContractType string

// ContractType :
const (
	ContractTypeInversePerpetual = ContractType("InversePerpetual")
	ContractTypeLinearPerpetual  = ContractType("LinearPerpetual")
	ContractTypeInverseFutures   = ContractType("InverseFutures")
	ContractTypeLinearFutures    = ContractType("LinearFutures")
)

// InstrumentStatus :
type InstrumentStatus string

// InstrumentStatus :
const (
	// InstrumentStatusTrading :
	InstrumentStatusTrading = InstrumentStatus("Trading")
	// InstrumentStatusClosed :
	InstrumentStatusClosed = InstrumentStatus("Closed")
	// InstrumentStatusPreLaunch : pre-market contract
	InstrumentStatusPreLaunch = InstrumentStatus("PreLaunch")
	// InstrumentStatusPendingOpen : futures that are not open for trading yet
	InstrumentStatusPendingOpen = InstrumentStatus("PendingOpen")
	// InstrumentStatusV5Delivering : InstrumentStatusDelivering is the value of the previous API
	InstrumentStatusV5Delivering = InstrumentStatus("Delivering")

	// InstrumentStatusPending :
	//
	// Deprecated: V5 does not return it. Use InstrumentStatusPreLaunch or InstrumentStatusPendingOpen.
	InstrumentStatusPending = InstrumentStatus("Pending")
	// InstrumentStatusSettling :
	//
	// Deprecated: V5 does not return it. Use InstrumentStatusV5Delivering.
	InstrumentStatusSettling = InstrumentStatus("Settling")
	// InstrumentStatusWaitingOnline :
	//
	// Deprecated: V5 does not return it. Use InstrumentStatusPreLaunch or InstrumentStatusPendingOpen.
	InstrumentStatusWaitingOnline = InstrumentStatus("WAITING_ONLINE")
	// InstrumentStatusOnline :
	//
	// Deprecated: V5 does not return it. Use InstrumentStatusTrading.
	InstrumentStatusOnline = InstrumentStatus("ONLINE")
	// InstrumentStatusDelivering :
	//
	// Deprecated: V5 does not return it. Use InstrumentStatusV5Delivering.
	InstrumentStatusDelivering = InstrumentStatus("DELIVERING")
	// InstrumentStatusOffline :
	//
	// Deprecated: V5 does not return it. Use InstrumentStatusClosed.
	InstrumentStatusOffline = InstrumentStatus("OFFLINE")

	// InstrumentStatusAvailable : spot
	InstrumentStatusAvailable = InstrumentStatus("1")
)

// OptionsType :
type OptionsType string

// OptionsType :
const (
	OptionsTypeCall = OptionsType("Call")
	OptionsTypePut  = OptionsType("Put")
)

// Innovation :
type Innovation string

// Innovation :
const (
	InnovationFalse = Innovation("0")
	InnovationTrue  = Innovation("1")
)

// PositionMode :
type PositionMode int

const (
	// PositionModeMergedSingle :
	PositionModeMergedSingle = PositionMode(0)
	// PositionModeBothSides :
	PositionModeBothSides = PositionMode(3)
)

// PositionMarginMode :
type PositionMarginMode int

const (
	// PositionMarginCross :
	PositionMarginCross = PositionMarginMode(0)
	// PositionMarginIsolated :
	PositionMarginIsolated = PositionMarginMode(1)
)

// ExecTypeV5 :
type ExecTypeV5 string

const (
	// ExecTypeV5Trade :
	ExecTypeV5Trade = ExecTypeV5("Trade")
	// ExecTypeV5AdlTrade : Auto-Deleveraging
	// https://www.bybit.com/en/help-center/article/Auto-Deleveraging-ADL
	ExecTypeV5AdlTrade = ExecTypeV5("AdlTrade")
	// ExecTypeV5Funding : Funding Fee
	// https://www.bybit.com/en/help-center/article/Introduction-to-Funding-Rate
	ExecTypeV5Funding = ExecTypeV5("Funding")
	// ExecTypeV5BustTrade : Takeover liquidation
	ExecTypeV5BustTrade = ExecTypeV5("BustTrade")
	// ExecTypeV5Delivery : USDC futures delivery; Position closed by contract delisted
	ExecTypeV5Delivery = ExecTypeV5("Delivery")
	// ExecTypeV5SessionSettlePnL :
	ExecTypeV5SessionSettlePnL = ExecTypeV5("SessionSettlePnL")
	// ExecTypeV5Settle :
	ExecTypeV5Settle = ExecTypeV5("Settle")
	// ExecTypeV5BlockTrade :
	ExecTypeV5BlockTrade = ExecTypeV5("BlockTrade")
	// ExecTypeV5MovePosition :
	ExecTypeV5MovePosition = ExecTypeV5("MovePosition")
	// ExecTypeV5FutureSpread : Spread leg execution
	ExecTypeV5FutureSpread = ExecTypeV5("FutureSpread")
	// ExecTypeV5ForwardSplitSettle : Forward stock split, settlement of the existing position
	ExecTypeV5ForwardSplitSettle = ExecTypeV5("ForwardSplitSettle")
	// ExecTypeV5ForwardSplitOpen : Forward stock split, opening of the new position
	ExecTypeV5ForwardSplitOpen = ExecTypeV5("ForwardSplitOpen")
	// ExecTypeV5ReverseSplitSettle : Reverse stock split, settlement of the existing position
	ExecTypeV5ReverseSplitSettle = ExecTypeV5("ReverseSplitSettle")
	// ExecTypeV5ReverseSplitOpen : Reverse stock split, opening of the new position
	ExecTypeV5ReverseSplitOpen = ExecTypeV5("ReverseSplitOpen")
	// ExecTypeV5UNKNOWN : May be returned by a classic account. Cannot query by this type
	ExecTypeV5UNKNOWN = ExecTypeV5("UNKNOWN")
)

// TransferStatusV5 :
type TransferStatusV5 string

const (
	// TransferStatusV5SUCCESS :
	TransferStatusV5SUCCESS = TransferStatusV5("SUCCESS")
	// TransferStatusV5PENDING :
	TransferStatusV5PENDING = TransferStatusV5("PENDING")
	// TransferStatusV5FAILED :
	TransferStatusV5FAILED = TransferStatusV5("FAILED")
)

// AccountTypeV5 :
type AccountTypeV5 string

const (
	// AccountTypeV5CONTRACT
	// Classic: Derivatives Account
	// UTA: 	Inverse Derivatives Account
	//
	// Deprecated: classic accounts and UTA 1.0 were switched off on 2025-11-03. Use AccountTypeV5UNIFIED or AccountTypeV5FUND.
	AccountTypeV5CONTRACT = AccountTypeV5("CONTRACT")
	// AccountTypeV5SPOT
	// Classic: Spot Account
	//
	// Deprecated: classic accounts and UTA 1.0 were switched off on 2025-11-03. Use AccountTypeV5UNIFIED or AccountTypeV5FUND.
	AccountTypeV5SPOT = AccountTypeV5("SPOT")
	// AccountTypeV5INVESTMENT
	// Classic: ByFi Account
	//
	// Deprecated: this service is now offline. Use AccountTypeV5UNIFIED or AccountTypeV5FUND.
	AccountTypeV5INVESTMENT = AccountTypeV5("INVESTMENT")
	// AccountTypeV5OPTION
	// Classic: USDC Derivatives
	//
	// Deprecated: classic accounts and UTA 1.0 were switched off on 2025-11-03. Use AccountTypeV5UNIFIED or AccountTypeV5FUND.
	AccountTypeV5OPTION = AccountTypeV5("OPTION")
	// AccountTypeV5UNIFIED
	// UTA: Unified Trading Account
	AccountTypeV5UNIFIED = AccountTypeV5("UNIFIED")
	// AccountTypeV5FUND
	// Classic: Funding Account
	// UTA: 	Funding Account
	AccountTypeV5FUND = AccountTypeV5("FUND")
	// AccountTypeV5EARN : earn account, for SetDepositAccount only
	AccountTypeV5EARN = AccountTypeV5("EARN")
)

// WithdrawAccountTypeV5 : wallet to withdraw from
type WithdrawAccountTypeV5 string

const (
	// WithdrawAccountTypeV5FUND : Funding wallet
	WithdrawAccountTypeV5FUND = WithdrawAccountTypeV5("FUND")
	// WithdrawAccountTypeV5UTA : the funds are moved to the Funding wallet first
	WithdrawAccountTypeV5UTA = WithdrawAccountTypeV5("UTA")
	// WithdrawAccountTypeV5EARN : some coins can not be withdrawn from the Earn account
	WithdrawAccountTypeV5EARN = WithdrawAccountTypeV5("EARN")
	// WithdrawAccountTypeV5Combo : takes from Funding first, then from UTA and Earn
	WithdrawAccountTypeV5Combo = WithdrawAccountTypeV5("FUND,UTA,EARN")
)

// UnifiedMarginStatus :
type UnifiedMarginStatus int

const (
	// UnifiedMarginStatusRegular : Regular account
	UnifiedMarginStatusRegular = UnifiedMarginStatus(1)
	// UnifiedMarginStatusUnifiedMargin : Unified margin account, it only trades linear perpetual and options.
	//
	// Deprecated: Is not used anymore - Please ignore
	UnifiedMarginStatusUnifiedMargin = UnifiedMarginStatus(2)
	// UnifiedMarginStatusUnifiedTrade : Unified trading account 1.0
	UnifiedMarginStatusUnifiedTrade = UnifiedMarginStatus(3)
	// UnifiedMarginStatusUTAPro : Unified trading account 1.0 (pro version)
	UnifiedMarginStatusUTAPro = UnifiedMarginStatus(4)
	// UnifiedMarginStatusUTAv2 : Unified trading account 2.0
	UnifiedMarginStatusUTAv2 = UnifiedMarginStatus(5)
	// UnifiedMarginStatusUTAv2Pro : Unified trading account 2.0 (pro version)
	UnifiedMarginStatusUTAv2Pro = UnifiedMarginStatus(6)
)

// TransactionLogTypeV5 :
type TransactionLogTypeV5 string

const (
	TransactionLogTypeV5TRANSFERIN                           = TransactionLogTypeV5("TRANSFER_IN")
	TransactionLogTypeV5TRANSFEROUT                          = TransactionLogTypeV5("TRANSFER_OUT")
	TransactionLogTypeV5TRADE                                = TransactionLogTypeV5("TRADE")
	TransactionLogTypeV5SETTLEMENT                           = TransactionLogTypeV5("SETTLEMENT")
	TransactionLogTypeV5DELIVERY                             = TransactionLogTypeV5("DELIVERY")
	TransactionLogTypeV5LIQUIDATION                          = TransactionLogTypeV5("LIQUIDATION")
	TransactionLogTypeV5BONUS                                = TransactionLogTypeV5("BONUS")
	TransactionLogTypeV5FEEREFUND                            = TransactionLogTypeV5("FEE_REFUND")
	TransactionLogTypeV5INTEREST                             = TransactionLogTypeV5("INTEREST")
	TransactionLogTypeV5CURRENCYBUY                          = TransactionLogTypeV5("CURRENCY_BUY")
	TransactionLogTypeV5CURRENCYSELL                         = TransactionLogTypeV5("CURRENCY_SELL")
	TransactionLogTypeV5ADL                                  = TransactionLogTypeV5("ADL")
	TransactionLogTypeV5AIRDROP                              = TransactionLogTypeV5("AIRDROP")
	TransactionLogTypeV5BONUSRECOLLECT                       = TransactionLogTypeV5("BONUS_RECOLLECT")
	TransactionLogTypeV5BONUSTRANSFERIN                      = TransactionLogTypeV5("BONUS_TRANSFER_IN")
	TransactionLogTypeV5BONUSTRANSFEROUT                     = TransactionLogTypeV5("BONUS_TRANSFER_OUT")
	TransactionLogTypeV5SPOTREPAYMENTSELL                    = TransactionLogTypeV5("SPOT_REPAYMENT_SELL")
	TransactionLogTypeV5SPOTREPAYMENTBUY                     = TransactionLogTypeV5("SPOT_REPAYMENT_BUY")
	TransactionLogTypeV5FORWARDSPLITSETTLE                   = TransactionLogTypeV5("FORWARD_SPLIT_SETTLE")
	TransactionLogTypeV5FORWARDSPLITOPEN                     = TransactionLogTypeV5("FORWARD_SPLIT_OPEN")
	TransactionLogTypeV5REVERSESPLITSETTLE                   = TransactionLogTypeV5("REVERSE_SPLIT_SETTLE")
	TransactionLogTypeV5REVERSESPLITOPEN                     = TransactionLogTypeV5("REVERSE_SPLIT_OPEN")
	TransactionLogTypeV5BORROW                               = TransactionLogTypeV5("BORROW")
	TransactionLogTypeV5REPAY                                = TransactionLogTypeV5("REPAY")
	TransactionLogTypeV5CONVERT                              = TransactionLogTypeV5("CONVERT")
	TransactionLogTypeV5EARNINGREDEMPTIONSELL                = TransactionLogTypeV5("EARNING_REDEMPTION_SELL")
	TransactionLogTypeV5EARNINGREDEMPTIONBUY                 = TransactionLogTypeV5("EARNING_REDEMPTION_BUY")
	TransactionLogTypeV5FLOATINGTOFIXEDBORROW                = TransactionLogTypeV5("FLOATING_TO_FIXED_BORROW")
	TransactionLogTypeV5FLOATINGTOFIXEDREPAY                 = TransactionLogTypeV5("FLOATING_TO_FIXED_REPAY")
	TransactionLogTypeV5CUSTODYNETWORKFEE                    = TransactionLogTypeV5("CUSTODY_NETWORK_FEE")
	TransactionLogTypeV5CUSTODYSETTLEFEE                     = TransactionLogTypeV5("CUSTODY_SETTLE_FEE")
	TransactionLogTypeV5CUSTODYLOCK                          = TransactionLogTypeV5("CUSTODY_LOCK")
	TransactionLogTypeV5CUSTODYUNLOCK                        = TransactionLogTypeV5("CUSTODY_UNLOCK")
	TransactionLogTypeV5CUSTODYUNLOCKREFUND                  = TransactionLogTypeV5("CUSTODY_UNLOCK_REFUND")
	TransactionLogTypeV5LOANSBORROWFUNDS                     = TransactionLogTypeV5("LOANS_BORROW_FUNDS")
	TransactionLogTypeV5LOANSPLEDGEASSET                     = TransactionLogTypeV5("LOANS_PLEDGE_ASSET")
	TransactionLogTypeV5FIXEDSAVINGPRINCIPALREDEMPTION       = TransactionLogTypeV5("FIXED_SAVING_PRINCIPAL_REDEMPTION")
	TransactionLogTypeV5FLEXIBLESTAKINGSUBSCRIPTION          = TransactionLogTypeV5("FLEXIBLE_STAKING_SUBSCRIPTION")
	TransactionLogTypeV5FLEXIBLESTAKINGREDEMPTION            = TransactionLogTypeV5("FLEXIBLE_STAKING_REDEMPTION")
	TransactionLogTypeV5FIXEDSTAKINGSUBSCRIPTION             = TransactionLogTypeV5("FIXED_STAKING_SUBSCRIPTION")
	TransactionLogTypeV5FLEXIBLESTAKINGREFUND                = TransactionLogTypeV5("FLEXIBLE_STAKING_REFUND")
	TransactionLogTypeV5FIXEDSTAKINGREFUND                   = TransactionLogTypeV5("FIXED_STAKING_REFUND")
	TransactionLogTypeV5PEFTRANSFERIN                        = TransactionLogTypeV5("PEF_TRANSFER_IN")
	TransactionLogTypeV5PEFTRANSFEROUT                       = TransactionLogTypeV5("PEF_TRANSFER_OUT")
	TransactionLogTypeV5PEFPROFITSHARE                       = TransactionLogTypeV5("PEF_PROFIT_SHARE")
	TransactionLogTypeV5ONCHAINEARNSUBSCRIPTION              = TransactionLogTypeV5("ONCHAINEARN_SUBSCRIPTION")
	TransactionLogTypeV5ONCHAINEARNREDEMPTION                = TransactionLogTypeV5("ONCHAINEARN_REDEMPTION")
	TransactionLogTypeV5ONCHAINEARNREFUND                    = TransactionLogTypeV5("ONCHAINEARN_REFUND")
	TransactionLogTypeV5STRUCTUREPRODUCTSUBSCRIPTION         = TransactionLogTypeV5("STRUCTURE_PRODUCT_SUBSCRIPTION")
	TransactionLogTypeV5STRUCTUREPRODUCTREFUND               = TransactionLogTypeV5("STRUCTURE_PRODUCT_REFUND")
	TransactionLogTypeV5CLASSICWEALTHMANAGEMENTSUBSCRIPTION  = TransactionLogTypeV5("CLASSIC_WEALTH_MANAGEMENT_SUBSCRIPTION")
	TransactionLogTypeV5PREMIMUMWEALTHMANAGEMENTSUBSCRIPTION = TransactionLogTypeV5("PREMIMUM_WEALTH_MANAGEMENT_SUBSCRIPTION")
	TransactionLogTypeV5PREMIMUMWEALTHMANAGEMENTREFUND       = TransactionLogTypeV5("PREMIMUM_WEALTH_MANAGEMENT_REFUND")
	TransactionLogTypeV5LIQUIDITYMININGSUBSCRIPTION          = TransactionLogTypeV5("LIQUIDITY_MINING_SUBSCRIPTION")
	TransactionLogTypeV5LIQUIDITYMININGREFUND                = TransactionLogTypeV5("LIQUIDITY_MINING_REFUND")
	TransactionLogTypeV5PWMSUBSCRIPTION                      = TransactionLogTypeV5("PWM_SUBSCRIPTION")
	TransactionLogTypeV5PWMREFUND                            = TransactionLogTypeV5("PWM_REFUND")
	TransactionLogTypeV5BYUSDTMINT                           = TransactionLogTypeV5("BYUSDT_MINT")
	TransactionLogTypeV5BYUSDTREDEMPTION                     = TransactionLogTypeV5("BYUSDT_REDEMPTION")
	TransactionLogTypeV5BYUSDTINTEREST                       = TransactionLogTypeV5("BYUSDT_INTEREST")
	TransactionLogTypeV5PRINCIPALREPAYMENTINSLOAN            = TransactionLogTypeV5("PRINCIPAL_REPAYMENT_INS_LOAN")
	TransactionLogTypeV5INSTITUTIONLOANTRANSFEROUT           = TransactionLogTypeV5("INSTITUTION_LOAN_TRANSFER_OUT")
	TransactionLogTypeV5INSTITUTIONLOANWITHOUTWITHDRAW       = TransactionLogTypeV5("INSTITUTION_LOAN_WITHOUT_WITHDRAW")
	TransactionLogTypeV5STOCKTRADEBUY                        = TransactionLogTypeV5("STOCK_TRADE_BUY")
	TransactionLogTypeV5STOCKTRADEREFUND                     = TransactionLogTypeV5("STOCK_TRADE_REFUND")
	TransactionLogTypeV5STOCKTRADESELL                       = TransactionLogTypeV5("STOCK_TRADE_SELL")
	TransactionLogTypeV5STOCKCORPORATEACTIONDIVIDEND         = TransactionLogTypeV5("STOCK_CORPORATE_ACTION_DIVIDEND")
	TransactionLogTypeV5STOCKADRFEE                          = TransactionLogTypeV5("STOCK_ADR_FEE")
)

// InternalDepositStatusV5 :
type InternalDepositStatusV5 int

const (
	InternalDepositStatusV5Processing = InternalDepositStatusV5(1)
	InternalDepositStatusV5Success    = InternalDepositStatusV5(2)
	InternalDepositStatusV5Failed     = InternalDepositStatusV5(3)
)

// DepositStatusV5 :
type DepositStatusV5 int

const (
	DepositStatusV5Unknown       = DepositStatusV5(0)
	DepositStatusV5ToBeConfirmed = DepositStatusV5(1)
	DepositStatusV5Processing    = DepositStatusV5(2)
	DepositStatusV5Success       = DepositStatusV5(3)
	DepositStatusV5Failed        = DepositStatusV5(4)

	// DepositStatusV5RollbackProcessing : A blockchain rollback occurred after the deposit had been credited
	DepositStatusV5RollbackProcessing = DepositStatusV5(7)
	// DepositStatusV5PendingCredit : Pending to be credited to the funding pool
	DepositStatusV5PendingCredit = DepositStatusV5(10011)
	// DepositStatusV5Credited : Credited to the funding pool
	DepositStatusV5Credited = DepositStatusV5(10012)
	// DepositStatusV5RolledBack : The deposit has been reversed and the funds have been deducted
	DepositStatusV5RolledBack = DepositStatusV5(70011)
	// DepositStatusV5RollbackSuccess : The deposit remains valid after the rollback review
	DepositStatusV5RollbackSuccess = DepositStatusV5(70012)
	// DepositStatusV5RollbackFailed : The rollback was not processed automatically and waits for a manual review
	DepositStatusV5RollbackFailed = DepositStatusV5(70013)
)

type WithdrawTypeV5 int

const (
	WithdrawTypeOnChain  = WithdrawTypeV5(0)
	WithdrawTypeOffChain = WithdrawTypeV5(1)
	WithdrawTypeAll      = WithdrawTypeV5(2)
)

type WithdrawStatusV5 string

const (
	WithdrawStatusV5SecurityCheck       = WithdrawStatusV5("SecurityCheck")
	WithdrawStatusV5Pending             = WithdrawStatusV5("Pending")
	WithdrawStatusV5Success             = WithdrawStatusV5("success")
	WithdrawStatusV5CancelByUser        = WithdrawStatusV5("CancelByUser")
	WithdrawStatusV5Reject              = WithdrawStatusV5("Reject")
	WithdrawStatusV5Fail                = WithdrawStatusV5("Fail")
	WithdrawStatusV5BlockchainConfirmed = WithdrawStatusV5("BlockchainConfirmed")

	WithdrawStatusV5MoreInformationRequired = WithdrawStatusV5("MoreInformationRequired")
	WithdrawStatusV5Unknown                 = WithdrawStatusV5("Unknown")

	// Bybit Turkey only. The spelling of Rfunding is the one of Bybit

	WithdrawStatusV5HighValueReviewPending           = WithdrawStatusV5("HighValueReviewPending")
	WithdrawStatusV5HighValueReviewEDDSubmission     = WithdrawStatusV5("HighValueReviewEDDSubmission")
	WithdrawStatusV5HighValueReviewRejected          = WithdrawStatusV5("HighValueReviewRejected")
	WithdrawStatusV5HighValueReviewRejectedRefunding = WithdrawStatusV5("HighValueReviewRejectedRfunding")
	WithdrawStatusV5HighValueReviewRejectedRefunded  = WithdrawStatusV5("HighValueReviewRejectedRefunded")
)

type IsLowestRisk int

const (
	IsLowestRiskFalse = IsLowestRisk(0)
	IsLowestRiskTrue  = IsLowestRisk(1)
)

// CopyTradingSupport : Indicates whether the trading pair supports copy trading and for which account types
type CopyTradingSupport string

const (
	// CopyTradingSupportNone : Regardless of normal account or UTA account, this trading pair does not support copy trading
	CopyTradingSupportNone = CopyTradingSupport("none")
	// CopyTradingSupportBoth : For both normal account and UTA account, this trading pair supports copy trading
	CopyTradingSupportBoth = CopyTradingSupport("both")
	// CopyTradingSupportUtaOnly : Only for UTA account, this trading pair supports copy trading
	CopyTradingSupportUtaOnly = CopyTradingSupport("utaOnly")
	// CopyTradingSupportNormalOnly : Only for normal account, this trading pair supports copy trading
	CopyTradingSupportNormalOnly = CopyTradingSupport("normalOnly")
)

// SlippageToleranceType : Slippage tolerance type for market orders
type SlippageToleranceType string

const (
	// SlippageToleranceTypeTickSize : The highest price of Buy order = ask1 + slippageTolerance x tickSize; the lowest price of Sell order = bid1 - slippageTolerance x tickSize
	SlippageToleranceTypeTickSize = SlippageToleranceType("TickSize")
	// SlippageToleranceTypePercent : The highest price of Buy order = ask1 x (1 + slippageTolerance x 0.01); the lowest price of Sell order = bid1 x (1 - slippageTolerance x 0.01)
	SlippageToleranceTypePercent = SlippageToleranceType("Percent")
)

// CollateralSwitchV5 :
type CollateralSwitchV5 string

const (
	CollateralSwitchV5On  = CollateralSwitchV5("ON")
	CollateralSwitchV5Off = CollateralSwitchV5("OFF")
)

// AdlRankIndicator : Auto-deleverage rank indicator
type AdlRankIndicator int

const (
	AdlRankIndicator0 = AdlRankIndicator(0) // default value of empty position
	AdlRankIndicator1 = AdlRankIndicator(1)
	AdlRankIndicator2 = AdlRankIndicator(2)
	AdlRankIndicator3 = AdlRankIndicator(3)
	AdlRankIndicator4 = AdlRankIndicator(4)
	AdlRankIndicator5 = AdlRankIndicator(5)
)

// CreateTypeV5 : Order create type. Spot does not have it
type CreateTypeV5 string

const (
	// CreateTypeV5CreateByUser :
	CreateTypeV5CreateByUser = CreateTypeV5("CreateByUser")
	// CreateTypeV5CreateByAdminClosing :
	CreateTypeV5CreateByAdminClosing = CreateTypeV5("CreateByAdminClosing")
	// CreateTypeV5CreateBySettle : USDC Futures delivery; position closed as a result of the delisting of a contract
	CreateTypeV5CreateBySettle = CreateTypeV5("CreateBySettle")
	// CreateTypeV5CreateByStopOrder : Futures conditional order
	CreateTypeV5CreateByStopOrder = CreateTypeV5("CreateByStopOrder")
	// CreateTypeV5CreateByTakeProfit : Futures take profit order
	CreateTypeV5CreateByTakeProfit = CreateTypeV5("CreateByTakeProfit")
	// CreateTypeV5CreateByPartialTakeProfit : Futures partial take profit order
	CreateTypeV5CreateByPartialTakeProfit = CreateTypeV5("CreateByPartialTakeProfit")
	// CreateTypeV5CreateByStopLoss : Futures stop loss order
	CreateTypeV5CreateByStopLoss = CreateTypeV5("CreateByStopLoss")
	// CreateTypeV5CreateByPartialStopLoss : Futures partial stop loss order
	CreateTypeV5CreateByPartialStopLoss = CreateTypeV5("CreateByPartialStopLoss")
	// CreateTypeV5CreateByTrailingStop : Futures trailing stop order
	CreateTypeV5CreateByTrailingStop = CreateTypeV5("CreateByTrailingStop")
	// CreateTypeV5CreateByTrailingProfit : Futures trailing take profit order
	CreateTypeV5CreateByTrailingProfit = CreateTypeV5("CreateByTrailingProfit")
	// CreateTypeV5CreateByLiq : Laddered liquidation to reduce the required maintenance margin
	CreateTypeV5CreateByLiq = CreateTypeV5("CreateByLiq")
	// CreateTypeV5CreateByTakeOverPassThrough : If the position is still subject to liquidation (i.e., does not meet the required maintenance margin level), the position shall be taken over by the liquidation engine and closed at the bankruptcy price.
	CreateTypeV5CreateByTakeOverPassThrough = CreateTypeV5("CreateByTakeOver_PassThrough")
	// CreateTypeV5CreateByAdlPassThrough : Auto-Deleveraging(ADL)
	CreateTypeV5CreateByAdlPassThrough = CreateTypeV5("CreateByAdl_PassThrough")
	// CreateTypeV5CreateByBlockPassThrough : Order placed via Paradigm
	CreateTypeV5CreateByBlockPassThrough = CreateTypeV5("CreateByBlock_PassThrough")
	// CreateTypeV5CreateByBlockTradeMovePositionPassThrough : Order created by move position
	CreateTypeV5CreateByBlockTradeMovePositionPassThrough = CreateTypeV5("CreateByBlockTradeMovePosition_PassThrough")
	// CreateTypeV5CreateByChaseOrder : Chase limit order
	CreateTypeV5CreateByChaseOrder = CreateTypeV5("CreateByChaseOrder")
	// CreateTypeV5CreateByFGridBot : Order created via grid bot
	CreateTypeV5CreateByFGridBot = CreateTypeV5("CreateByFGridBot")
	// CreateTypeV5CloseByFGridBot : Order closed via grid bot
	CreateTypeV5CloseByFGridBot = CreateTypeV5("CloseByFGridBot")
	// CreateTypeV5CreateByTWAP : Order created by TWAP
	CreateTypeV5CreateByTWAP = CreateTypeV5("CreateByTWAP")
	// CreateTypeV5CreateByMartingaleBot : Order created by Martingale bot
	CreateTypeV5CreateByMartingaleBot = CreateTypeV5("CreateByMartingaleBot")
	// CreateTypeV5CloseByMartingaleBot : Order closed by Martingale bot
	CreateTypeV5CloseByMartingaleBot = CreateTypeV5("CloseByMartingaleBot")
	// CreateTypeV5CreateByIceBerg : Order created by Ice berg strategy
	CreateTypeV5CreateByIceBerg = CreateTypeV5("CreateByIceBerg")
	// CreateTypeV5CreateByBboOrder : BBO order
	CreateTypeV5CreateByBboOrder = CreateTypeV5("CreateByBboOrder")
	// CreateTypeV5CreateByClosing : The close order placed via web or app position area - web/app
	CreateTypeV5CreateByClosing = CreateTypeV5("CreateByClosing")
	// CreateTypeV5CreateByTVSignal : Order created by TV webhook - web/app
	CreateTypeV5CreateByTVSignal = CreateTypeV5("CreateByTVSignal")
	// CreateTypeV5CreateByMmRateClose : Order created by Mm rate close function - web/app
	CreateTypeV5CreateByMmRateClose = CreateTypeV5("CreateByMmRateClose")
	// CreateTypeV5CreateByArbitrage : Order created by arbitrage - web/app
	CreateTypeV5CreateByArbitrage = CreateTypeV5("CreateByArbitrage")
	// CreateTypeV5CreateByDdh : Option dynamic delta hedge order - web/app
	CreateTypeV5CreateByDdh = CreateTypeV5("CreateByDdh")
)

// SymbolTypeV5 : Region or kind of a trading pair
type SymbolTypeV5 string

const (
	// SymbolTypeV5Innovation : linear
	SymbolTypeV5Innovation = SymbolTypeV5("innovation")
	// SymbolTypeV5Adventure : spot
	SymbolTypeV5Adventure = SymbolTypeV5("adventure")
	// SymbolTypeV5XStocks : spot
	SymbolTypeV5XStocks = SymbolTypeV5("xstocks")
	// SymbolTypeV5Commodity : linear
	SymbolTypeV5Commodity = SymbolTypeV5("commodity")
	// SymbolTypeV5Stock : linear
	SymbolTypeV5Stock = SymbolTypeV5("stock")
	// SymbolTypeV5Forex : linear Foreign exchange
	SymbolTypeV5Forex = SymbolTypeV5("forex")
	// SymbolTypeV5Etf : linear ETF
	SymbolTypeV5Etf = SymbolTypeV5("ETF")
	// SymbolTypeV5MStocks : spot
	SymbolTypeV5MStocks = SymbolTypeV5("mstocks")
)

// AuctionPhaseV5 : Phase of pre-market trading
type AuctionPhaseV5 string

const (
	// AuctionPhaseV5NotStarted : Pre-market trading is not started
	AuctionPhaseV5NotStarted = AuctionPhaseV5("NotStarted")
	// AuctionPhaseV5Finished : Pre-market trading is finished
	AuctionPhaseV5Finished = AuctionPhaseV5("Finished")
	// AuctionPhaseV5CallAuction : Auction phase of pre-market trading
	AuctionPhaseV5CallAuction = AuctionPhaseV5("CallAuction")
	// AuctionPhaseV5CallAuctionNoCancel : Auction no cancel phase of pre-market trading
	AuctionPhaseV5CallAuctionNoCancel = AuctionPhaseV5("CallAuctionNoCancel")
	// AuctionPhaseV5CrossMatching : cross matching phase
	AuctionPhaseV5CrossMatching = AuctionPhaseV5("CrossMatching")
	// AuctionPhaseV5ContinuousTrading : Continuous trading phase
	AuctionPhaseV5ContinuousTrading = AuctionPhaseV5("ContinuousTrading")
)

// SmpTypeV5 : Self match prevention type
type SmpTypeV5 string

const (
	// SmpTypeV5None : default
	SmpTypeV5None = SmpTypeV5("None")
	// SmpTypeV5CancelMaker :
	SmpTypeV5CancelMaker = SmpTypeV5("CancelMaker")
	// SmpTypeV5CancelTaker :
	SmpTypeV5CancelTaker = SmpTypeV5("CancelTaker")
	// SmpTypeV5CancelBoth :
	SmpTypeV5CancelBoth = SmpTypeV5("CancelBoth")
)

// CancelTypeV5 : Order cancel type
type CancelTypeV5 string

const (
	// CancelTypeV5CancelByUser :
	CancelTypeV5CancelByUser = CancelTypeV5("CancelByUser")
	// CancelTypeV5CancelByReduceOnly : cancelled by reduceOnly
	CancelTypeV5CancelByReduceOnly = CancelTypeV5("CancelByReduceOnly")
	// CancelTypeV5CancelByPrepareLiq : cancelled in order to attempt liquidation prevention by freeing up margin
	CancelTypeV5CancelByPrepareLiq = CancelTypeV5("CancelByPrepareLiq")
	// CancelTypeV5CancelAllBeforeLiq : cancelled in order to attempt liquidation prevention by freeing up margin
	CancelTypeV5CancelAllBeforeLiq = CancelTypeV5("CancelAllBeforeLiq")
	// CancelTypeV5CancelByPrepareAdl : cancelled due to ADL
	CancelTypeV5CancelByPrepareAdl = CancelTypeV5("CancelByPrepareAdl")
	// CancelTypeV5CancelAllBeforeAdl : cancelled due to ADL
	CancelTypeV5CancelAllBeforeAdl = CancelTypeV5("CancelAllBeforeAdl")
	// CancelTypeV5CancelByAdmin :
	CancelTypeV5CancelByAdmin = CancelTypeV5("CancelByAdmin")
	// CancelTypeV5CancelBySettle : cancelled due to delisting contract
	CancelTypeV5CancelBySettle = CancelTypeV5("CancelBySettle")
	// CancelTypeV5CancelByTpSlTsClear : TP/SL order cancelled when the position is cleared
	CancelTypeV5CancelByTpSlTsClear = CancelTypeV5("CancelByTpSlTsClear")
	// CancelTypeV5CancelBySmp : cancelled by SMP
	CancelTypeV5CancelBySmp = CancelTypeV5("CancelBySmp")
	// CancelTypeV5CancelByDCP : cancelled by DCP triggering
	CancelTypeV5CancelByDCP = CancelTypeV5("CancelByDCP")
	// CancelTypeV5CancelByOCOTpCanceledBySlTriggered : The take profit order was canceled due to the triggering of the stop loss
	CancelTypeV5CancelByOCOTpCanceledBySlTriggered = CancelTypeV5("CancelByOCOTpCanceledBySlTriggered")
	// CancelTypeV5CancelByOCOSlCanceledByTpTriggered : The stop loss order was canceled due to the triggering of the take profit
	CancelTypeV5CancelByOCOSlCanceledByTpTriggered = CancelTypeV5("CancelByOCOSlCanceledByTpTriggered")
	// CancelTypeV5CancelByCannotAffordOrderCost :
	CancelTypeV5CancelByCannotAffordOrderCost = CancelTypeV5("CancelByCannotAffordOrderCost")
	// CancelTypeV5CancelByPmTrialMmOverEquity :
	CancelTypeV5CancelByPmTrialMmOverEquity = CancelTypeV5("CancelByPmTrialMmOverEquity")
	// CancelTypeV5CancelByAccountBlocking :
	CancelTypeV5CancelByAccountBlocking = CancelTypeV5("CancelByAccountBlocking")
	// CancelTypeV5CancelByDelivery :
	CancelTypeV5CancelByDelivery = CancelTypeV5("CancelByDelivery")
	// CancelTypeV5CancelByMmpTriggered :
	CancelTypeV5CancelByMmpTriggered = CancelTypeV5("CancelByMmpTriggered")
	// CancelTypeV5CancelByCrossSelfMuch :
	CancelTypeV5CancelByCrossSelfMuch = CancelTypeV5("CancelByCrossSelfMuch")
	// CancelTypeV5CancelByCrossReachMaxTradeNum :
	CancelTypeV5CancelByCrossReachMaxTradeNum = CancelTypeV5("CancelByCrossReachMaxTradeNum")
)

// RejectReasonV5 : Order reject reason
type RejectReasonV5 string

const (
	// RejectReasonV5NoError :
	RejectReasonV5NoError = RejectReasonV5("EC_NoError")
	// RejectReasonV5Others :
	RejectReasonV5Others = RejectReasonV5("EC_Others")
	// RejectReasonV5UnknownMessageType :
	RejectReasonV5UnknownMessageType = RejectReasonV5("EC_UnknownMessageType")
	// RejectReasonV5MissingClOrdID :
	RejectReasonV5MissingClOrdID = RejectReasonV5("EC_MissingClOrdID")
	// RejectReasonV5MissingOrigClOrdID :
	RejectReasonV5MissingOrigClOrdID = RejectReasonV5("EC_MissingOrigClOrdID")
	// RejectReasonV5ClOrdIDOrigClOrdIDAreTheSame :
	RejectReasonV5ClOrdIDOrigClOrdIDAreTheSame = RejectReasonV5("EC_ClOrdIDOrigClOrdIDAreTheSame")
	// RejectReasonV5DuplicatedClOrdID :
	RejectReasonV5DuplicatedClOrdID = RejectReasonV5("EC_DuplicatedClOrdID")
	// RejectReasonV5OrigClOrdIDDoesNotExist :
	RejectReasonV5OrigClOrdIDDoesNotExist = RejectReasonV5("EC_OrigClOrdIDDoesNotExist")
	// RejectReasonV5TooLateToCancel :
	RejectReasonV5TooLateToCancel = RejectReasonV5("EC_TooLateToCancel")
	// RejectReasonV5UnknownOrderType :
	RejectReasonV5UnknownOrderType = RejectReasonV5("EC_UnknownOrderType")
	// RejectReasonV5UnknownSide :
	RejectReasonV5UnknownSide = RejectReasonV5("EC_UnknownSide")
	// RejectReasonV5UnknownTimeInForce :
	RejectReasonV5UnknownTimeInForce = RejectReasonV5("EC_UnknownTimeInForce")
	// RejectReasonV5WronglyRouted :
	RejectReasonV5WronglyRouted = RejectReasonV5("EC_WronglyRouted")
	// RejectReasonV5MarketOrderPriceIsNotZero :
	RejectReasonV5MarketOrderPriceIsNotZero = RejectReasonV5("EC_MarketOrderPriceIsNotZero")
	// RejectReasonV5LimitOrderInvalidPrice :
	RejectReasonV5LimitOrderInvalidPrice = RejectReasonV5("EC_LimitOrderInvalidPrice")
	// RejectReasonV5NoEnoughQtyToFill :
	RejectReasonV5NoEnoughQtyToFill = RejectReasonV5("EC_NoEnoughQtyToFill")
	// RejectReasonV5NoImmediateQtyToFill : a maker could not be found to fill your order
	RejectReasonV5NoImmediateQtyToFill = RejectReasonV5("EC_NoImmediateQtyToFill")
	// RejectReasonV5PerCancelRequest :
	RejectReasonV5PerCancelRequest = RejectReasonV5("EC_PerCancelRequest")
	// RejectReasonV5MarketOrderCannotBePostOnly :
	RejectReasonV5MarketOrderCannotBePostOnly = RejectReasonV5("EC_MarketOrderCannotBePostOnly")
	// RejectReasonV5PostOnlyWillTakeLiquidity : your post only order would have executed as a taker, and so was rejected
	RejectReasonV5PostOnlyWillTakeLiquidity = RejectReasonV5("EC_PostOnlyWillTakeLiquidity")
	// RejectReasonV5CancelReplaceOrder :
	RejectReasonV5CancelReplaceOrder = RejectReasonV5("EC_CancelReplaceOrder")
	// RejectReasonV5InvalidSymbolStatus :
	RejectReasonV5InvalidSymbolStatus = RejectReasonV5("EC_InvalidSymbolStatus")
	// RejectReasonV5CancelForNoFullFill :
	RejectReasonV5CancelForNoFullFill = RejectReasonV5("EC_CancelForNoFullFill")
	// RejectReasonV5BySelfMatch :
	RejectReasonV5BySelfMatch = RejectReasonV5("EC_BySelfMatch")
	// RejectReasonV5InCallAuctionStatus : used for pre-market order operation, e.g., during 2nd phase of call auction, cancel order is not allowed, when the cancel request is failed to be rejected by trading server, the request will be rejected by matching box finally
	RejectReasonV5InCallAuctionStatus = RejectReasonV5("EC_InCallAuctionStatus")
	// RejectReasonV5QtyCannotBeZero :
	RejectReasonV5QtyCannotBeZero = RejectReasonV5("EC_QtyCannotBeZero")
	// RejectReasonV5MarketOrderNoSupportTIF :
	RejectReasonV5MarketOrderNoSupportTIF = RejectReasonV5("EC_MarketOrderNoSupportTIF")
	// RejectReasonV5ReachMaxTradeNum :
	RejectReasonV5ReachMaxTradeNum = RejectReasonV5("EC_ReachMaxTradeNum")
	// RejectReasonV5InvalidPriceScale :
	RejectReasonV5InvalidPriceScale = RejectReasonV5("EC_InvalidPriceScale")
	// RejectReasonV5BitIndexInvalid :
	RejectReasonV5BitIndexInvalid = RejectReasonV5("EC_BitIndexInvalid")
	// RejectReasonV5StopBySelfMatch :
	RejectReasonV5StopBySelfMatch = RejectReasonV5("EC_StopBySelfMatch")
	// RejectReasonV5InvalidSmpType :
	RejectReasonV5InvalidSmpType = RejectReasonV5("EC_InvalidSmpType")
	// RejectReasonV5CancelByMMP :
	RejectReasonV5CancelByMMP = RejectReasonV5("EC_CancelByMMP")
	// RejectReasonV5InvalidUserType :
	RejectReasonV5InvalidUserType = RejectReasonV5("EC_InvalidUserType")
	// RejectReasonV5InvalidMirrorOid :
	RejectReasonV5InvalidMirrorOid = RejectReasonV5("EC_InvalidMirrorOid")
	// RejectReasonV5InvalidMirrorUID :
	RejectReasonV5InvalidMirrorUID = RejectReasonV5("EC_InvalidMirrorUid")
	// RejectReasonV5EcInvalidQty :
	RejectReasonV5EcInvalidQty = RejectReasonV5("EC_EcInvalidQty")
	// RejectReasonV5InvalidAmount :
	RejectReasonV5InvalidAmount = RejectReasonV5("EC_InvalidAmount")
	// RejectReasonV5LoadOrderCancel :
	RejectReasonV5LoadOrderCancel = RejectReasonV5("EC_LoadOrderCancel")
	// RejectReasonV5MarketQuoteNoSuppSell :
	RejectReasonV5MarketQuoteNoSuppSell = RejectReasonV5("EC_MarketQuoteNoSuppSell")
	// RejectReasonV5DisorderOrderID :
	RejectReasonV5DisorderOrderID = RejectReasonV5("EC_DisorderOrderID")
	// RejectReasonV5InvalidBaseValue :
	RejectReasonV5InvalidBaseValue = RejectReasonV5("EC_InvalidBaseValue")
	// RejectReasonV5LoadOrderCanMatch :
	RejectReasonV5LoadOrderCanMatch = RejectReasonV5("EC_LoadOrderCanMatch")
	// RejectReasonV5SecurityStatusFail :
	RejectReasonV5SecurityStatusFail = RejectReasonV5("EC_SecurityStatusFail")
	// RejectReasonV5ReachRiskPriceLimit :
	RejectReasonV5ReachRiskPriceLimit = RejectReasonV5("EC_ReachRiskPriceLimit")
	// RejectReasonV5OrderNotExist :
	RejectReasonV5OrderNotExist = RejectReasonV5("EC_OrderNotExist")
	// RejectReasonV5CancelByOrderValueZero : order cancelled as its remaining value is zero
	RejectReasonV5CancelByOrderValueZero = RejectReasonV5("EC_CancelByOrderValueZero")
	// RejectReasonV5CancelByMatchValueZero : order cancelled as the order it matched with has a remaining value of zero
	RejectReasonV5CancelByMatchValueZero = RejectReasonV5("EC_CancelByMatchValueZero")
	// RejectReasonV5ReachMarketPriceLimit :
	RejectReasonV5ReachMarketPriceLimit = RejectReasonV5("EC_ReachMarketPriceLimit")
)

// PositionStatusV5 : Position status
type PositionStatusV5 string

const (
	// PositionStatusV5Normal :
	PositionStatusV5Normal = PositionStatusV5("Normal")
	// PositionStatusV5Liq : in the liquidation progress
	PositionStatusV5Liq = PositionStatusV5("Liq")
	// PositionStatusV5Adl : in the auto-deleverage progress
	PositionStatusV5Adl = PositionStatusV5("Adl")
)

// ExtraFeeTypeV5 : Type of an extra fee
type ExtraFeeTypeV5 string

const (
	// ExtraFeeTypeV5Unknown :
	ExtraFeeTypeV5Unknown = ExtraFeeTypeV5("UNKNOWN")
	// ExtraFeeTypeV5Tax : Government tax
	ExtraFeeTypeV5Tax = ExtraFeeTypeV5("TAX")
	// ExtraFeeTypeV5Cfx : Indonesian foreign exchange tax
	ExtraFeeTypeV5Cfx = ExtraFeeTypeV5("CFX")
	// ExtraFeeTypeV5Wht : EU withholding tax
	ExtraFeeTypeV5Wht = ExtraFeeTypeV5("WHT")
	// ExtraFeeTypeV5Gst : Indian GST tax
	ExtraFeeTypeV5Gst = ExtraFeeTypeV5("GST")
	// ExtraFeeTypeV5Vat : ARE VAT tax
	ExtraFeeTypeV5Vat = ExtraFeeTypeV5("VAT")
)

// ExtraFeeSubTypeV5 : Subtype of an extra fee
type ExtraFeeSubTypeV5 string

const (
	// ExtraFeeSubTypeV5Unknown :
	ExtraFeeSubTypeV5Unknown = ExtraFeeSubTypeV5("UNKNOWN")
	// ExtraFeeSubTypeV5TaxPnn : Tax fee, fiat currency to digital currency
	ExtraFeeSubTypeV5TaxPnn = ExtraFeeSubTypeV5("TAX_PNN")
	// ExtraFeeSubTypeV5TaxPph : Tax fee, digital currency to fiat currency
	ExtraFeeSubTypeV5TaxPph = ExtraFeeSubTypeV5("TAX_PPH")
	// ExtraFeeSubTypeV5CfxFiee : CFX fee, fiat currency to digital currency
	ExtraFeeSubTypeV5CfxFiee = ExtraFeeSubTypeV5("CFX_FIEE")
	// ExtraFeeSubTypeV5AutWithholdingTax : EU site withholding tax
	ExtraFeeSubTypeV5AutWithholdingTax = ExtraFeeSubTypeV5("AUT_WITHHOLDING_TAX")
	// ExtraFeeSubTypeV5IndGst : Indian GST tax
	ExtraFeeSubTypeV5IndGst = ExtraFeeSubTypeV5("IND_GST")
	// ExtraFeeSubTypeV5AreVat : ARE VAT tax
	ExtraFeeSubTypeV5AreVat = ExtraFeeSubTypeV5("ARE_VAT")
)

// BboSideTypeV5 : Side of the order book that a BBO order takes its price from
type BboSideTypeV5 string

const (
	// BboSideTypeV5Queue : the same side as the order
	BboSideTypeV5Queue = BboSideTypeV5("Queue")
	// BboSideTypeV5Counterparty : the opposite side
	BboSideTypeV5Counterparty = BboSideTypeV5("Counterparty")
)

// DcpProductV5 : product type of the disconnect cancel all settings
type DcpProductV5 string

const (
	// DcpProductV5Options :
	DcpProductV5Options = DcpProductV5("OPTIONS")
	// DcpProductV5Derivatives :
	DcpProductV5Derivatives = DcpProductV5("DERIVATIVES")
	// DcpProductV5Spot :
	DcpProductV5Spot = DcpProductV5("SPOT")
)

// RepaymentTypeV5 : which liabilities a manual repayment covers
type RepaymentTypeV5 string

const (
	// RepaymentTypeV5All : floating rate first, then fixed rate
	RepaymentTypeV5All = RepaymentTypeV5("ALL")
	// RepaymentTypeV5Fixed : fixed rate only
	RepaymentTypeV5Fixed = RepaymentTypeV5("FIXED")
	// RepaymentTypeV5Flexible : floating rate only
	RepaymentTypeV5Flexible = RepaymentTypeV5("FLEXIBLE")
)

// AssetAccountTypeV5 : account in the asset overview
type AssetAccountTypeV5 string

const (
	// AssetAccountTypeV5Funding :
	AssetAccountTypeV5Funding = AssetAccountTypeV5("FundingAccount")
	// AssetAccountTypeV5Unified :
	AssetAccountTypeV5Unified = AssetAccountTypeV5("UnifiedTradingAccount")
	// AssetAccountTypeV5Earn :
	AssetAccountTypeV5Earn = AssetAccountTypeV5("Earn")
	// AssetAccountTypeV5TradingBot :
	AssetAccountTypeV5TradingBot = AssetAccountTypeV5("TradingBot")
	// AssetAccountTypeV5CopyTrading :
	AssetAccountTypeV5CopyTrading = AssetAccountTypeV5("CopyTrading")
	// AssetAccountTypeV5CryptoLoans :
	AssetAccountTypeV5CryptoLoans = AssetAccountTypeV5("CryptoLoans")
	// AssetAccountTypeV5CryptoLoansLegacy :
	AssetAccountTypeV5CryptoLoansLegacy = AssetAccountTypeV5("CryptoLoans_legacy")
	// AssetAccountTypeV5PayLater : the response example of Bybit has "BybitPayLater" instead
	AssetAccountTypeV5PayLater = AssetAccountTypeV5("PayLater")
	// AssetAccountTypeV5Launchpool :
	AssetAccountTypeV5Launchpool = AssetAccountTypeV5("Launchpool")
	// AssetAccountTypeV5TradFi :
	AssetAccountTypeV5TradFi = AssetAccountTypeV5("TradFi")
	// AssetAccountTypeV5MarginStakedSOL :
	AssetAccountTypeV5MarginStakedSOL = AssetAccountTypeV5("MarginStakedSOL")
	// AssetAccountTypeV5Alpha :
	AssetAccountTypeV5Alpha = AssetAccountTypeV5("Alpha")
)

// ConvertAccountTypeV5 : wallet of a coin conversion
type ConvertAccountTypeV5 string

const (
	// ConvertAccountTypeV5Unified : unified trading account
	ConvertAccountTypeV5Unified = ConvertAccountTypeV5("eb_convert_uta")
	// ConvertAccountTypeV5Funding : funding account
	ConvertAccountTypeV5Funding = ConvertAccountTypeV5("eb_convert_funding")

	// The following types exist in the conversion history only.

	// ConvertAccountTypeV5WebFunding : crypto conversion via web or app
	ConvertAccountTypeV5WebFunding = ConvertAccountTypeV5("funding")
	// ConvertAccountTypeV5WebFundingFiat : fiat conversion via web or app
	ConvertAccountTypeV5WebFundingFiat = ConvertAccountTypeV5("funding_fiat")
	// ConvertAccountTypeV5WebFundingFBTC : FBTC to BTC conversion via web or app
	ConvertAccountTypeV5WebFundingFBTC = ConvertAccountTypeV5("funding_fbtc_convert")
	// ConvertAccountTypeV5WebFundingBlockTrade : block trade conversion via web or app
	ConvertAccountTypeV5WebFundingBlockTrade = ConvertAccountTypeV5("funding_block_trade")
)

// ConvertStatusV5 : status of a coin conversion
type ConvertStatusV5 string

const (
	// ConvertStatusV5Init :
	ConvertStatusV5Init = ConvertStatusV5("init")
	// ConvertStatusV5Processing :
	ConvertStatusV5Processing = ConvertStatusV5("processing")
	// ConvertStatusV5Success :
	ConvertStatusV5Success = ConvertStatusV5("success")
	// ConvertStatusV5Failure :
	ConvertStatusV5Failure = ConvertStatusV5("failure")
	// ConvertStatusV5PartialFulfillment : small balance conversions only
	ConvertStatusV5PartialFulfillment = ConvertStatusV5("partial_fulfillment")
)

// RateLimitBizTypeV5 : product group of an API rate limit
type RateLimitBizTypeV5 string

const (
	// RateLimitBizTypeV5Spot :
	RateLimitBizTypeV5Spot = RateLimitBizTypeV5("SPOT")
	// RateLimitBizTypeV5Derivatives :
	RateLimitBizTypeV5Derivatives = RateLimitBizTypeV5("DERIVATIVES")
	// RateLimitBizTypeV5Options :
	RateLimitBizTypeV5Options = RateLimitBizTypeV5("OPTIONS")
)

// AnnouncementTypeV5 :
type AnnouncementTypeV5 string

const (
	// AnnouncementTypeV5NewCrypto :
	AnnouncementTypeV5NewCrypto = AnnouncementTypeV5("new_crypto")
	// AnnouncementTypeV5LatestBybitNews :
	AnnouncementTypeV5LatestBybitNews = AnnouncementTypeV5("latest_bybit_news")
	// AnnouncementTypeV5Delistings :
	AnnouncementTypeV5Delistings = AnnouncementTypeV5("delistings")
	// AnnouncementTypeV5LatestActivities :
	AnnouncementTypeV5LatestActivities = AnnouncementTypeV5("latest_activities")
	// AnnouncementTypeV5ProductUpdates :
	AnnouncementTypeV5ProductUpdates = AnnouncementTypeV5("product_updates")
	// AnnouncementTypeV5MaintenanceUpdates :
	AnnouncementTypeV5MaintenanceUpdates = AnnouncementTypeV5("maintenance_updates")
	// AnnouncementTypeV5NewFiatListings :
	AnnouncementTypeV5NewFiatListings = AnnouncementTypeV5("new_fiat_listings")
	// AnnouncementTypeV5Other :
	AnnouncementTypeV5Other = AnnouncementTypeV5("other")
)

// ContractGroupV5 : group of contracts in the adlAlert and insurance WebSocket topics
type ContractGroupV5 string

const (
	// ContractGroupV5USDT :
	ContractGroupV5USDT = ContractGroupV5("USDT")
	// ContractGroupV5USDC :
	ContractGroupV5USDC = ContractGroupV5("USDC")
	// ContractGroupV5Inverse :
	ContractGroupV5Inverse = ContractGroupV5("inverse")
)
