package consumer

import (
	"reflect"
	"strconv"
	"testing"

	fp "github.com/TeaEntityLab/fpGo/v2"
)

func TestRunningTotals(t *testing.T) {
	values, err := fp.TryMap(strconv.Atoi, "2", "-2", "3")
	if err != nil {
		t.Fatal(err)
	}
	totals := fp.Scan(func(sum, n int) int { return sum + n }, 1, values...)
	if !reflect.DeepEqual(totals, []int{1, 3, 1, 4}) {
		t.Fatalf("unexpected running totals: %v", totals)
	}
}
