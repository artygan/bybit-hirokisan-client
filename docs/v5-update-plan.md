# План оновлення клієнта Bybit V5: етапи 0–6

28 грудня 2026 р.

## Підсумок

Клієнт реалізує 51 із 467 REST endpoint-ів V5. Цей план виправляє наявні методи й додає 124 endpoint-и в основних групах, нові WebSocket-топіки та хости. Окремі продукти (earn, crypto-loan, rfq тощо) описано в [плані додавання нових ендпоінтів](v5-new-endpoints-plan.md).

| Група | Є | Додати | Не додавати |
| --- | --- | --- | --- |
| market | 13 | 11 | `delivery-price` (вимкнено), `rpi_orderbook` (згортають) |
| order | 6 | 6 |  |
| position | 8 | 7 |  |
| execution | 1 | 0 |  |
| account | 7 | 22 | `contract-transaction-log` (застарілий) |
| asset | 12 | 27 | `query-asset-info`, `save-transfer-sub-member` (застарілі) |
| user | 4 | 15 |  |
| spot-margin-trade | 0 | 25 |  |
| apilimit | 0 | 4 |  |
| announcements | 0 | 1 |  |
| pre-upgrade | 0 | 6 |  |

**Джерело:** [офіційна документація Bybit](https://github.com/bybit-exchange/docs), коміт `3c900cd2` від 28.12.2026. Telegram-історію оновлень і changelog використано для дат, вимкнень і ламких змін.

**Перевірено:** `make test` і golangci-lint v1.61 проходять. Дефекти 1 і 2 з етапу 1 відтворено на локальному mock-сервері, решту знайдено читанням коду. Запитів до testnet чи mainnet не було.

**Порядок:** етапи 0 → 1 → 2 → 3 ідуть послідовно. Етапи 4, 5 і 6 після них можна вести паралельно.

**Стан на 28.12.2026:** етапи 0–6 виконано в гілці `feature/v5-update`, зміни описано в [CHANGELOG.md](../CHANGELOG.md). Залишилося:

- прогнати на testnet integration-тести приватних методів і записати їхні golden-файли: публічні вже перевірено, для приватних потрібен дійсний ключ;
- дізнатися з testnet, яке ім'я топіка приходить у повідомленнях категорійних підписок (`order.linear` чи `order`): клієнт приймає обидва;
- додати коди помилок 110140 і 110141, коли Bybit їх опише: у документації їх немає.

## Етап 0. Підготовка

Репозиторій треба привести до чистого стану, щоб кожен наступний PR містив лише свої зміни.

- [x] Закомітити на окремій гілці зміни, які вже лежать у робочій копії: RSA в `hasAuth()`, тег `reduceOnly`, тести, `CLAUDE.md`
- [x] Виконати `gofmt` для `client_web_socket.go`, `rsa_helper.go`, `v5_user_service.go`
- [x] У README виправити шлях `batch-set-collateral` на `set-collateral-switch-batch`
- [x] У README додати в секцію User `create-sub-member`, `create-sub-api`, `query-sub-members`
- [x] Поставити перший git-тег: зараз тегів немає, тож ламкі зміни ні до чого прив'язати

## Етап 1. Виправити те, що не працює

Одинадцять дефектів у наявному коді. Найнебезпечніший – перший: клієнт мовчки губить відмову в авторизації та помилки ордерів на WebSocket Trade.

| № | Проблема | Де | Що зробити |
| --- | --- | --- | --- |
| 1 | WS Trade не бачить помилок: клієнт шукає `success`/`ret_msg`, а біржа надсилає `retCode`/`retMsg` | `v5_ws_trade.go`, `judgeTopic` | Читати `retCode`/`retMsg`; помилку `auth` повертати з `Run()`; відповіді на ордери віддавати в callback (етап 5) |
| 2 | `GetInternalDepositRecords` повертає помилку декодування: `type` – число, у клієнті `string` | `v5_asset_service.go:393` | Змінити тип на `int` |
| 3 | `TimeInForce` має значення `GoodTillCancel`, `ImmediateOrCancel`, `FillOrKill`; V5 описує `GTC`, `IOC`, `FOK` | `enum.go:94` | Додати константи для V5, старі лишити для legacy. Чи приймає сервер старі значення, не перевірено |
| 4 | `Withdraw`: `accountType` обов'язковий, `forceChain` приймає 0/1/2, а в клієнті `bool`; немає `questionnaire` | `v5_asset_service.go:648` | Окремий тип `FUND`/`UTA`/`EARN`, `ForceChain *int`, додати `questionnaire` |
| 5 | `CancelAllOrders` забороняє `orderFilter` поза spot | `v5_order_service.go:330` | Дозволити `Order`, `StopOrder`, `OpenOrder` для linear/inverse і `Order`, `StopOrder` для option; додати `stopOrderType` |
| 6 | `SetTradingStop` не приймає option і не дає виставити лише `trailingStop` | `v5_position_service.go:161` | Послабити валідацію; `tpslMode` зробити обов'язковим |
| 7 | `GetMarkPriceKline` відхиляє option | `v5_market_service.go:170` | Дозволити option |
| 8 | HTTP-помилки: тіло відповіді губиться, `errors.Is(err, ErrBadRequest)` не працює | `client.go:190` | Обгортати через `%w`, додати тіло відповіді в помилку |
| 9 | `V5WebsocketService` не відповідає власному інтерфейсу | `v5_client_web_socket_service.go:8` | Повертати `…ServiceI`, додати compile-time перевірку |
| 10 | `SyncServerTime` ходить на `/v3/public/time` | `time_service.go:28` | Перейти на `/v5/market/time` |
| 11 | З 03.12.2026 `order/history` без `orderStatus` не повертає Cancelled, Rejected, Deactivated | `v5_order_service.go:215` | Описати в коментарі; підтримати кілька статусів через кому |

**Готово, коли:** для кожного виправлення коду є тест, що падає до зміни й проходить після неї.

## Етап 2. Поля та enum в уже реалізованих методах

Зміни переважно адитивні. Кожне нове поле відповіді треба додати і в тіло відповідного тесту, бо `testhelper.Compare` порівнює JSON суворо.

### Параметри запитів

| Група | Метод | Що додати або змінити |
| --- | --- | --- |
| market | instruments-info | `symbolType`, `status` |
| market | historical-volatility | `quoteCoin` |
| market | recent-trade | `symbol` зробити опційним |
| order | create | `bboSideType`, `bboLevel` |
| order | amend | `tpslMode`, `tpLimitPrice`, `slLimitPrice` |
| order | history | `settleCoin` |
| execution | list | `settleCoin` |
| account | transaction-log | `transSubType` |
| asset | deposit/query-record, query-sub-member-record | `id`, `txID` |
| asset | deposit/query-internal-record | `txID` |
| asset | universal-transfer-list | `fromMemberId`, `toMemberId` |
| asset | withdraw/query-record | `txID`; тег `withdrawId` змінити на `withdrawID` |
| asset | query-account-coins-balance | `withBonus` зробити числом |
| user | create-sub-member | `isUta` |
| user | create-sub-api | permissions `Earn`, `FiatBitPay` |

### Поля відповідей REST

| Група | Метод | Що додати |
| --- | --- | --- |
| market | instruments-info, linear/inverse | `symbolId`, `isPLP`, `speedBumpMs`, `upperFundingRate`, `lowerFundingRate`, `displayName`, `fullName`, `marketRegion`, `underlyingTicker`, `tags`, `forbidUplWithdrawal`, `riskParameters`, `isPreListing`, `preListingInfo` |
| market | instruments-info, option | `symbolId`, `displayName`, `priceFilter.tickSizeStep` |
| market | instruments-info, spot | `symbolId`, `symbolType`, `xstockMultiplier`, `stTag`, `riskParameters`, `lotSizeFilter.maxLimitOrderQty`, `lotSizeFilter.maxMarketOrderQty`, `lotSizeFilter.postOnlyMaxLimitOrderSize` |
| market | tickers, linear/inverse | `singleOpenInterest`, `singleOpenInterestValue`, `basis`, `basisRateYear`, `preOpenPrice`, `preQty`, `curPreListingPhase`, `fundingIntervalHour`, `fundingCap` |
| market | orderbook | `seq`, `cts` |
| market | recent-trade | `isRPITrade`, `mP`, `iP`, `mIv`, `iv`, `seq` |
| market | open-interest | `singleOpenInterest` |
| market | risk-limit | `mmDeduction` |
| market | insurance | `symbols` |
| order | realtime, history (`V5GetOrder`) | `parentOrderLinkId`, `blockTradeId`, `isPLP`, `createType`, `marketUnit`, `tpslMode`, `ocoTriggerBy`, `tpLimitPrice`, `slLimitPrice`, `basePrice`, `placeType`, `smpType`, `smpGroup` (рядок), `smpOrderId`, `cumFeeDetail`; лише history: `extraFees`, `rpiTakerAccess`, `rpiMatchedQty` |
| position | list | `breakEvenPrice`, `positionIMByMp`, `positionMMByMp`, `sessionAvgPrice`, `delta`, `gamma`, `vega`, `theta`, `netDeltaRatio`, `openTime` |
| position | closed-pnl | `openFee`, `closeFee`; дозволити category `option` |
| execution | list | `createType`, `execFeeV2`, `seq`, `extraFees` |
| account | info | `isMasterTrader`, `spotHedgingStatus`, `dcpStatus`, `timeWindow`, `smpGroup` |
| account | wallet-balance | `accountIMRateByMp`, `accountMMRateByMp`, `totalInitialMarginByMp`, `totalMaintenanceMarginByMp`; у монети `colRes`, `spotBorrow` |
| account | transaction-log | `id`, `transSubType`, `extraFees`, `displayType` |
| account | collateral-info | `otherBorrowAmount` |
| account | fee-rate | `rpiMakerFeeRate` |
| asset | deposit/query-record, query-sub-member-record | `id`, `requestId`, `batchReleaseLimit`, `depositType`, `fromAddress`, `taxDepositRecordsId`, `taxStatus`, `travelRuleStatus` |
| asset | deposit/query-internal-record | `fromMemberId`, `txID`, `complianceStatus`, `taxDepositRecordsId`, `taxStatus` |
| asset | deposit/query-address | `contractAddress` |
| asset | coin/query-info | `safeConfirmNumber`, `withdrawMax` |
| asset | withdraw/query-record | `tax`, `taxRate`, `taxType` |
| asset | universal-transfer-list | `withdrawReqId`, `depositReqId` |
| user | query-api | `rsaPublicKey`, `isFixApi`, `isMaster`, `parentUid`, `kycLevel`, `kycRegion` |
| user | query-api, permissions | `Earn`, `Affiliate`, `FiatP2P`, `FiatBitPay`, `FiatConvertBroker`, `BitCard`, `ByXPost`, `Compliance`, `FiatGlobalPay` |
| user | create-sub-api, permissions | `Earn`, `Affiliate`, `FiatP2P`, `FiatBitPay`, `FiatConvertBroker` |

### Поля WebSocket

| Топік | Що додати |
| --- | --- |
| order | `parentOrderLinkId`, `isPlp` (у REST `isPLP`), `brokerOrderPrice`, `createType`, `closedPnl`, `feeCurrency`, `ocoTriggerBy`, `marketUnit`, `slippageToleranceType`, `slippageTolerance`, `tpslMode`, `tpLimitPrice`, `slLimitPrice`, `placeType`, `smpType`, `smpGroup`, `smpOrderId`, `cumFeeDetail`, `rpiTakerAccess`, `rpiMatchedQty` |
| position | `breakEvenPrice`, `curRealisedPnl`, `sessionAvgPrice`, `delta`, `gamma`, `vega`, `theta`, `netDeltaRatio`, `adlRankIndicator`, `isReduceOnly`, `openTime`, `seq`, `mmrSysUpdatedTime`, `leverageSysUpdatedTime`, `positionIMByMp`, `positionMMByMp` |
| execution | `createType`, `execPnl`, `extraFees`, `feeCurrency` |
| wallet | `accountIMRateByMp`, `accountMMRateByMp`, `totalInitialMarginByMp`, `totalMaintenanceMarginByMp`, `accountLTV`; у монети `locked`, `spotHedgingQty`, `bonus`, `collateralSwitch`, `marginCollateral`, `colRes`, `spotBorrow`, `free` |
| orderbook | `cts` |
| publicTrade | `id`, `RPI`, `seq`, `mP`, `iP`, `mIv`, `iv` |
| tickers, linear/inverse | `singleOpenInterest`, `singleOpenInterestValue`, `basisRateYear`, `preOpenPrice`, `preQty`, `curPreListingPhase`, `fundingIntervalHour`, `fundingCap` |

### Enum

| Тип | Що додати |
| --- | --- |
| `OrderStatus` | `PartiallyFilledCanceled` |
| `ContractType` | `LinearFutures` |
| `InstrumentStatus` | `PreLaunch`, `PendingOpen`, `Delivering` |
| `MarginMode` | `ISOLATED_MARGIN` |
| `ExecTypeV5` | `ForwardSplitSettle`, `ForwardSplitOpen`, `ReverseSplitSettle`, `ReverseSplitOpen` |
| `DepositStatusV5` | 7, 10011, 10012, 70011, 70012, 70013 |
| `WithdrawStatusV5` | `MoreInformationRequired`, `Unknown`, `HighValueReview*` |
| `TransactionLogTypeV5` | Повний перелік: зараз 11 значень із приблизно 65 |
| Нові типи | `createType`, `symbolType`, `curAuctionPhase`, `smpType`, `stopOrderType`, `cancelType`, `rejectReason`, `positionStatus`, `feeType`, `subFeeType` |
| Коди помилок | 10001, 10006, 10018, 110094, 110119, 110123, 110125, 110140, 110141, 170140, 170355, 170381, 170382, 3100101 |

**Готово, коли:** приклади відповідей з документації для всіх реалізованих методів декодуються без помилок і без втрачених полів.

## Етап 3. Позначити застаріле

Код не видаляти, а додати `// Deprecated:` із назвою заміни. Так чужий код і далі компілюється, а лінтер попереджає про застаріле.

| Що | Чому | Заміна |
| --- | --- | --- |
| WS-топік `liquidation` | Вимкнено 11.09.2025 | `allLiquidation` |
| `/v5/position/switch-isolated` | Сторінка серед застарілих | `/v5/account/set-margin-mode` |
| `/v5/position/set-tpsl-mode` | Сторінка серед застарілих | `tpslMode` у `trading-stop` |
| `/v5/position/set-risk-limit` | Сторінка серед застарілих | Немає |
| `SpotLeverageToken()` | Продукт вимкнено 04.07.2025 | Немає |
| `AccountTypeV5`: `CONTRACT`, `SPOT`, `INVESTMENT`, `OPTION` | Classic і UTA 1.0 вимкнено 03.11.2025 | `UNIFIED`, `FUND` |
| `InstrumentStatus`: `Pending`, `Settling`, `WAITING_ONLINE`, `ONLINE`, `DELIVERING`, `OFFLINE` | Значень немає в документації V5 | `PreLaunch`, `PendingOpen`, `Trading`, `Delivering`, `Closed` |
| `SymbolV5BTCUSDH23` … `Z23` | Контракти 2023 року завершено | Рядок із символом |
| `future_*`, `derivative_*`, `spot_v1*`, `ws_spot_v1*` | Попередні покоління API. Пізніше видалено повністю | Сервіси `V5()` |

## Етап 4. Нові endpoint-и в основних групах

Бракує 124 endpoint-ів. Кожна група – окремий PR; порядок іде від торгівлі до допоміжних даних.

| Порядок | Група | Endpoint-ів |
| --- | --- | --- |
| 1 | order | 6 |
| 2 | position | 7 |
| 3 | market | 11 |
| 4 | account | 22 |
| 5 | spot-margin-trade | 25 |
| 6 | asset | 27 |
| 7 | user | 15 |
| 8 | apilimit, announcements, pre-upgrade | 11 |

### 1. order

| Метод | Шлях | Призначення |
| --- | --- | --- |
| POST | `/v5/order/create-batch` | Створити пакет ордерів |
| POST | `/v5/order/amend-batch` | Змінити пакет ордерів |
| POST | `/v5/order/cancel-batch` | Скасувати пакет ордерів |
| POST | `/v5/order/pre-check` | Перевірити ордер до відправлення |
| GET | `/v5/order/spot-borrow-check` | Квота позики для spot |
| POST | `/v5/order/disconnected-cancel-all` | Скасування ордерів у разі розриву з'єднання (DCP) |

Розмір пакета: option – 5, linear та inverse – 20, spot – 10. Помилки окремих ордерів приходять у `retExtInfo.list`, навіть коли `retCode` дорівнює 0, тож відповідь має їх показувати.

Для DCP `timeWindow` обов'язковий (3–300 с). `product` приймає `OPTIONS` (типове значення), `DERIVATIVES` або `SPOT`.

### 2. position

| Метод | Шлях | Призначення |
| --- | --- | --- |
| POST | `/v5/position/add-margin` | Додати або зменшити маржу |
| POST | `/v5/position/set-auto-add-margin` | Автоматичне додавання маржі |
| POST | `/v5/position/confirm-pending-mmr` | Підтвердити новий risk limit |
| GET | `/v5/position/get-closed-positions` | Закриті позиції option |
| POST | `/v5/position/move-positions` | Перенести позиції між UID |
| GET | `/v5/position/move-history` | Історія перенесень |
| GET | `/v5/position/symbol-info` | Плече за символами |

### 3. market

`/v5/market/delivery-price` додавати не треба: Bybit оголосив його застарілим з 11.12.2025 і замінив на `new-delivery-price`.

| Метод | Шлях | Призначення |
| --- | --- | --- |
| GET | `/v5/market/time` | Час сервера |
| GET | `/v5/market/new-delivery-price` | Історія цін поставки option |
| GET | `/v5/market/account-ratio` | Співвідношення long/short |
| GET | `/v5/market/adlAlert` | Попередження ADL |
| GET | `/v5/market/corporate-action` | Корпоративні події |
| GET | `/v5/market/fee-group-info` | Структура груп комісій |
| GET | `/v5/market/full_orderbook` | Повна книга ордерів |
| GET | `/v5/market/index-price-components` | Складові індексної ціни |
| GET | `/v5/market/instrument-summary` | Зведення за інструментами |
| GET | `/v5/market/option-base-coins` | Базові монети option |
| GET | `/v5/market/price-limit` | Граничні ціни ордерів |

### 4. account

| Метод | Шлях | Призначення |
| --- | --- | --- |
| POST | `/v5/account/set-margin-mode` | Режим маржі |
| POST | `/v5/account/set-hedging-mode` | Хеджування spot |
| POST | `/v5/account/set-delta-mode` | Режим delta neutral |
| POST | `/v5/account/set-limit-px-action` | Поведінка за граничної ціни |
| GET | `/v5/account/user-setting-config` | Торгові налаштування |
| POST | `/v5/account/upgrade-to-uta` | Перехід на Unified Account Pro |
| POST | `/v5/account/borrow` | Взяти позику вручну |
| GET | `/v5/account/borrow-history` | Історія позик |
| POST | `/v5/account/repay` | Погасити позику вручну |
| POST | `/v5/account/quick-repayment` | Погасити заборгованість |
| POST | `/v5/account/no-convert-repay` | Погасити без конвертації активів |
| POST | `/v5/account/mmp-modify` | Налаштувати MMP |
| POST | `/v5/account/mmp-reset` | Скинути MMP |
| GET | `/v5/account/mmp-state` | Стан MMP |
| GET | `/v5/account/query-dcp-info` | Налаштування DCP |
| GET | `/v5/account/smp-group` | Ідентифікатор групи SMP |
| GET | `/v5/account/instruments-info` | Інструменти, доступні акаунту |
| GET | `/v5/account/option-asset-info` | Активи option |
| GET | `/v5/account/pay-info` | Платіжні дані |
| GET | `/v5/account/trade-info-for-analysis` | Торгові дані для аналізу |
| GET | `/v5/account/withdrawal` | Сума, доступна для переказу |
| POST | `/v5/account/demo-apply-money` | Поповнити demo-акаунт |

### 5. spot-margin-trade

Зараз `V5().SpotMarginTrade()` – порожня заглушка, тож групу треба писати з нуля.

| Метод | Шлях | Призначення |
| --- | --- | --- |
| GET | `/v5/spot-margin-trade/state` | Стан і плече |
| POST | `/v5/spot-margin-trade/switch-mode` | Увімкнути або вимкнути маржинальну торгівлю |
| POST | `/v5/spot-margin-trade/set-leverage` | Встановити плече |
| GET | `/v5/spot-margin-trade/data` | Умови маржі за рівнями VIP |
| GET | `/v5/spot-margin-trade/currency-data` | Дані за валютами |
| GET | `/v5/spot-margin-trade/coinstate` | Стан монет |
| GET | `/v5/spot-margin-trade/collateral` | Рівні коефіцієнта застави |
| GET | `/v5/spot-margin-trade/position-tiers` | Рівні позицій |
| GET | `/v5/spot-margin-trade/interest-rate-history` | Історія ставок |
| GET | `/v5/spot-margin-trade/liability` | Заборгованість |
| GET | `/v5/spot-margin-trade/max-borrowable` | Найбільша сума позики |
| GET | `/v5/spot-margin-trade/repayment-available-amount` | Сума, доступна для погашення |
| GET | `/v5/spot-margin-trade/get-auto-repay-mode` | Режим автопогашення |
| POST | `/v5/spot-margin-trade/set-auto-repay-mode` | Змінити режим автопогашення |
| GET | `/v5/spot-margin-trade/get-trade-auto-repay` | Автопогашення під час торгівлі |
| POST | `/v5/spot-margin-trade/set-trade-auto-repay` | Змінити автопогашення під час торгівлі |
| POST | `/v5/spot-margin-trade/fixedborrow` | Позика з фіксованою ставкою |
| GET | `/v5/spot-margin-trade/fixedborrow-contract-info` | Договори фіксованої позики |
| GET | `/v5/spot-margin-trade/fixedborrow-interest-accrued` | Нараховані штрафні відсотки |
| POST | `/v5/spot-margin-trade/fixedborrow-order-cancel` | Скасувати заявку на позику |
| GET | `/v5/spot-margin-trade/fixedborrow-order-info` | Заявки на позику |
| GET | `/v5/spot-margin-trade/fixedborrow-order-quote` | Котирування фіксованої позики |
| POST | `/v5/spot-margin-trade/fixedborrow-renew` | Продовжити позику |
| GET | `/v5/spot-margin-trade/fixed-available-inventory` | Доступний обсяг із фіксованою ставкою |
| GET | `/v5/spot-margin-trade/flexible-available-inventory` | Доступний обсяг із гнучкою ставкою |

### 6. asset

У шляхах конвертації малих залишків Bybit пише саме `covert`, без `n`.

| Метод | Шлях | Призначення |
| --- | --- | --- |
| GET | `/v5/asset/asset-overview` | Огляд активів |
| GET | `/v5/asset/total-members-assets` | Активи всіх субакаунтів |
| GET | `/v5/asset/portfolio-margin` | Дані portfolio margin |
| GET | `/v5/asset/coin-greeks` | Greeks за монетами |
| GET | `/v5/asset/fundinghistory` | Історія операцій Funding Account |
| GET | `/v5/asset/delivery-record` | Записи про поставку |
| GET | `/v5/asset/settlement-record` | Розрахунки сесій USDC |
| POST | `/v5/asset/deposit/deposit-to-account` | Акаунт для зарахування депозитів |
| GET | `/v5/asset/deposit/query-sub-member-address` | Адреса депозиту субакаунта |
| POST | `/v5/asset/travel-rule/deposit/submit` | Дані відправника депозиту |
| GET | `/v5/asset/transfer/query-account-coin-balance` | Баланс однієї монети |
| GET | `/v5/asset/transfer/query-sub-member-list` | Список субакаунтів |
| GET | `/v5/asset/transfer/query-transfer-coin-list` | Монети, доступні для переказу |
| POST | `/v5/asset/withdraw/cancel` | Скасувати виведення |
| GET | `/v5/asset/withdraw/query-address` | Адреси виведення |
| GET | `/v5/asset/withdraw/vasp/list` | Доступні VASP |
| GET | `/v5/asset/withdraw/withdrawable-amount` | Сума, доступна для виведення |
| GET | `/v5/asset/exchange/query-coin-list` | Монети для конвертації |
| POST | `/v5/asset/exchange/quote-apply` | Запитати котирування |
| POST | `/v5/asset/exchange/convert-execute` | Підтвердити котирування |
| GET | `/v5/asset/exchange/convert-result-query` | Стан конвертації |
| GET | `/v5/asset/exchange/query-convert-history` | Історія конвертацій |
| GET | `/v5/asset/exchange/order-record` | Записи про обмін монет |
| GET | `/v5/asset/covert/small-balance-list` | Монети з малим залишком |
| POST | `/v5/asset/covert/get-quote` | Котирування для малих залишків |
| POST | `/v5/asset/covert/small-balance-execute` | Конвертувати малі залишки |
| GET | `/v5/asset/covert/small-balance-history` | Історія конвертації малих залишків |

### 7. user

| Метод | Шлях | Призначення |
| --- | --- | --- |
| POST | `/v5/user/update-api` | Змінити ключ головного акаунта |
| POST | `/v5/user/update-sub-api` | Змінити ключ субакаунта |
| POST | `/v5/user/delete-api` | Видалити ключ головного акаунта |
| POST | `/v5/user/delete-sub-api` | Видалити ключ субакаунта |
| GET | `/v5/user/sub-apikeys` | Усі ключі субакаунта |
| GET | `/v5/user/submembers` | Субакаунти без обмеження кількості |
| GET | `/v5/user/escrow_sub_members` | Кастодіальні субакаунти фондів |
| POST | `/v5/user/del-submember` | Видалити субакаунт |
| POST | `/v5/user/frozen-sub-member` | Заморозити субакаунт |
| POST | `/v5/user/create-demo-member` | Створити demo-акаунт |
| GET | `/v5/user/get-member-type` | Типи гаманців UID |
| POST | `/v5/user/agreement` | Підписати угоду TradFi; рекомендовано `categoryV2` |
| GET | `/v5/user/invitation/code` | Реферальний код |
| GET | `/v5/user/invitation/referrals` | Запрошені користувачі |
| GET | `/v5/user/aff-customer-info` | Дані клієнта партнера |

### 8. apilimit, announcements, pre-upgrade

Історію ордерів і виконань spot у `pre-upgrade` вимкнено з 31.08.2026; інші категорії працюють.

| Метод | Шлях | Призначення |
| --- | --- | --- |
| GET | `/v5/apilimit/query` | Ліміти запитів |
| GET | `/v5/apilimit/query-all` | Усі ліміти запитів |
| GET | `/v5/apilimit/query-cap` | Верхня межа лімітів |
| POST | `/v5/apilimit/set` | Встановити ліміт |
| GET | `/v5/announcements/index` | Оголошення |
| GET | `/v5/pre-upgrade/order/history` | Ордери до переходу на UTA |
| GET | `/v5/pre-upgrade/execution/list` | Виконання до переходу |
| GET | `/v5/pre-upgrade/position/closed-pnl` | Closed PnL до переходу |
| GET | `/v5/pre-upgrade/account/transaction-log` | Журнал операцій до переходу |
| GET | `/v5/pre-upgrade/asset/delivery-record` | Поставки до переходу |
| GET | `/v5/pre-upgrade/asset/settlement-record` | Розрахунки USDC до переходу |

**Готово, коли:** кожен метод має unit-тест на прикладі з документації та рядок у README. Приватні методи мають ще підтест `authentication required`, а методи, які підтримує testnet, – integration-тест із golden-файлом.

## Етап 5. WebSocket

Почати треба з `judgeTopic`: зараз він шукає підрядок, тож `orderbook.full.*` потрапив би в обробник `orderbook`. Порівняння за префіксом у `v5_ws_public.go:124` – передумова для всіх нових публічних топіків.

### Нові топіки

| Канал | Топік | Особливості |
| --- | --- | --- |
| public | `orderbook.full.{symbol}` | Лише delta кожні 200 мс; знімок брати через REST `/v5/market/full_orderbook` |
| public | `adlAlert.{coin}` | `USDT`, `USDC` або `inverse` |
| public | `insurance.{coin}` | `USDT`, `USDC` або `inverse` |
| public | `priceLimit.{symbol}` |  |
| private | `execution.fast` |  |
| private | `greeks` |  |
| private | `dcp.{product}` | `future`, `spot` або `option` |
| private | `strategy` |  |
| private | `order.linear`, `position.linear`, `execution.linear` та інші категорійні | Не змішувати із загальним топіком в одному запиті на підписку |

### Trade

- [x] Додати `order.amend`, `order.create-batch`, `order.amend-batch`, `order.cancel-batch`
- [x] Додати тип відповіді та обробник, щоб користувач бачив результат кожного запиту
- [x] Приймати `reqId` від користувача
- [x] Зробити `recv_window` параметром: зараз у коді стоїть 8000
- [x] Додати заголовок `Referer`
- [x] Залишити наявні `CreateOrder` і `CancelOrder`, але відхиляти більше ніж один ордер у запиті

Порядок результатів у batch-відповіді може не збігатися з порядком у запиті. Зіставляти їх треба за `orderLinkId`.

Для private і trade можна також додати необов'язковий параметр з'єднання `max_active_time` (від 30s до 600s).

**Готово, коли:** кожен топік і кожна операція Trade мають тест на `testhelper.NewWebsocketServer`, а відмова біржі доходить до користувача помилкою.

## Етап 6. Хости

Користувачам регіональних бірж потрібні свої адреси, тож у клієнті мають з'явитися константи для кожної з них. Акаунти Бразилії та Аргентини працюють через `bybit.com`.

| Регіон | REST | WebSocket |
| --- | --- | --- |
| Testnet | `api-testnet.bybit.com` | `stream-testnet.bybit.com` |
| Туреччина | `api.bybit.tr` | `stream.bybit.tr` |
| Казахстан | `api.bybit.kz` | `stream.bybit.kz` |
| ЄС | `api.bybit.eu` | `stream.bybit.eu` |
| Грузія | `api.bybitgeorgia.ge` | `stream.bybitgeorgia.ge` |
| Індонезія | `api.bybit.id` | `stream.bybit.id` |
| ОАЕ | `api.bybit.ae` |  |
| Японія | `api.manepa.jp` | `stream.manepa.jp` |
| Spark Fintech | `api.spark-fintech.com` | `stream.spark-fintech.com` |

Для ОАЕ адреси WebSocket у документації не знайдено.

**Готово, коли:** хости є константами, а README показує, як обрати потрібний.

## Найближчі дати

Перша зміна на біржі – 29.12.2026, і вона зачіпає торгівлю TradFi-інструментами.

| Дата | Що станеться | Що врахувати в клієнті |
| --- | --- | --- |
| 29.12.2026, 10:00 UTC | RPI вимикають для TradFi; для TradFi perpetual вмикають PLP (затримка 12 мс) | Поля `isPLP`, `speedBumpMs`; коди 170355, 110119, 110140, 110141 |
| 07.01.2027 | PLP для TradFi options (затримка 10 мс) | Ті самі поля й коди |
| Кінець січня – лютий 2027 | Зникнуть `/v5/market/rpi_orderbook` і WS-топік `orderbook.rpi` | Не реалізовувати; точної дати Bybit ще не підтвердив |

## Як перевірити результат

Найнадійніша перевірка – офлайн-тест, який декодує приклади відповідей з документації в структури клієнта. Він покаже розбіжність одразу, щойно Bybit змінить тип поля.

Разовий прогін такої перевірки пройшли 62 приклади з 64. Один збій – це `type` у `GetInternalDepositRecords` (етап 1). Другий спричинив неповний приклад у самій документації, без поля `category`.

Запитів до testnet чи mainnet під час дослідження не було. Тому поведінку, якої документація не описує, треба підтвердити integration-тестами.

## Ухвалені рішення

Ламкі зміни типів у `Withdraw`, `SetTradingStop` і `GetInternalDepositRecords` допустимі (рішення від 28.12.2026). Їх треба зробити одним релізом і описати в changelog.

Нові методи в інтерфейсах `V5…ServiceI` теж зламають чужі mock-реалізації. Це неминуче за нинішньої структури бібліотеки, тож про це варто попередити в тому самому changelog.
