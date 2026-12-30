package consumer

import (
	"reflect"
	"strconv"
	"testing"

	fp "github.com/TeaEntityLab/fpGo"
)

func TestRunningTotals(t *testing.T) {
	values, err := fp.TryMap(func(v interface{}) (interface{}, error) {
		return strconv.Atoi(v.(string))
	}, "2", "-2", "3")
	if err != nil {
		t.Fatal(err)
	}
	totals := fp.Scan(func(sum, n interface{}) interface{} {
		return sum.(int) + n.(int)
	}, 1, values...)
	if !reflect.DeepEqual(totals, []interface{}{1, 3, 1, 4}) {
		t.Fatalf("unexpected running totals: %v", totals)
	}
}
