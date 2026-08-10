package zarinpal

import (
	"fmt"

	"github.com/ssmns/payment-gateway-sdk/gateway"
)

const transactionsQuery = `
query GetTransactions($terminal_id: ID!, $filter: FilterEnum, $limit: Int, $offset: Int) {
    Session(terminal_id: $terminal_id, filter: $filter, limit: $limit, offset: $offset) {
        id, status, amount, description, created_at
    }
}`

// ListTransactions retrieves a list of transactions via GraphQL.
func (g *Gateway) ListTransactions(in gateway.ListTransactionsInput) ([]gateway.Transaction, error) {
	if err := requireField("terminal_id", in.TerminalID); err != nil {
		return nil, err
	}

	vars := map[string]any{"terminal_id": in.TerminalID}
	if in.Filter != "" {
		vars["filter"] = in.Filter
	}
	if in.Limit != 0 {
		vars["limit"] = in.Limit
	}
	if in.Offset != 0 {
		vars["offset"] = in.Offset
	}

	resp, err := g.doGraphQL(transactionsQuery, vars)
	if err != nil {
		return nil, err
	}

	d, _ := resp["data"].(map[string]any)
	sessions, _ := d["Session"].([]any)

	var out []gateway.Transaction
	for _, s := range sessions {
		m, ok := s.(map[string]any)
		if !ok {
			continue
		}
		amt, _ := m["amount"].(float64)
		out = append(out, gateway.Transaction{
			ID:          fmt.Sprint(m["id"]),
			Status:      fmt.Sprint(m["status"]),
			Amount:      int64(amt),
			Description: fmt.Sprint(m["description"]),
			CreatedAt:   fmt.Sprint(m["created_at"]),
		})
	}
	return out, nil
}
