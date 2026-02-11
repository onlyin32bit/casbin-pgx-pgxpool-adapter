package pgxadapter

import (
	"context"
	"fmt"
	"strings"

	"github.com/casbin/casbin/v3/model"
	"github.com/casbin/casbin/v3/persist"
	"github.com/jackc/pgx/v5"
)

// LoadPolicy loads all policy rules from the storage.
func (a *Adapter) LoadPolicy(model model.Model) error {
	return a.LoadPolicyCtx(context.Background(), model)
}

// LoadPolicyCtx loads all policy rules from the storage with context.
func (a *Adapter) LoadPolicyCtx(ctx context.Context, model model.Model) error {
	rows, err := a.pool.Query(ctx, fmt.Sprintf("SELECT ptype, v0, v1, v2, v3, v4, v5 FROM %s", a.tableName))
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var ptype string
		// pgx scans NULLs as empty strings if scanning into string, which is what we want for casbin
		// effectively. However, casbin usually expects empty strings for missing values.
		// Let's use sql.NullString or just string pointers if we care about null vs empty,
		// but standard casbin practice is empty string.
		// pgx will error if source is null and dest is string.
		// So we must scan into *string or pgtype.Text.
		// For simplicity, let's scan into *string and convert to string.
		var pV0, pV1, pV2, pV3, pV4, pV5 *string

		if err := rows.Scan(&ptype, &pV0, &pV1, &pV2, &pV3, &pV4, &pV5); err != nil {
			return err
		}

		line := make([]string, 0, 7)
		line = append(line, ptype)
		if pV0 != nil {
			line = append(line, *pV0)
		} else {
			line = append(line, "")
		}
		if pV1 != nil {
			line = append(line, *pV1)
		} else {
			line = append(line, "")
		}
		if pV2 != nil {
			line = append(line, *pV2)
		} else {
			line = append(line, "")
		}
		if pV3 != nil {
			line = append(line, *pV3)
		} else {
			line = append(line, "")
		}
		if pV4 != nil {
			line = append(line, *pV4)
		} else {
			line = append(line, "")
		}
		if pV5 != nil {
			line = append(line, *pV5)
		} else {
			line = append(line, "")
		}

		// Trim trailing empty strings
		for len(line) > 1 && line[len(line)-1] == "" {
			line = line[:len(line)-1]
		}

		persist.LoadPolicyLine(strings.Join(line, ", "), model)
	}

	return rows.Err()
}

// SavePolicy saves all policy rules to the storage.
func (a *Adapter) SavePolicy(model model.Model) error {
	return a.SavePolicyCtx(context.Background(), model)
}

// SavePolicyCtx saves all policy rules to the storage with context.
func (a *Adapter) SavePolicyCtx(ctx context.Context, model model.Model) error {
	tx, err := a.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// Truncate table or delete all
	_, err = tx.Exec(ctx, fmt.Sprintf("DELETE FROM %s", a.tableName))
	if err != nil {
		return err
	}

	// Insert all rules
	// For efficiency, we could use CopyFrom, but let's stick to simple implementation first or batch insert.
	// Let's use CopyFrom for performance as it is the pgx way.

	var rows [][]interface{}

	for ptype, ast := range model["p"] {
		for _, rule := range ast.Policy {
			rows = append(rows, a.genRow(ptype, rule))
		}
	}

	for ptype, ast := range model["g"] {
		for _, rule := range ast.Policy {
			rows = append(rows, a.genRow(ptype, rule))
		}
	}

	_, err = tx.CopyFrom(
		ctx,
		pgx.Identifier{a.tableName},
		[]string{"ptype", "v0", "v1", "v2", "v3", "v4", "v5"},
		pgx.CopyFromRows(rows),
	)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

// AddPolicy adds a policy rule to the storage.
func (a *Adapter) AddPolicy(sec string, ptype string, rule []string) error {
	return a.AddPolicyCtx(context.Background(), sec, ptype, rule)
}

// AddPolicyCtx adds a policy rule to the storage with context.
func (a *Adapter) AddPolicyCtx(ctx context.Context, sec string, ptype string, rule []string) error {
	row := a.genRow(ptype, rule)
	_, err := a.pool.Exec(ctx, fmt.Sprintf("INSERT INTO %s (ptype, v0, v1, v2, v3, v4, v5) VALUES ($1, $2, $3, $4, $5, $6, $7)", a.tableName), row...)
	return err
}

// RemovePolicy removes a policy rule from the storage.
func (a *Adapter) RemovePolicy(sec string, ptype string, rule []string) error {
	return a.RemovePolicyCtx(context.Background(), sec, ptype, rule)
}

// RemovePolicyCtx removes a policy rule from the storage with context.
func (a *Adapter) RemovePolicyCtx(ctx context.Context, sec string, ptype string, rule []string) error {
	query := fmt.Sprintf("DELETE FROM %s WHERE ptype = $1", a.tableName)
	args := []interface{}{ptype}

	for i, v := range rule {
		query += fmt.Sprintf(" AND v%d = $%d", i, i+2)
		args = append(args, v)
	}

	_, err := a.pool.Exec(ctx, query, args...)
	return err
}

// RemoveFilteredPolicy removes policy rules that match the filter from the storage.
func (a *Adapter) RemoveFilteredPolicy(sec string, ptype string, fieldIndex int, fieldValues ...string) error {
	return a.RemoveFilteredPolicyCtx(context.Background(), sec, ptype, fieldIndex, fieldValues...)
}

// RemoveFilteredPolicyCtx removes policy rules that match the filter from the storage with context.
func (a *Adapter) RemoveFilteredPolicyCtx(ctx context.Context, sec string, ptype string, fieldIndex int, fieldValues ...string) error {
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

	_, err := a.pool.Exec(ctx, query, args...)
	return err
}
