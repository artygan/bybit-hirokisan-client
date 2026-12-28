# План додавання нових ендпоінтів Bybit V5: окремі продукти

28 грудня 2026 р.

## Підсумок

У клієнті немає жодного з 255 endpoint-ів окремих продуктів Bybit. План групує їх за напрямами й пропонує додавати вибірково, починаючи з тих, що відкриті звичайним акаунтам.

| Напрям | Групи | Endpoint-ів |
| --- | --- | --- |
| Дохід і позики | `earn`, `crypto-loan-common`, `crypto-loan-fixed`, `crypto-loan-flexible`, `ins-loan`, `rwa` | 121 |
| Торгові продукти | `rfq`, `strategy`, боти, `spot-x`, `event`, `alpha` | 90 |
| Сервісні | `broker`, `affiliate`, `referral`, `card`, `fiat`, `compliance`, `file`, `ins`, `fht` | 44 |
| **Разом** |  | **255** |

До цього додаються 14 WebSocket-топіків. Ще 33 endpoint-и з документації вимкнено або замінено, тож реалізовувати їх не треба.

**Передумова:** спершу мають бути готові етапи 0–3 [плану оновлення клієнта](v5-update-plan.md). WebSocket-топіки потребують ще й етапу 5, де виправляється `judgeTopic`.

