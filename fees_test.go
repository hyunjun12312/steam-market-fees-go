package steammarketfees

import (
	"errors"
	"math"
	"testing"
)

func TestQuoteForSellerReceiptDefaultExample(t *testing.T) {
	quote, err := QuoteForSellerReceipt(100, DefaultConfig)
	if err != nil {
		t.Fatalf("QuoteForSellerReceipt returned an error: %v", err)
	}

	want := Quote{
		SellerReceives: 100,
		SteamFee:       5,
		PublisherFee:   10,
		TotalFees:      15,
		BuyerPays:      115,
	}
	if quote != want {
		t.Fatalf("QuoteForSellerReceipt() = %+v, want %+v", quote, want)
	}
}

func TestQuoteForSellerReceiptMinimums(t *testing.T) {
	quote, err := QuoteForSellerReceipt(1, DefaultConfig)
	if err != nil {
		t.Fatalf("QuoteForSellerReceipt returned an error: %v", err)
	}
	if quote.BuyerPays != 3 || quote.SteamFee != 1 || quote.PublisherFee != 1 {
		t.Fatalf("minimum quote = %+v", quote)
	}
}

func TestQuoteForBuyerTotalExactReverse(t *testing.T) {
	quote, err := QuoteForBuyerTotal(115, DefaultConfig)
	if err != nil {
		t.Fatalf("QuoteForBuyerTotal returned an error: %v", err)
	}
	if quote.SellerReceives != 100 || quote.TotalFees != 15 {
		t.Fatalf("reverse quote = %+v", quote)
	}
}

func TestQuoteForBuyerTotalReconcilesRemainder(t *testing.T) {
	quote, err := QuoteForBuyerTotal(114, DefaultConfig)
	if err != nil {
		t.Fatalf("QuoteForBuyerTotal returned an error: %v", err)
	}
	if quote.BuyerPays != quote.SellerReceives+quote.TotalFees {
		t.Fatalf("quote does not reconcile: %+v", quote)
	}
}

func TestPublisherRateCanBeDisabled(t *testing.T) {
	config := DefaultConfig
	config.PublisherRateBPS = 0
	quote, err := QuoteForSellerReceipt(100, config)
	if err != nil {
		t.Fatalf("QuoteForSellerReceipt returned an error: %v", err)
	}
	if quote.PublisherFee != 0 || quote.BuyerPays != 105 {
		t.Fatalf("quote with publisher disabled = %+v", quote)
	}
}

func TestRejectsNegativeAmount(t *testing.T) {
	_, err := QuoteForSellerReceipt(-1, DefaultConfig)
	if !errors.Is(err, ErrNegativeAmount) {
		t.Fatalf("error = %v, want ErrNegativeAmount", err)
	}
}

func TestRejectsBuyerTotalBelowMinimum(t *testing.T) {
	_, err := QuoteForBuyerTotal(1, DefaultConfig)
	if !errors.Is(err, ErrUnrepresentableTotal) {
		t.Fatalf("error = %v, want ErrUnrepresentableTotal", err)
	}
}

func TestRejectsOverflow(t *testing.T) {
	_, err := QuoteForSellerReceipt(math.MaxInt64, DefaultConfig)
	if err == nil {
		t.Fatal("expected an overflow error")
	}
}
