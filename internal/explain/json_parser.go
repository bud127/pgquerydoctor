package explain

import (
	"encoding/json"
	"fmt"
)

type planNode struct {
	Type        string     `json:"Node Type"`
	Relation    string     `json:"Relation Name"`
	Rows        int64      `json:"Plan Rows"`
	SortMethod  string     `json:"Sort Method"`
	SortSpace   string     `json:"Sort Space Type"`
	SharedHit   *int64     `json:"Shared Hit Blocks"`
	SharedRead  *int64     `json:"Shared Read Blocks"`
	LocalHit    *int64     `json:"Local Hit Blocks"`
	LocalRead   *int64     `json:"Local Read Blocks"`
	TempRead    *int64     `json:"Temp Read Blocks"`
	TempWritten *int64     `json:"Temp Written Blocks"`
	Plans       []planNode `json:"Plans"`
}

func parseJSON(raw string) PlanInfo {
	var plans []struct {
		Plan          planNode
		PlanningTime  float64 `json:"Planning Time"`
		ExecutionTime float64 `json:"Execution Time"`
	}
	if err := json.Unmarshal([]byte(raw), &plans); err != nil {
		return PlanInfo{Raw: raw, ParseError: fmt.Errorf("invalid EXPLAIN JSON: %w", err)}
	}
	if len(plans) != 1 {
		return PlanInfo{Raw: raw, ParseError: fmt.Errorf("expected one EXPLAIN plan, got %d", len(plans))}
	}

	plan := plans[0]
	p := PlanInfo{Raw: raw, PlanningTimeMS: plan.PlanningTime, ExecutionTimeMS: plan.ExecutionTime}
	if err := p.visit(plan.Plan, make(map[string]bool)); err != nil {
		return PlanInfo{Raw: raw, ParseError: err}
	}
	return p
}

func (p *PlanInfo) visit(n planNode, seen map[string]bool) error {
	switch n.Type {
	case "":
		return fmt.Errorf("EXPLAIN JSON node missing Node Type")
	case "Seq Scan":
		p.HasSeqScan = true
		if n.Relation != "" && !seen[n.Relation] {
			p.SeqScanTables = append(p.SeqScanTables, n.Relation)
			seen[n.Relation] = true
		}
	case "Index Scan", "Index Only Scan":
		p.HasIndexScan = true
	case "Bitmap Heap Scan":
		p.HasBitmapHeapScan = true
	case "Nested Loop":
		p.HasNestedLoop = true
	case "Hash Join":
		p.HasHashJoin = true
	case "Sort", "Incremental Sort":
		p.HasSort = true
	}
	if n.SortMethod == "external merge" || n.SortSpace == "Disk" {
		p.HasExternalMerge = true
	}
	if n.SharedHit != nil || n.SharedRead != nil || n.LocalHit != nil || n.LocalRead != nil ||
		n.TempRead != nil || n.TempWritten != nil {
		p.HasBuffers = true
	}
	if (n.TempRead != nil && *n.TempRead > 0) || (n.TempWritten != nil && *n.TempWritten > 0) {
		p.HasTempIO = true
	}
	// The first rows= field in a text plan is the estimate, not Actual Rows.
	if n.Rows >= highRowThreshold {
		p.HighRowNodes = append(p.HighRowNodes, fmt.Sprintf("%s rows=%d", n.Type, n.Rows))
	}
	for _, child := range n.Plans {
		if err := p.visit(child, seen); err != nil {
			return err
		}
	}
	return nil
}
