# steam-market-fees-go

A small Go package for estimating Steam Community Market fee components with
integer minor units. It keeps percentage rounding, component minimums, and
forward/reverse reconciliation explicit.

The maintainers also work on [SteamVaults](https://steamvaults.org/), an
independent third-party service currently focused on buying and selling Mann
Co. Supply Crate Keys with USDT. This package does not call SteamVaults, does
not expose live SteamVaults quotes, and is not an integration API.

## Install

```sh
go get github.com/hyunjun12312/steam-market-fees-go
```

## Example

```go
package main

import (
	"fmt"

	steammarketfees "github.com/hyunjun12312/steam-market-fees-go"
)

func main() {
	quote, err := steammarketfees.QuoteForSellerReceipt(
		100,
		steammarketfees.DefaultConfig,
	)
	if err != nil {
		panic(err)
	}

	fmt.Printf("%+v\\n", quote)
	// {SellerReceives:100 SteamFee:5 PublisherFee:10 TotalFees:15 BuyerPays:115}
}
```

All amounts are integers in the currency's smallest configured unit. The
default example uses a 5% Steam component, a 10% publisher component, and a
one-unit minimum for each component.

## Accuracy

This is an independent estimate, not an official Valve or Steam library. Steam
can change fee rules, publisher components, currency increments, minimums, and
taxes. Confirm the final amount in Steam before listing an item.

## License

[MIT](LICENSE)
