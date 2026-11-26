package pay

import (
	"os"
	"testing"
)

func TestGenerateAndVerifySign(t *testing.T) {
	old := os.Getenv("PAY_SIGN_KEY")
	_ = os.Setenv("PAY_SIGN_KEY", "test-secret")
	t.Cleanup(func() { _ = os.Setenv("PAY_SIGN_KEY", old) })

	params := map[string]string{"order_no": "order-1", "amount": "100", "trade_no": "trade-1"}
	sign := GenerateSign(params)
	if !VerifySign(params, sign) {
		t.Fatal("expected generated signature to verify")
	}
	params["amount"] = "101"
	if VerifySign(params, sign) {
		t.Fatal("expected altered parameters to fail verification")
	}
}

func TestVerifyEmptySign(t *testing.T) {
	if VerifySign(map[string]string{"x": "y"}, "") {
		t.Fatal("empty signature must fail")
	}
}
