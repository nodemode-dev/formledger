# Money in FormLedger

Package `internal/money` (v0.4.0). It carries out B-MONEY-01 and B-MONEY-02 in `docs/BEHAVIOURS.md` and gives the rounding tools that B-MONEY-03 will use.

## The rules in plain words

1. An amount is a whole number of the currency's minor unit plus a three-letter ISO 4217 code. 10.50 USD is stored as `1050` with `USD`. 500 JPY is stored as `500` with `JPY`, because the yen has no minor unit. 1.234 KWD is stored as `1234` with `KWD`, because the Kuwaiti dinar has three decimals.
2. A float never holds an amount. Text is turned into an integer digit by digit, and every sum, split and rate works on integers.
3. The number of decimals for each code comes from the table in `internal/money/currency.go`, copied from ISO 4217 List One (see Sources). A code that is not in the table is refused. The default currency is `money.DefaultCurrency`, `USD`.
4. Amounts in different currencies are never added, subtracted or compared. The answer is an error, not a converted number.
5. A result that would not fit in a signed 64-bit integer is an error, never a wrapped number.

## Reading text: `Parse(s, code)`

Accepted: an optional `-` or `+`, digits, an optional decimal point with at most the currency's number of decimals after it. Spaces around the value are ignored.

| Input | Currency | Result |
| --- | --- | --- |
| `10.5` | USD | `1050` |
| `-0.07` | USD | `-7` |
| `.5` | USD | `50` |
| `1234` | JPY | `1234` |
| `-0.005` | BHD | `-5` |
| `12.5` | JPY | error: too many decimal places (JPY allows 0) |
| `1.2345` | BHD | error: too many decimal places (BHD allows 3) |
| `1,000.00` | USD | error: not a plain decimal number (separators are not guessed) |
| `1e3`, `5.`, empty | USD | error |
| `1.00` | XYZ | error: unknown currency |
| `92233720368547758.08` | USD | error: the amount is too large |

Adding 0.1 and 0.2 USD gives exactly `30`, written `0.30`.

## Writing text: `Format` and `FormatGrouped`

`Format(minor, code)` writes exactly the currency's decimals and no separators: `Format(-7, "USD")` is `-0.07`, `Format(5, "KWD")` is `0.005`, `Format(1234567, "JPY")` is `1234567`. This is the form for files and exchange.

`FormatGrouped(minor, code, sep)` adds a thousands separator (comma when `sep` is empty) for display only: `FormatGrouped(123456789012, "USD", "")` is `1,234,567,890.12`.

## The `Amount` type

`Amount{Minor, Currency}` with `Add`, `Sub`, `Neg`, `Cmp` and `IsZero`. `Add`, `Sub` and `Cmp` refuse two different codes; `Add`, `Sub` and `Neg` refuse overflow. `AddMinor` and `SubMinor` do the same checked arithmetic on bare integers. `Sum(code, amounts...)` totals a list in one expected currency and refuses any other code. `Amount.Allocate(weights)` and `Amount.MulRate(numerator, denominator, mode)` do what `Allocate` and `MulRate` below do and keep the currency on the result.

In JSON an amount is `{"minor": 1050, "currency": "USD"}`. Reading JSON refuses a `minor` that is not an integer: `1050.5`, `1050.0`, `1e3`, `"1050"` and `null` are all errors, and so is a missing key or an unknown code. `MinorFromJSON` applies the same check to a single integer field.

## Splitting: `Allocate(total, weights)`

The parts always add up to the total exactly. Each part first gets its share rounded down; the units left over go one each to the parts with the largest remainders, the earlier part first on a tie.

- 100 into three equal weights: `[34, 33, 33]`.
- -100 into three equal weights: `[-34, -33, -33]`.
- 101 by weights 3, 0, 7: `[30, 0, 71]`.
- Weights that are all zero or negative are an error.

## Rates: `MulRate(minor, numerator, denominator, mode)`

Multiplies by the fraction numerator/denominator and rounds once to a whole minor unit. A rate of 8.25 percent is `825, 10000`. The denominator must be positive.

- `HalfUp`: a half rounds away from zero. 2.50 becomes 3, -2.50 becomes -3.
- `HalfEven`: a half rounds to the even neighbour. 2.50 becomes 2, 3.50 becomes 4.
- 8.25 percent of 1000 is 82.5: `HalfEven` gives `82`, `HalfUp` gives `83`.

Which mode a document uses is decided by the tax and rounding work in a later phase.

## Sources

- **ISO 4217 List One**, published by SIX Group as the ISO 4217 maintenance agency: `https://www.six-group.com/dam/download/financial-information/data-center/iso-currrency/lists/list-one.xml`, published 2026-09-17, fetched 2026-11-27. The table holds every code from it that has a numeric minor unit (165 codes). Codes marked N.A. (precious metals, test and no-currency codes such as XAU, XTS, XXX) are left out.
- **Unicode CLDR**, `common/supplemental/supplementalData.xml` (currency fractions), fetched 2026-11-27 from the unicode-org/cldr repository, as the independent second source for the zero- and three-decimal currencies.

Cross-check of the two sources:

- Zero decimals in ISO List One: BIF, CLP, DJF, GNF, ISK, JPY, KMF, KRW, PYG, RWF, UGX, UYI, VND, VUV, XAF, XOF, XPF. CLDR gives 0 for every one of them.
- Three decimals in ISO List One: BHD, IQD, JOD, KWD, LYD, OMR, TND. CLDR gives 3 for all but IQD, where it gives 0. FormLedger follows ISO (3), because a stored amount must match the standard's minor unit.
- Four decimals in ISO List One: CLF, UYW. CLDR gives 4 for both.
- CLDR gives display digits of 0 for some codes ISO keeps at 2 (for example HUF, IDR, COP). That is a display choice; FormLedger stores the ISO minor unit.
- The two-decimal codes rest on ISO List One alone. Note: This claim is supported by a single source and could not be independently corroborated.
