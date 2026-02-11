package pgxadapter

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// UpdatePolicy updates a policy rule from storage.
func (a *Adapter) UpdatePolicy(sec string, ptype string, oldRule, newRule []string) error {
	return a.UpdatePolicyCtx(context.Background(), sec, ptype, oldRule, newRule)
}

// UpdatePolicyCtx updates a policy rule from storage with context.
func (a *Adapter) UpdatePolicyCtx(ctx context.Context, sec string, ptype string, oldRule, newRule []string) error {
	tx, err := a.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if err := a.updatePolicy(ctx, tx, ptype, oldRule, newRule); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

// UpdatePolicies updates some policy rules to database, like db, redis.
func (a *Adapter) UpdatePolicies(sec string, ptype string, oldRules, newRules [][]string) error {
	return a.UpdatePoliciesCtx(context.Background(), sec, ptype, oldRules, newRules)
}

// UpdatePoliciesCtx updates some policy rules to database with context.
func (a *Adapter) UpdatePoliciesCtx(ctx context.Context, sec string, ptype string, oldRules, newRules [][]string) error {
	tx, err := a.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	for i := range oldRules {
		if err := a.updatePolicy(ctx, tx, ptype, oldRules[i], newRules[i]); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

// UpdateFilteredPolicies deletes old rules and adds new rules.
func (a *Adapter) UpdateFilteredPolicies(sec string, ptype string, newRules [][]string, fieldIndex int, fieldValues ...string) ([][]string, error) {
	return a.UpdateFilteredPoliciesCtx(context.Background(), sec, ptype, newRules, fieldIndex, fieldValues...)
}

// UpdateFilteredPoliciesCtx deletes old rules and adds new rules with context.
func (a *Adapter) UpdateFilteredPoliciesCtx(ctx context.Context, sec string, ptype string, newRules [][]string, fieldIndex int, fieldValues ...string) ([][]string, error) {
	tx, err := a.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// Delete old rules
	query := fmt.Sprintf("DELETE FROM %s WHERE ptype = $1", a.tableName)
	args := []interface{}{ptype}
	argIndex := 2

	for i, v := range fieldValues {
		if v != "" {
			query += fmt.Sprintf(" AND v%d = $%d", fieldIndex+i, argIndex)
			args = append(args, v)
			argIndex++
		}
	}

	if _, err := tx.Exec(ctx, query, args...); err != nil {
		return nil, err
	}

	// Add new rules
	var rows [][]interface{}
	for _, rule := range newRules {
		rows = append(rows, a.genRow(ptype, rule))
	}

	// Only copy if there are new rules
	if len(rows) > 0 {
		_, err = tx.CopyFrom(
			ctx,
			pgx.Identifier{a.tableName},
			[]string{"ptype", "v0", "v1", "v2", "v3", "v4", "v5"},
			pgx.CopyFromRows(rows),
		)
		if err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return nil, nil
}
