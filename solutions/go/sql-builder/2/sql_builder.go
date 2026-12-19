package sqlbuilder

import (
	"strings"
)

// ColumnValue represents a single database column and its corresponding value
// to be used in SQL INSERT statements.
type ColumnValue struct {
	Column string
	Value  string
}

// BuildSelectQuery generates a valid SQL SELECT query for the specified table and columns.
// If the columns slice is empty or nil, it defaults to the wildcard "*".
func BuildSelectQuery(table string, columns []string) string {
	var query strings.Builder

	query.WriteString("SELECT ")

	if len(columns) == 0 {
		query.WriteByte('*')
	} else {
		query.WriteString(strings.Join(columns, ", "))
	}

	query.WriteByte(' ')
	query.WriteString("FROM ")
	query.WriteString(table)
	query.WriteByte(';')

	return query.String()
}

// BuildBatchInserts generates a slice of individual SQL INSERT statements for the provided rows.
// Empty rows are skipped, and values must be enclosed in single quotes.
func BuildBatchInserts(table string, rows [][]ColumnValue) (queries []string) {
	var insert strings.Builder

	for _, inserts := range rows {
		insert.WriteString("INSERT INTO ")
		insert.WriteString(table)
		insert.WriteString(" (")

		for i, col := range inserts {
			if i > 0 {
				insert.WriteString(", ")
			}
			insert.WriteString(col.Column)
		}

		insert.WriteString(") VALUES (")

		for i, col := range inserts {
			if i > 0 {
				insert.WriteString(", ")
			}
			insert.WriteByte('\'')
			insert.WriteString(col.Value)
			insert.WriteByte('\'')
		}

		insert.WriteString(");")
		queries = append(queries, insert.String())
		insert.Reset()
	}

	return queries
}
