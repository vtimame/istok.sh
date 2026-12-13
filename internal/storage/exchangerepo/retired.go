package exchangerepo

import "github.com/vtimame/istok.sh/internal/exchange"

// retiredTables were exported by older releases and dropped since. A hub keeps
// what older devices pushed, so pulled rows of these tables are skipped
// instead of failing the sync.
var retiredTables = map[string]bool{
	// Migration 00019 dropped retrieved code from task snapshots.
	"context_snapshot_retrieval_metadata": true,
}

// retireColumns drops columns that older releases exported and this one
// dropped, the way the migration that dropped them changed local rows.
func retireColumns(tableName string, rows []exchange.Row) {
	if tableName != "context_snapshot_assembly_metadata" {
		return
	}

	// Migration 00019: totals no longer count retrieved code, and a bounded
	// total budget is the durable budget.
	for _, row := range rows {
		retrievalBytes, hasBytes := normalize(row["retrieval_bytes"]).(int64)
		totalBytes, hasTotal := normalize(row["total_bytes"]).(int64)
		if hasBytes && hasTotal {
			row["total_bytes"] = totalBytes - retrievalBytes
		}

		retrievalBudget, hasBudget := normalize(row["retrieval_budget_bytes"]).(int64)
		durableBudget, hasDurableBudget := normalize(row["durable_budget_bytes"]).(int64)
		totalBudget, hasTotalBudget := normalize(row["total_budget_bytes"]).(int64)
		if hasBudget && hasDurableBudget && hasTotalBudget && totalBudget == durableBudget+retrievalBudget {
			row["total_budget_bytes"] = durableBudget
		}

		delete(row, "retrieval_bytes")
		delete(row, "retrieval_budget_bytes")
	}
}
