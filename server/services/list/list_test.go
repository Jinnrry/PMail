package list

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Jinnrry/pmail/dto"
	"github.com/Jinnrry/pmail/utils/context"
)

func TestCountQueryUsesUnpaginatedListFilters(t *testing.T) {
	ctx := &context.Context{UserID: 42}
	tag := dto.SearchTag{Type: 1, Status: -1, GroupId: -1}
	page, pageArgs := genSQL(ctx, false, tag, "invoice", false, 10, 10)
	count, countArgs := genSQL(ctx, true, tag, "invoice", false, 10, 10)
	_, filters, ok := strings.Cut(page, " from ")
	filters, pagination, sorted := strings.Cut(filters, " order by ")
	if !ok || !sorted || !strings.Contains(pagination, "LIMIT 10 OFFSET 10") {
		t.Fatalf("expected a sorted, paginated list query: %s", page)
	}
	if count != "select count(1) from "+filters || !reflect.DeepEqual(countArgs, pageArgs) {
		t.Fatalf("count query does not match the list filters: %s %v", count, countArgs)
	}
}
