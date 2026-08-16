package record

import (
	"reflect"
	"testing"
)

// TestSplitKeepsADelimiterInsideAQuotedField checks that a quoted field may contain
// the delimiter, which is the whole reason a quote character exists.
func TestSplitKeepsADelimiterInsideAQuotedField(t *testing.T) {
	dialect := Dialect{Delimiter: ',', Quote: '"', Escape: '\\'}
	line := `alpha,north,"holds 120 units, split across two pallets"`
	fields, err := Split(line, dialect)
	if err != nil {
		t.Fatalf("Split: %v", err)
	}
	want := []string{"alpha", "north", "holds 120 units, split across two pallets"}
	if !reflect.DeepEqual(fields, want) {
		t.Fatalf("Split = %v (%d fields), want %v (%d fields)",
			fields, len(fields), want, len(want))
	}
}
