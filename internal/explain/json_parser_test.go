package explain

import (
	"slices"
	"testing"
)

func TestParseJSON(t *testing.T) {
	raw := ` [
	  {"Plan": {
	    "Node Type": "Nested Loop",
	    "Plans": [
	      {"Node Type": "Sort", "Sort Method": "external merge",
	       "Sort Space Type": "Disk", "Temp Written Blocks": 8,
	       "Plans": [{"Node Type": "Seq Scan", "Relation Name": "orders",
	                  "Plan Rows": 100000, "Actual Rows": 30}]},
	      {"Node Type": "Index Only Scan", "Shared Hit Blocks": 5}
	    ]
	  }, "Planning Time": 0.125, "Execution Time": 12.5}
	]`
	p := Parse(raw)
	if !p.HasNestedLoop || !p.HasSort || !p.HasExternalMerge || !p.HasTempIO ||
		!p.HasBuffers || !p.HasSeqScan || !p.HasIndexScan || p.HasHashJoin || p.HasBitmapHeapScan {
		t.Fatalf("unexpected flags: %+v", p)
	}
	if p.Raw != raw || p.PlanningTimeMS != 0.125 || p.ExecutionTimeMS != 12.5 ||
		!slices.Equal(p.SeqScanTables, []string{"orders"}) || len(p.HighRowNodes) != 1 {
		t.Fatalf("unexpected plan details: %+v", p)
	}
}

func TestParseJSONUsesNodeProperties(t *testing.T) {
	p := Parse(`[{"Plan":{"Node Type":"Hash Join","Plans":[
		{"Node Type":"Seq Scan","Relation Name":"a","Shared Hit Blocks":0,"Temp Read Blocks":0},
		{"Node Type":"Seq Scan","Relation Name":"a"},
		{"Node Type":"Bitmap Heap Scan","Filter":"(note = 'Nested Loop Sort temp Index Scan')"}
	]}}]`)
	if !p.HasHashJoin || !p.HasBitmapHeapScan || !p.HasBuffers || p.HasIndexScan ||
		p.HasTempIO || p.HasSort || p.HasNestedLoop || !slices.Equal(p.SeqScanTables, []string{"a"}) {
		t.Fatalf("unexpected plan: %+v", p)
	}
}