**Джерело:** [офіційна документація Bybit](https://github.com/bybit-exchange/docs), коміт `3c900cd2` від 28.12.2026. Запитів до testnet чи mainnet не було.

## Як додавати групу

Кожна група – це новий сервіс у пакеті `bybit`, побудований так само, як наявні `v5_*_service.go`.

1. Створити `v5_<група>_service.go` з інтерфейсом `V5XxxServiceI` і структурою, що містить `*Client`.
2. Додати метод-акцесор до `V5ServiceI` і `V5Service` у `v5_client_service.go`.
3. Описати для кожного методу `V5XxxParam`, `V5XxxResponse` (з вбудованим `CommonV5Response`) і `V5XxxResult`.
4. Винести enum у `v5_enum.go`.
5. Додати unit-тест на `testhelper.NewServer` із прикладом відповіді з документації. Для приватних методів потрібен ще підтест `authentication required`.
6. Додати integration-тест із golden-файлом, якщо testnet підтримує продукт.
7. Дописати endpoint-и до списку «Implemented» у `README.md`.

### Правила для типів

- Обов'язкові параметри передаються значеннями, опційні – вказівниками з `omitempty`.
- Теги: `url:` для GET, `json:` для POST.
- Ціни, кількості й більшість міток часу залишаються `string`.
- Якщо форма відповіді залежить від `category`, результат має окремі вказівники, які заповнює власний `UnmarshalJSON`.

### Вибір helper-а

| Запит | Helper |
| --- | --- |
| Публічний GET | `getPublicly` |
| Приватний GET | `getV5Privately` |
| POST | `postV5JSON` |

Багато методів читання в `alpha`, `card`, `referral`, ботах і `spot-x` використовують POST. Метод треба брати з таблиць нижче, а не вгадувати за назвою.

### Нові WebSocket-топіки

Топік потребує змін у `v5_ws_public.go` або `v5_ws_private.go`: інтерфейс, map обробників, константа, `judgeTopic` і `Run`. Map ініціалізується у `v5_client_web_socket_service.go`.

Публічні топіки `earn`, `rfq` та `event` мають власні адреси: `/v5/public/fp`, `/v5/public/rfq` і `/v5/public/event`. Зараз `Public(category)` їх не знає, тож його треба розширити.

**Готово, коли:** усі endpoint-и групи мають unit-тести на прикладах з документації, `make test` і golangci-lint v1.61 проходять, а README оновлено.

## Порядок груп і розбиття на PR

Спершу йдуть групи, доступні звичайному акаунту й близькі до торгівлі. Групи лише для партнерів і маркетмейкерів – наприкінці або на вимогу. Кожен рядок таблиці – один PR, якщо не вказано інше.

| Порядок | Група | Endpoint-ів | Розбиття | Доступ |
| --- | --- | --- | --- | --- |
| 1 | `rfq` | 16 | REST, потім 4 топіки | UTA 2.0, повна позиція, комбінований режим маржі |
| 2 | `strategy` | 4 |  |  |
| 3 | `earn` | 70 | 8 PR за підгрупами | Право ключа `Earn` |
| 4 | `crypto-loan-*` | 33 | 3 PR: common, flexible, fixed | Право `Spot trade` |
| 5 | Боти | 18 | 2 PR: spot (`grid`, `dca`) і ф'ючерсні | KYC і регіональні обмеження |
| 6 | `spot-x` | 7 |  |  |
| 7 | `ins-loan` | 9 |  | Акаунт інституційного кредитування |
| 8 | `alpha` | 35 | 3 PR: trade, lp, prediction |  |
| 9 | `broker` | 11 |  | Master-акаунт Exchange Broker |
| 10 | `affiliate`, `referral` | 6 |  | `affiliate`: партнерський master UID |
| 11 | `ins` | 4 |  | Інституційні клієнти, ключ головного акаунта |
| 12 | `card` | 8 |  |  |
| 13 | `fiat` | 7 |  | Ключ master UID, IP у whitelist |
| 14 | `compliance`, `file` | 5 | Разом: апеляція посилається на завантажені файли | Broker master-sub (Global) |
| 15 | `fht` | 3 |  | Право `Exchange History` |
| 16 | `event` | 10 | REST, потім 5 топіків | Лише маркетмейкери |
| 17 | `rwa` | 9 |  | Лише маркетмейкери |

Порожня клітинка «Доступ» означає, що документація особливих вимог не називає.

## Дохід і позики: 121 endpoint

Найбільша група тут – `earn` (70), решта – криптопозики, інституційні позики й токенізовані акції.

### earn: easy-onchain (9)

Усі приватні методи `earn` потребують права ключа `Earn` і мають ліміт 5–10 запитів на секунду. Публічні позначено в стовпці «Призначення».

| Метод | Шлях | Призначення |
| --- | --- | --- |
| GET | `/v5/earn/product` | Продукти (публічний) |
| GET | `/v5/earn/apr-history` | Історія APR (публічний) |
| POST | `/v5/earn/place-order` | Стейкінг або викуп |
| GET | `/v5/earn/order` | Історія ордерів |
| GET | `/v5/earn/position` | Позиції |
| POST | `/v5/earn/position/modify` | Змінити позицію |
| GET | `/v5/earn/yield` | Історія доходу |
| GET | `/v5/earn/hourly-yield` | Погодинний дохід |
| GET | `/v5/earn/coupons` | Купони |

### earn: fixed-term, flexible-saving, hold-to-earn (9)

`/v5/earn/flexible-saving/auto-savings` приймає і GET, і POST, тож у клієнті це два методи на один шлях.

| Метод | Шлях | Призначення |
| --- | --- | --- |
| GET | `/v5/earn/fixed-term/product` | Продукти (публічний) |
| POST | `/v5/earn/fixed-term/place-order` | Створити ордер |
| POST | `/v5/earn/fixed-term/redeem` | Викуп |
| GET | `/v5/earn/fixed-term/order` | Ордери |
| GET | `/v5/earn/fixed-term/position` | Позиції |
| POST | `/v5/earn/fixed-term/position/auto-invest` | Налаштувати автоінвестування |
| GET, POST | `/v5/earn/flexible-saving/auto-savings` | Отримати або змінити автозаощадження |
| GET | `/v5/earn/hold-to-earn/product` | Продукти з airdrop (публічний) |
| GET | `/v5/earn/hold-to-earn/yield-history` | Щоденний дохід від airdrop |

### earn: token, BYUSDT (7)

| Метод | Шлях | Призначення |
| --- | --- | --- |
| GET | `/v5/earn/token/product` | Продукт (підпис необов'язковий) |
| GET | `/v5/earn/token/history-apr` | Історія APR (публічний) |
| POST | `/v5/earn/token/place-order` | Створити ордер |
| GET | `/v5/earn/token/order` | Ордери |
| GET | `/v5/earn/token/position` | Позиція |
| GET | `/v5/earn/token/yield` | Щоденний дохід |
| GET | `/v5/earn/token/hourly-yield` | Погодинний дохід |

### earn: advance (7)

Ці шляхи спільні для чотирьох категорій: `DualAssets`, `DiscountBuy`, `DoubleWin`, `SmartLeverage`. Форма відповіді залежить від `category`, тому кожна категорія отримує окремий вказівник у результаті.

| Метод | Шлях | Призначення |
| --- | --- | --- |
| GET | `/v5/earn/advance/product` | Продукти (публічний) |
| GET | `/v5/earn/advance/product-extra-info` | Котирування продукту (публічний) |
| POST | `/v5/earn/advance/place-order` | Створити ордер |
| GET | `/v5/earn/advance/order` | Ордери |
| GET | `/v5/earn/advance/position` | Позиції |
| GET | `/v5/earn/advance/double-win-leverage` | Котирування власного продукту, лише `DoubleWin` |
| GET | `/v5/earn/advance/get-redeem-est-amount-list` | Оцінка суми викупу, лише `DoubleWin` і `SmartLeverage` |

### earn: liquidity-mining (10)

| Метод | Шлях | Призначення |
| --- | --- | --- |
| GET | `/v5/earn/liquidity-mining/product` | Продукти (публічний) |
| POST | `/v5/earn/liquidity-mining/add-liquidity` | Додати ліквідність |
| POST | `/v5/earn/liquidity-mining/remove-liquidity` | Вивести ліквідність |
| POST | `/v5/earn/liquidity-mining/add-margin` | Додати маржу |
| POST | `/v5/earn/liquidity-mining/claim-interest` | Забрати відсотки |
| POST | `/v5/earn/liquidity-mining/reinvest` | Реінвестувати |
| GET | `/v5/earn/liquidity-mining/order` | Ордери |
| GET | `/v5/earn/liquidity-mining/position` | Позиції |
| GET | `/v5/earn/liquidity-mining/yield-records` | Історія доходу |
| GET | `/v5/earn/liquidity-mining/liquidation-records` | Ліквідації |

### earn: rwa (5)

`orderLinkId` тут обов'язковий і має бути унікальним, інакше біржа поверне код `180025`.

| Метод | Шлях | Призначення |
| --- | --- | --- |
| GET | `/v5/earn/rwa/product` | Продукти (підпис необов'язковий; з ним видно `userQuota`) |
| GET | `/v5/earn/rwa/nav-chart` | Графік NAV (публічний) |
| POST | `/v5/earn/rwa/place-order` | Створити ордер |
| GET | `/v5/earn/rwa/order` | Ордери |
| GET | `/v5/earn/rwa/position` | Позиції |

### earn: pwm (23)

Методи `asset-manager` і `fund-transfer` працюють лише з ключем субакаунта фонду-кастодіана. Код `180040` означає, що статус фонду не підходить для операції: `create-investment-plan` потребує `PendingSubscribe`, а `settle-profit` – `Active`.

| Метод | Шлях | Призначення |
| --- | --- | --- |
| GET | `/v5/earn/pwm/asset-manager/all-funds` | Усі фонди |
| GET | `/v5/earn/pwm/asset-manager/all-order` | Усі ордери фондів |
| POST | `/v5/earn/pwm/asset-manager/create-fund` | Створити фонд |
| POST | `/v5/earn/pwm/asset-manager/create-sub-account` | Створити субакаунт фонду |
| POST | `/v5/earn/pwm/asset-manager/create-investment-plan` | Створити інвестиційний план |
| GET | `/v5/earn/pwm/asset-manager/get-investment-plan` | Інвестиційні плани |
| POST | `/v5/earn/pwm/asset-manager/manage-investment-plan` | Керувати планом |
| POST | `/v5/earn/pwm/asset-manager/manage-order` | Керувати ордером |
| POST | `/v5/earn/pwm/asset-manager/settle-profit` | Розподілити прибуток фонду |
| GET | `/v5/earn/pwm/customize-plan/product` | Продукти для підписки (публічний) |
| POST | `/v5/earn/pwm/customize-plan/create` | Створити власний план |
| GET | `/v5/earn/pwm/investment-plan/all` | Усі плани клієнта |
| GET | `/v5/earn/pwm/investment-plan/new-plan` | План, що очікує підтвердження |
| GET | `/v5/earn/pwm/investment-plan/detail` | Деталі плану |
| GET | `/v5/earn/pwm/investment-plan/order` | Ордери плану |
| GET | `/v5/earn/pwm/investment-plan/asset-trend` | Динаміка активів |
| GET | `/v5/earn/pwm/investment-plan/fund-nav` | Історія NAV фонду |
| POST | `/v5/earn/pwm/investment-plan/subscribe` | Підписатися на план |
| POST | `/v5/earn/pwm/investment-plan/invest-more` | Доінвестувати |
| POST | `/v5/earn/pwm/investment-plan/redeem` | Викуп |
| POST | `/v5/earn/pwm/investment-plan/claim` | Забрати доступні кошти |
| POST | `/v5/earn/pwm/fund-transfer` | Переказ між субакаунтами |
| GET | `/v5/earn/pwm/query-fund-transfer-result` | Результати переказів |

### earn: WebSocket (4 топіки)

Топіки публічні, авторизація не потрібна. Адреса – `wss://stream.bybit.com/v5/public/fp`, для testnet – `wss://stream-testnet.bybit.com/v5/public/fp`.

| Топік | Призначення |
| --- | --- |
| `earn.dualassets.offers` | Пропозиції `DualAssets` |
| `earn.discountbuy.offers` | Пропозиції `DiscountBuy` |
| `earn.doublewin.offers` | Пропозиції `DoubleWin`, лише з `isRfqProduct=false` |
| `earn.smartleverage.offers` | Пропозиції `SmartLeverage` |

### crypto-loan-common (10)

Приватні методи всіх трьох груп `crypto-loan-*` потребують права `Spot trade`. Ліміт – 1 або 5 запитів на секунду для UID.

| Метод | Шлях | Призначення |
| --- | --- | --- |
| GET | `/v5/crypto-loan-common/loanable-data` | Монети для позики (публічний) |
| GET | `/v5/crypto-loan-common/collateral-data` | Монети для застави (публічний) |
| POST | `/v5/crypto-loan-common/max-loan` | Максимальна сума позики |
| GET | `/v5/crypto-loan-common/max-collateral-amount` | Скільки застави можна зняти |
| POST | `/v5/crypto-loan-common/adjust-ltv` | Змінити заставу |
| GET | `/v5/crypto-loan-common/adjustment-history` | Історія змін застави |
| GET | `/v5/crypto-loan-common/position` | Позиція за позиками |
| POST | `/v5/crypto-loan-common/loan-position` | Створити або змінити звичайну позицію |
| GET | `/v5/crypto-loan-common/loan-position-list` | Список звичайних позицій |
| GET | `/v5/crypto-loan-common/supply-position` | Позиція кредитора |

Разом із позиціями з'явилися коди помилок 148050–148053.

### crypto-loan-flexible (7)

| Метод | Шлях | Призначення |
| --- | --- | --- |
| GET | `/v5/crypto-loan-flexible/available-inventory` | Доступний обсяг |
| POST | `/v5/crypto-loan-flexible/borrow` | Позичити |
| POST | `/v5/crypto-loan-flexible/repay` | Погасити |
| POST | `/v5/crypto-loan-flexible/repay-collateral` | Погасити заставою |
| GET | `/v5/crypto-loan-flexible/ongoing-coin` | Поточні позики |
| GET | `/v5/crypto-loan-flexible/borrow-history` | Історія позик |
| GET | `/v5/crypto-loan-flexible/repayment-history` | Історія погашень |

### crypto-loan-fixed (16)

Параметр `autoRepay` застарів, замість нього слід реалізувати `repayType`.

| Метод | Шлях | Призначення |
| --- | --- | --- |
| GET | `/v5/crypto-loan-fixed/borrow-order-quote` | Ринок позик (публічний) |
| GET | `/v5/crypto-loan-fixed/supply-order-quote` | Ринок кредитування (публічний) |
| GET | `/v5/crypto-loan-fixed/available-inventory` | Доступний обсяг |
| POST | `/v5/crypto-loan-fixed/borrow` | Заявка на позику |
| POST | `/v5/crypto-loan-fixed/borrow-order-cancel` | Скасувати заявку на позику |
| GET | `/v5/crypto-loan-fixed/borrow-order-info` | Заявки на позику |
| GET | `/v5/crypto-loan-fixed/borrow-contract-info` | Контракти позик |
| POST | `/v5/crypto-loan-fixed/renew` | Продовжити позику |
| GET | `/v5/crypto-loan-fixed/renew-info` | Заявки на продовження |
| POST | `/v5/crypto-loan-fixed/fully-repay` | Погасити |
| POST | `/v5/crypto-loan-fixed/repay-collateral` | Погасити заставою |
| GET | `/v5/crypto-loan-fixed/repayment-history` | Історія погашень |
| POST | `/v5/crypto-loan-fixed/supply` | Заявка на кредитування |
| POST | `/v5/crypto-loan-fixed/supply-order-cancel` | Скасувати заявку на кредитування |
| GET | `/v5/crypto-loan-fixed/supply-order-info` | Заявки на кредитування |
| GET | `/v5/crypto-loan-fixed/supply-contract-info` | Контракти кредитування |

### ins-loan (9)

Потрібен ключ акаунта інституційного кредитування, а UID має бути UTA Pro. `repay-loan` Bybit дозволяє лише в екстрених випадках після погодження з Relation Manager.

| Метод | Шлях | Призначення |
| --- | --- | --- |
| GET | `/v5/ins-loan/product-infos` | Продукти (публічний) |
| GET | `/v5/ins-loan/ensure-tokens-convert` | Монети для маржі (публічний) |
| GET | `/v5/ins-loan/loan-order` | Позики |
| GET | `/v5/ins-loan/repaid-history` | Погашення |
| GET | `/v5/ins-loan/ltv-convert` | LTV |
| POST | `/v5/ins-loan/association-uid` | Прив'язати або відв'язати UID |
| POST | `/v5/ins-loan/repay-loan` | Погасити |
| GET | `/v5/ins-loan/coin-delta-amount` | Дельта за монетами |
| GET | `/v5/ins-loan/delay-liq-status` | Статус відкладеної ліквідації |

### rwa: токенізовані акції (9)

Група доступна лише маркетмейкерам. Це окремі шляхи, не пов'язані з `/v5/earn/rwa/*`.

| Метод | Шлях | Призначення |
| --- | --- | --- |
| GET | `/v5/rwa/stocks/market/session` | Торгова сесія |
| GET | `/v5/rwa/stocks/market/getMultiplierList` | Множники |
| POST | `/v5/rwa/stocks/order` | Створити ордер |
| POST | `/v5/rwa/stocks/order/cancel` | Скасувати ордер |
| GET | `/v5/rwa/stocks/order/detail` | Деталі ордера |
| GET | `/v5/rwa/stocks/positions` | Позиції |
| POST | `/v5/rwa/stocks/convert/submit` | Подати конвертацію |
| GET | `/v5/rwa/stocks/convert/detail` | Деталі конвертації |
| GET | `/v5/rwa/stocks/convert/list` | Список конвертацій |

## Торгові продукти: 90 endpoint-ів

Найближчі до наявного клієнта – `rfq` і `strategy`: вони працюють з тими самими інструментами, що й звичайні ордери.

### rfq (16)

Для `rfq` потрібні UTA 2.0, повна позиція й комбінований режим маржі; у demo він не працює. `execute-quote` може викликати лише творець RFQ.

| Метод | Шлях | Призначення |
| --- | --- | --- |
| GET | `/v5/rfq/config` | Конфігурація |
| POST | `/v5/rfq/create-rfq` | Створити RFQ |
| POST | `/v5/rfq/cancel-rfq` | Скасувати RFQ |
| POST | `/v5/rfq/cancel-all-rfq` | Скасувати всі RFQ |
| POST | `/v5/rfq/create-quote` | Створити котирування |
| POST | `/v5/rfq/execute-quote` | Виконати котирування |
| POST | `/v5/rfq/accept-other-quote` | Прийняти котирування не від LP |
| POST | `/v5/rfq/cancel-quote` | Скасувати котирування |
| POST | `/v5/rfq/cancel-all-quotes` | Скасувати всі котирування |
| GET | `/v5/rfq/rfq-realtime` | RFQ у реальному часі |
| GET | `/v5/rfq/rfq-list` | Історія RFQ |
| GET | `/v5/rfq/rfq-detail-list` | Деталі RFQ |
| GET | `/v5/rfq/quote-realtime` | Котирування в реальному часі |
| GET | `/v5/rfq/quote-list` | Історія котирувань |
| GET | `/v5/rfq/trade-list` | Історія угод |
| GET | `/v5/rfq/public-trades` | Публічні угоди (приклад у документації підписаний) |

| Канал | Топік | Призначення |
| --- | --- | --- |
| public, `/v5/public/rfq` | `rfq.open.public.trades` | Публічні угоди |
| private | `rfq.open.rfqs` | Зміни RFQ |
| private | `rfq.open.quotes` | Зміни котирувань |
| private | `rfq.open.trades` | Власні угоди |

### strategy (4)

Типи стратегій: `chaseOrder`, `twap`, `iceberg`, `pov`. Перевірку параметрів варто зробити в `validate()`:

- потрібна хоча б одна умова зупинки: `duration`, `size`, `positionValue` або `interval` = 0;
- `size` і `positionValue` взаємовиключні;
- `duration` – від 300 до 86400 секунд і кратне `interval`.

| Метод | Шлях | Призначення |
| --- | --- | --- |
| POST | `/v5/strategy/create` | Створити стратегію |
| POST | `/v5/strategy/stop` | Зупинити стратегію |
| GET | `/v5/strategy/list` | Стратегії |
| GET | `/v5/strategy/order-list` | Ордери стратегії |

Приватний топік `strategy` входить до етапу 5 плану оновлення клієнта.

### Боти (18)

Створення ботів залежить від перевірок KYC, а для martingale і combo – ще й від країни за IP. Помилка може прийти всередині `result` у полі `status_code`, коли `retCode` дорівнює 0.

| Метод | Шлях | Призначення |
| --- | --- | --- |
| POST | `/v5/grid/validate-input` | Spot grid: перевірити параметри (без підпису) |
| POST | `/v5/grid/create-grid` | Spot grid: створити |
| POST | `/v5/grid/query-grid-detail` | Spot grid: деталі |
| POST | `/v5/grid/close-grid` | Spot grid: закрити |
| POST | `/v5/dca/create-bot` | DCA: створити |
| POST | `/v5/dca/close-bot` | DCA: закрити |
| POST | `/v5/fgridbot/validate` | Futures grid: перевірити параметри |
| POST | `/v5/fgridbot/create` | Futures grid: створити |
| POST | `/v5/fgridbot/detail` | Futures grid: деталі |
| POST | `/v5/fgridbot/close` | Futures grid: закрити |
| POST | `/v5/fmartingalebot/getlimit` | Futures martingale: межі параметрів |
| POST | `/v5/fmartingalebot/create` | Futures martingale: створити |
| POST | `/v5/fmartingalebot/detail` | Futures martingale: деталі |
| POST | `/v5/fmartingalebot/close` | Futures martingale: закрити |
| POST | `/v5/fcombobot/getlimit` | Futures combo: межі параметрів |
| POST | `/v5/fcombobot/create` | Futures combo: створити |
| POST | `/v5/fcombobot/detail` | Futures combo: деталі |
| POST | `/v5/fcombobot/close` | Futures combo: закрити |

### spot-x (7)

| Метод | Шлях | Призначення |
| --- | --- | --- |
| GET | `/v5/spot-x/launchpool/project/list` | Launchpool: проєкти (публічний) |
| GET | `/v5/spot-x/launchpool/user/current-staking` | Launchpool: поточний стейкінг |
| POST | `/v5/spot-x/launchpool/user/history` | Launchpool: історія користувача |
| POST | `/v5/spot-x/launchpool/user/activity-log` | Launchpool: журнал дій |
| GET | `/v5/spot-x/puzzle/project/list` | Puzzle: проєкти (публічний) |
| GET | `/v5/spot-x/token-splash/project/list` | Token Splash: проєкти (публічний) |
| GET | `/v5/spot-x/token-splash/user/activity-params` | Token Splash: параметри участі |

### alpha: trade (10)

Купівля й продаж ідуть у два кроки: спершу `quote`, потім `purchase` або `redeem`. Поля `quoteData`, `correctingCode` і `gas` з котирування передаються без змін.

| Метод | Шлях | Призначення |
| --- | --- | --- |
| POST | `/v5/alpha/trade/quote` | Котирування |
| POST | `/v5/alpha/trade/purchase` | Купити |
| POST | `/v5/alpha/trade/redeem` | Продати |
| POST | `/v5/alpha/trade/order-list` | Ордери |
| POST | `/v5/alpha/trade/pay-token-list` | Токени для оплати |
| POST | `/v5/alpha/trade/biz-token-list` | Доступні токени |
| POST | `/v5/alpha/trade/biz-token-details` | Деталі токена |
| POST | `/v5/alpha/trade/biz-token-price-list` | Ціни токенів |
| POST | `/v5/alpha/trade/asset-list` | Активи користувача |
| POST | `/v5/alpha/trade/asset-detail` | Деталі активу |

Успішна відповідь на `purchase` лише підтверджує прийняття. Остаточний статус треба брати з `order-list`, і це варто написати в коментарі до методу.

### alpha: lp (8)

| Метод | Шлях | Призначення |
| --- | --- | --- |
| POST | `/v5/alpha/lp/pool-list` | Пули |
| POST | `/v5/alpha/lp/pool-info` | Деталі пулу |
| POST | `/v5/alpha/lp/pay-token-list` | Токени для оплати |
| POST | `/v5/alpha/lp/pay-token-price` | Ціна токена для оплати |
| POST | `/v5/alpha/lp/stake` | Внести ліквідність |
| POST | `/v5/alpha/lp/redeem` | Вивести ліквідність |
| POST | `/v5/alpha/lp/order-list` | Ордери |
| POST | `/v5/alpha/lp/position-list` | Позиції |

### alpha: prediction (17)

Перед купівлею документація вимагає перевірити `engine-status`, отримати `tokenId` з `event-detail` і викликати `order-estimate`.

| Метод | Шлях | Призначення |
| --- | --- | --- |
| GET | `/v5/alpha/prediction/engine-status` | Стан торгового рушія |
| POST | `/v5/alpha/prediction/event-detail` | Деталі події |
| POST | `/v5/alpha/prediction/side-market-list` | Додаткові ринки події |
| GET | `/v5/alpha/prediction/pay-token-list` | Токени для оплати |
| POST | `/v5/alpha/prediction/token-price` | Ціна токена |
| POST | `/v5/alpha/prediction/price-history` | Історія цін |
| POST | `/v5/alpha/prediction/order-book` | Книга ордерів |
| POST | `/v5/alpha/prediction/order-estimate` | Попередня оцінка ордера |
| POST | `/v5/alpha/prediction/buy` | Купити |
| POST | `/v5/alpha/prediction/sell` | Продати |
| POST | `/v5/alpha/prediction/order-list` | Ордери |
| POST | `/v5/alpha/prediction/position-list` | Позиції |
| POST | `/v5/alpha/prediction/position-history` | Історія позицій |
| POST | `/v5/alpha/prediction/portfolio-summary` | Зведення портфеля |
| GET | `/v5/alpha/prediction/sports/timeline-stages` | Спорт: етапи турніру |
| POST | `/v5/alpha/prediction/sports/match-list` | Спорт: матчі |
| POST | `/v5/alpha/prediction/sports/group-stage-detail` | Спорт: груповий етап |

### event (10)

Група доступна лише маркетмейкерам, доступ надає Relation Manager.

| Метод | Шлях | Призначення |
| --- | --- | --- |
| GET | `/v5/event/instruments-info` | Інструменти (публічний) |
| GET | `/v5/event/orderbook` | Книга ордерів (публічний) |
| POST | `/v5/event/quotes` | Подати котирування |
| POST | `/v5/event/cancel` | Скасувати котирування |
| POST | `/v5/event/cancel-all` | Скасувати всі котирування |
| GET | `/v5/event/order-realtime` | Активні ордери |
| GET | `/v5/event/order-list` | Історія ордерів |
| GET | `/v5/event/trades` | Історія угод |
| GET | `/v5/event/positions` | Позиції |
| GET | `/v5/event/settlements` | Розрахунки |

| Канал | Топік | Призначення |
| --- | --- | --- |
| public, `/v5/public/event` | `orderbook.25.{symbol}` | Книга ордерів |
| public, `/v5/public/event` | `publicTrade.{symbol}` | Публічні угоди |
| private | `order.event` | Ордери |
| private | `execution.event` | Виконання |
| private | `position.event` | Позиції |

## Сервісні групи: 44 endpoint-и

Більшість цих груп корисна лише партнерам Bybit, тож додавати їх варто тоді, коли є відповідний акаунт для перевірки.

### broker (11)

Методи Exchange Broker потребують master-акаунта брокера. Дані про IP Bybit віддає лише на запит з адреси, яка вже є у whitelist.

| Метод | Шлях | Призначення |
| --- | --- | --- |
| GET | `/v5/broker/account-info` | Дані акаунта |
| GET | `/v5/broker/earnings-info` | Заробіток брокера |
| GET | `/v5/broker/asset/query-sub-member-deposit-record` | Депозити субакаунтів |
| GET | `/v5/broker/apilimit/query-cap` | Загальний ліміт запитів |
| GET | `/v5/broker/apilimit/query-all` | Ліміти всіх UID |
| POST | `/v5/broker/apilimit/set` | Встановити ліміт |
| POST | `/v5/broker/award/info` | Параметри ваучера |
| POST | `/v5/broker/award/distribute-award` | Видати ваучер |
| POST | `/v5/broker/award/distribution-record` | Видані ваучери |
| GET | `/v5/broker/whitelist/ip` | Whitelist IP |
| GET | `/v5/broker/ip/changelog` | Історія змін IP |

### affiliate (2)

Ключ створюється з master UID і може мати лише право `Affiliate`.

| Метод | Шлях | Призначення |
| --- | --- | --- |
| GET | `/v5/affiliate/aff-user-list` | Залучені користувачі |
| GET | `/v5/affiliate/affiliate-sub-list` | Субпартнери |

### referral (4)

| Метод | Шлях | Призначення |
| --- | --- | --- |
| POST | `/v5/referral/user/identity-profile` | Реферальний профіль |
| POST | `/v5/referral/user/invitations` | Запрошені користувачі |
| POST | `/v5/referral/commission/records` | Комісійні |
| POST | `/v5/referral/campaign/rewards` | Правила й нагороди кампаній |

### card (8)

| Метод | Шлях | Призначення |
| --- | --- | --- |
| POST | `/v5/card/list` | Картки |
| POST | `/v5/card/limit/get` | Ліміти картки |
| POST | `/v5/card/transaction/query-asset-records` | Операції за карткою |
| POST | `/v5/card/reward/points/balance` | Баланс балів |
| POST | `/v5/card/reward/points/records` | Історія балів |
| POST | `/v5/card/reward/points/tier` | Рівень програми |
| POST | `/v5/card/reward/point/cashback/detail` | Деталі cashback |
| POST | `/v5/card/reward/mall/item/list` | Товари за бали |

Суми в `limit/get` приходять числами JSON, а не рядками, і можуть бути `null`.

### fiat (7)

Котирування приймається лише з ключем master UID.

| Метод | Шлях | Призначення |
| --- | --- | --- |
| GET | `/v5/fiat/query-coin-list` | Торгові пари |
| GET | `/v5/fiat/reference-price` | Орієнтовна ціна |
| POST | `/v5/fiat/quote-apply` | Запросити котирування |
| POST | `/v5/fiat/trade-execute` | Підтвердити обмін |
| GET | `/v5/fiat/trade-query` | Статус обміну |
| GET | `/v5/fiat/query-trade-history` | Історія обмінів |
| GET | `/v5/fiat/balance-query` | Баланс |

### compliance і file (5)

Файли для апеляції завантажуються у три кроки:

1. Отримати `resourceId` і адресу через `get-file-upload-sign`.
2. Надіслати файл методом PUT на цю адресу в S3.
3. Підтвердити завантаження через `report-file-upload`.

Повторно подати апеляцію зі статусом `COMMITTED` не можна.

| Метод | Шлях | Призначення |
| --- | --- | --- |
| POST | `/v5/file/get-file-upload-sign` | Отримати адресу для завантаження |
| POST | `/v5/file/report-file-upload` | Підтвердити завантаження |
| GET | `/v5/compliance/appeal/list` | Апеляції |
| GET | `/v5/compliance/appeal/detail` | Деталі апеляції |
| POST | `/v5/compliance/appeal/commit` | Подати матеріали |

Приватний WebSocket-топік `fiat.compliance.appeal` повідомляє про статуси `PENDING`, `REJECTED`, `PASS`, `REFUSE` і `DISUSED`. Про `COMMITTED` повідомлення не надходить.

### ins (4)

Група призначена для інституційних клієнтів і потребує ключа головного акаунта.

| Метод | Шлях | Призначення |
| --- | --- | --- |
| GET | `/v5/ins/connection-limit` | Ліміт з'єднань (1 запит на хвилину) |
| GET | `/v5/ins/whitelist/ip` | Whitelist IP |
| GET | `/v5/ins/ip/changelog` | Історія змін IP |
| GET | `/v5/ins/liquidity/performance` | Погодинні показники ліквідності |

### fht: податкові звіти (3)

Звіти готуються асинхронно: `batch_create` повертає `batchId`, а `batch_query` треба опитувати раз на 30 секунд. Обробку завершено, коли кожне завдання має статус `2` або `-1`.

| Метод | Шлях | Призначення |
| --- | --- | --- |
| POST | `/v5/fht/compliance/tax/private/batch_create` | Замовити звіти, період до 12 місяців |
| GET | `/v5/fht/compliance/tax/private/batch_query` | Стан і адреси файлів |
| POST | `/fht/compliance/tax/v3/private/registertime` | Дата реєстрації користувача |

Новий пакет не можна замовити, доки не завершено попередній: біржа поверне код `400004`. Останній шлях у таблиці справді не має префікса `/v5`.

## Що не реалізовувати

Документація досі містить 33 endpoint-и, які вже вимкнено або замінено. Код для них був би застарілим одразу.

| Група або шлях | Endpoint-ів | Причина | Заміна |
| --- | --- | --- | --- |
| `/v5/spread/*` | 12 | Вимкнено 01.12.2026 |  |
| `/v5/crypto-loan/*` | 11 | Старе покоління позик | `crypto-loan-common`, `crypto-loan-fixed`, `crypto-loan-flexible` |
| `/v5/lending/*` | 6 | Сторінки перенесено до архівних |  |
| `/v5/ins-loan/ensure-tokens` | 1 | Замінено | `/v5/ins-loan/ensure-tokens-convert` |
| `/v5/ins-loan/ltv` | 1 | Замінено | `/v5/ins-loan/ltv-convert` |
| `/v5/broker/earning-record` | 1 | Замінено | `/v5/broker/earnings-info` |
| `/v5/system/status` | 1 | Вимкнено 17.12.2026 |  |

Leveraged Tokens теж не потрібні: Bybit вимкнув їх 04.07.2025. У клієнті від них лишився порожній сервіс `V5().SpotLeverageToken()`.

## Ризики та потрібні рішення

Головний ризик – відповіді, які не вкладаються у звичну обгортку `retCode` / `result`. Для них загальна перевірка `checkV5ResponseBody` може прийняти помилку за успіх.

| Де | Що не так | Що робити |
| --- | --- | --- |
| `/v5/dca/create-bot` | Немає `retCode`; є `status_code`, `debug_msg` і числовий `bot_id` | Окрема структура й власна перевірка `status_code` |
| Решта ботів | Помилка всередині `result.status_code` при `retCode` 0; успіх – 0 або 200 залежно від методу | Перевіряти `status_code` і повертати помилку |
| `/v5/earn/hold-to-earn/yield-history` | Немає обгортки, поля лежать на верхньому рівні | Окрема структура відповіді |
| `rfq`, `ins`, `broker`, `fiat`, `alpha` | У частини методів `result` – масив | Тип результату – slice |
| `/v5/fiat/query-trade-history` | У прикладі інший шлях: `/v5/fiat/trade-query-history` | Перевірити обидва на реальному API |
| `rwa/stocks/convert/submit`, `rfq/config`, `ins-loan` (3 методи) | Приклад у документації – невалідний JSON | Виправити приклад у тесті, звірити з реальною відповіддю |
| `/v5/earn/token/product`, `/v5/earn/rwa/product` | Без підпису частина полів порожня | Підписувати запит, якщо клієнт має ключ |

Методи, де `result` є масивом:

- `rfq`: `cancel-all-rfq`, `cancel-all-quotes`
- `ins`: `whitelist/ip`, `connection-limit`
- `broker`: `whitelist/ip`
- `fiat`: `query-trade-history`, `balance-query`
- `alpha/trade`: `pay-token-list`, `biz-token-list`
- `alpha/prediction`: `token-price`, `pay-token-list`, `order-book`

Для груп з обмеженим доступом integration-тести без відповідного акаунта неможливі. Їхні методи будуть перевірені лише на прикладах з документації, і це варто зазначити в README.

### Потрібні рішення

1. **Які групи потрібні.** Рекомендація – почати з `rfq`, `strategy`, `earn` і `crypto-loan-*`, а решту додавати на запит.
2. **Чи додавати групи без доступу для перевірки.** Це `rwa`, `event`, `broker`, `affiliate`, `ins`, `ins-loan` і `compliance`. Рекомендація – не додавати, доки немає акаунта, на якому їх можна випробувати.
