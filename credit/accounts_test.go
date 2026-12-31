package credit_test

import (
	"app/credit"
	"go.laravel.com/numeric"
	"testing"
)

func TestSettlementAllocationsPreserveFinalMinorUnit(t *testing.T) {
	var previous int64
	var total int64
	for i := int64(1); i <= 3; i++ {
		next, err := credit.Portion(100, numeric.FromInt(i), numeric.FromInt(3))
		if err != nil {
			t.Fatal(err)
		}
		part := next - previous
		if part < 0 {
			t.Fatal("negative settlement allocation")
		}
		total += part
		previous = next
	}
	if total != 100 {
		t.Fatalf("partial settlements lost a minor unit: %d", total)
	}
	if _, err := credit.Minor(numeric.MustParse("9223372036854775808")); err == nil {
		t.Fatal("monetary overflow accepted")
	}
}
func TestSplitSettlementNeverExceedsPartialInvoice(t *testing.T) {
	c, d, err := credit.Split(1, 1, 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	if c+d != 1 {
		t.Fatalf("partial settlement exceeds invoice: credit=%d deposit=%d", c, d)
	}
	c, d, err = credit.Split(1, 1, 2, 2)
	if err != nil || c != 1 || d != 1 {
		t.Fatalf("final settlement lost money: %d %d %v", c, d, err)
	}
}
