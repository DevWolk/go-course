package memdb

import (
	"cmp"
	"database/sql/driver"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// The statements memdb understands. Keywords and names may be in any case,
// [..] is optional, | separates alternatives and ... repeats:
//
//	CREATE TABLE name (column INTEGER|TEXT [PRIMARY KEY] [NOT NULL], ...)
//	INSERT INTO name (column, ...) VALUES (value, ...), ...
//	SELECT *|column, ...|COUNT(*)|SUM(column) FROM name
//		[WHERE condition] [ORDER BY column [DESC]]
//	UPDATE name SET column = value, ... [WHERE condition]
//	DELETE FROM name [WHERE condition]
//
// A value is a number, a 'text', NULL, a column, a placeholder ?, or a sum of
// them such as total - ?. A condition is value = value, with <>, <, <=, > or
// >= in place of =, or value IS [NOT] NULL; AND and OR join conditions. An
// INTEGER PRIMARY KEY that INSERT leaves out gets the next number.

type tables map[string]*table

type table struct {
	cols []column
	rows []row // a row is replaced as a whole, never changed in place
}

type row []driver.Value

type column struct {
	name, kind   string // kind is INTEGER or TEXT
	key, notNull bool
}

func (ts tables) clone() tables {
	c := make(tables, len(ts))
	for name, t := range ts {
		c[name] = &table{cols: t.cols, rows: slices.Clone(t.rows)}
	}

	return c
}

func (t *table) index(name string) int {
	return slices.IndexFunc(t.cols, func(c column) bool { return c.name == name })
}

// check says why r cannot be stored as row number at, if it cannot.
func (t *table) check(r row, at int) error {
	for i, c := range t.cols {
		switch kind := kindOf(r[i]); {
		case kind == "NULL" && c.notNull:
			return fmt.Errorf("memdb: column %s cannot be NULL", c.name)
		case kind != "NULL" && kind != c.kind:
			return fmt.Errorf("memdb: column %s is %s, not %s", c.name, c.kind, kind)
		}

		for j, other := range t.rows {
			if c.key && j != at && other[i] == r[i] {
				return fmt.Errorf("memdb: there is already a row with %s = %v", c.name, r[i])
			}
		}
	}

	return nil
}

func kindOf(v driver.Value) string {
	switch v.(type) {
	case nil:
		return "NULL"
	case int64:
		return "INTEGER"
	case string:
		return "TEXT"
	default:
		return fmt.Sprintf("%T", v)
	}
}

// compare orders two values of the same kind. NULL comes before the rest.
func compare(a, b driver.Value) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil:
		return -1
	case b == nil:
		return 1
	}

	if n, ok := a.(int64); ok {
		return cmp.Compare(n, b.(int64))
	}

	return cmp.Compare(a.(string), b.(string))
}

var tokenPattern = regexp.MustCompile(`^('([^']|'')*'|[A-Za-z_][A-Za-z0-9_]*|[0-9]+|<>|<=|>=|[-+*=<>(),?])`)

// tokenize splits a statement into tokens and counts its placeholders, which
// become ?1, ?2 and so on.
func tokenize(text string) (tokens []string, params int, err error) {
	for {
		text = strings.TrimSpace(text)
		if strings.HasPrefix(text, "--") { // a comment ends with the line
			_, text, _ = strings.Cut(text, "\n")
			continue
		}

		if text == "" {
			return tokens, params, nil
		}

		tok := tokenPattern.FindString(text)
		if tok == "" {
			return nil, 0, fmt.Errorf("memdb: syntax error at %q", text)
		}

		text = text[len(tok):]

		if tok == "?" {
			params++
			tok += strconv.Itoa(params)
		}

		tokens = append(tokens, tok)
	}
}

// outcome is what a statement did: the rows that SELECT found, or the number
// of rows that another statement changed.
type outcome struct {
	cols         []string // nil for all but SELECT
	rows         []row
	id, affected int64
}

func (o *outcome) LastInsertId() (int64, error) { return o.id, nil }

func (o *outcome) RowsAffected() (int64, error) { return o.affected, nil }

// interpreter executes a statement while it reads it. To evaluate a part for
// every row, it goes back to where that part begins. The first error stays in
// err and ends the statement: from then on there are no more tokens.
type interpreter struct {
	tokens []string
	pos    int
	args   []driver.Value
	table  *table
	err    error
}

func execute(tokens []string, ts tables, args []driver.Value) (*outcome, error) {
	in := &interpreter{tokens: tokens, args: args, table: &table{}}
	res := &outcome{}

	for i, a := range args {
		if kind := kindOf(a); kind != "NULL" && kind != "INTEGER" && kind != "TEXT" {
			return nil, fmt.Errorf("memdb: argument %d is a %s; memdb knows only INTEGER and TEXT", i+1, kind)
		}
	}

	switch {
	case in.accept("CREATE", "TABLE"):
		in.createTable(ts)
	case in.accept("INSERT", "INTO"):
		in.useTable(ts)
		in.insert(res)
	case in.accept("SELECT"):
		in.selectRows(ts, res)
	case in.accept("UPDATE"):
		in.useTable(ts)
		in.update(res)
	case in.accept("DELETE", "FROM"):
		in.useTable(ts)
		in.deleteRows(res)
	default:
		in.want("CREATE TABLE, INSERT INTO, SELECT, UPDATE or DELETE FROM")
	}

	if in.pos < len(in.tokens) {
		in.want("the end of the statement")
	}

	return res, in.err
}

func (in *interpreter) fail(format string, args ...any) {
	if in.err == nil {
		in.err = fmt.Errorf("memdb: "+format, args...)
	}

	in.tokens, in.pos = nil, 0
}

func (in *interpreter) want(what string) {
	in.fail("syntax error at %q: want %s", strings.Join(in.tokens[in.pos:], " "), what)
}

// accept moves past words if they come next.
func (in *interpreter) accept(words ...string) bool {
	rest := in.tokens[in.pos:]
	if len(rest) < len(words) || !slices.EqualFunc(rest[:len(words)], words, strings.EqualFold) {
		return false
	}

	in.pos += len(words)

	return true
}

func (in *interpreter) expect(word string) {
	if !in.accept(word) {
		in.want(word)
	}
}

// next moves past the next token and returns it in lower case, or "" at the
// end of the statement.
func (in *interpreter) next(what string) string {
	if in.pos == len(in.tokens) {
		in.want(what)
		return ""
	}

	in.pos++

	return strings.ToLower(in.tokens[in.pos-1])
}

// list calls item for each part of a list whose parts are separated by commas.
func (in *interpreter) list(item func()) {
	for more := true; more && in.err == nil; more = in.accept(",") {
		item()
	}
}

func (in *interpreter) useTable(ts tables) {
	name := in.next("a table")
	if t, ok := ts[name]; ok {
		in.table = t
	} else {
		in.fail("no such table: %s", name)
	}
}

// column reads the name of a column and returns its position in the table.
func (in *interpreter) column() int {
	name := in.next("a column")

	i := in.table.index(name)
	if i < 0 {
		in.fail("no such column: %s", name)
	}

	return i
}

func (in *interpreter) createTable(ts tables) {
	name := in.next("a table")
	if ts[name] != nil {
		in.fail("table %s already exists", name)
	}

	t := &table{}
	ts[name] = t

	in.expect("(")
	in.list(func() {
		c := column{name: in.next("a column"), kind: strings.ToUpper(in.next("INTEGER or TEXT"))}
		if c.kind != "INTEGER" && c.kind != "TEXT" {
			in.fail("column %s is %s; memdb knows only INTEGER and TEXT", c.name, c.kind)
		}

		c.key = in.accept("PRIMARY", "KEY")
		c.notNull = in.accept("NOT", "NULL") || c.key
		t.cols = append(t.cols, c)
	})
	in.expect(")")
}

func (in *interpreter) insert(res *outcome) {
	var cols []int

	in.expect("(")
	in.list(func() { cols = append(cols, in.column()) })
	in.expect(")")
	in.expect("VALUES")
	in.list(func() {
		var values row

		in.expect("(")
		in.list(func() { values = append(values, in.sum(nil)) })
		in.expect(")")

		if len(values) != len(cols) {
			in.fail("%d values for %d columns", len(values), len(cols))
		}

		if in.err != nil {
			return
		}

		r := make(row, len(in.table.cols))
		for i, v := range values {
			r[cols[i]] = v
		}

		res.id = in.nextKey(r)
		res.affected++

		if err := in.table.check(r, -1); err != nil {
			in.err = err
			return
		}

		in.table.rows = append(in.table.rows, r)
	})
}

// nextKey returns the INTEGER PRIMARY KEY of r, after setting it to the next
// number if it is missing, or 0 if the table has no such column.
func (in *interpreter) nextKey(r row) int64 {
	t := in.table

	i := slices.IndexFunc(t.cols, func(c column) bool { return c.key && c.kind == "INTEGER" })
	if i < 0 {
		return 0
	}

	if r[i] == nil {
		last := int64(0)
		for _, other := range t.rows {
			last = max(last, other[i].(int64))
		}

		r[i] = last + 1
	}

	id, _ := r[i].(int64)

	return id
}

func (in *interpreter) selectRows(ts tables, res *outcome) {
	// What to select comes before the table that has it: find the table first.
	list := in.pos
	for in.pos < len(in.tokens) && !strings.EqualFold(in.tokens[in.pos], "FROM") {
		in.pos++
	}

	in.expect("FROM")
	in.useTable(ts)
	afterTable := in.pos
	in.goTo(list)

	var cols []int

	count, sum := in.accept("COUNT", "(", "*", ")"), in.accept("SUM", "(")

	switch {
	case count:
	case sum:
		cols = append(cols, in.column())
		in.expect(")")
	case in.accept("*"):
		for i := range in.table.cols {
			cols = append(cols, i)
		}
	default:
		in.list(func() { cols = append(cols, in.column()) })
	}

	in.expect("FROM")
	in.goTo(afterTable)

	found := in.where()

	if in.accept("ORDER", "BY") {
		found = in.sorted(found)
	}

	switch rows := in.table.rows; {
	case in.err != nil:
	case count:
		res.cols, res.rows = []string{"count"}, []row{{int64(len(found))}}
	case sum:
		var total driver.Value // NULL if there is nothing to add

		for _, at := range found {
			if n, ok := rows[at][cols[0]].(int64); ok {
				t, _ := total.(int64)
				total = t + n
			}
		}

		res.cols, res.rows = []string{"sum"}, []row{{total}}
	default:
		for _, c := range cols {
			res.cols = append(res.cols, in.table.cols[c].name)
		}

		for _, at := range found {
			var r row
			for _, c := range cols {
				r = append(r, rows[at][c])
			}

			res.rows = append(res.rows, r)
		}
	}
}

// sorted reads the column of ORDER BY and sorts the positions found by it.
func (in *interpreter) sorted(found []int) []int {
	col, sign := in.column(), 1
	if in.accept("DESC") {
		sign = -1
	}

	if in.err == nil {
		slices.SortStableFunc(found, func(a, b int) int {
			return sign * compare(in.table.rows[a][col], in.table.rows[b][col])
		})
	}

	return found
}

func (in *interpreter) update(res *outcome) {
	in.expect("SET")

	start := in.pos
	set := func(old row) row {
		r := slices.Clone(old)

		in.list(func() {
			col := in.column()
			in.expect("=")

			if v := in.sum(old); in.err == nil {
				r[col] = v
			}
		})

		return r
	}

	set(make(row, len(in.table.cols))) // moves past the assignments

	found := in.where()
	end := in.pos

	for _, at := range found {
		in.goTo(start)

		r := set(in.table.rows[at])
		if in.err == nil {
			in.err = in.table.check(r, at)
		}

		if in.err != nil {
			return
		}

		in.table.rows[at] = r
	}

	in.goTo(end)
	res.affected = int64(len(found))
}

func (in *interpreter) deleteRows(res *outcome) {
	found := in.where()
	for _, at := range slices.Backward(found) {
		in.table.rows = slices.Delete(in.table.rows, at, at+1)
	}

	res.affected = int64(len(found))
}

// where returns the positions of the rows for which the condition is true,
// or of all rows if there is no WHERE.
func (in *interpreter) where() []int {
	filter := in.accept("WHERE")
	start := in.pos

	if filter {
		in.or(make(row, len(in.table.cols))) // moves past the condition
	}

	end := in.pos

	var found []int

	for at, r := range in.table.rows {
		in.goTo(start)

		if !filter || in.or(r) == true {
			found = append(found, at)
		}
	}

	in.goTo(end)

	return found
}

// goTo moves to a token seen earlier or later, unless an error has ended the
// statement.
func (in *interpreter) goTo(pos int) {
	if in.err == nil {
		in.pos = pos
	}
}

// or, and and condition return true, false or nil, which is SQL's NULL.
func (in *interpreter) or(r row) driver.Value {
	v := in.and(r)

	for in.accept("OR") {
		switch w := in.and(r); {
		case v == true || w == true:
			v = true
		case v == nil || w == nil:
			v = nil
		}
	}

	return v
}

func (in *interpreter) and(r row) driver.Value {
	v := in.condition(r)

	for in.accept("AND") {
		switch w := in.condition(r); {
		case v == false || w == false:
			v = false
		case v == nil || w == nil:
			v = nil
		}
	}

	return v
}

func (in *interpreter) condition(r row) driver.Value {
	a := in.sum(r)

	if in.accept("IS") {
		not := in.accept("NOT")
		in.expect("NULL")

		return (a == nil) != not
	}

	op := in.next("a comparison")
	b := in.sum(r)

	if a == nil || b == nil {
		return nil // comparing with NULL gives NULL, which is not true
	}

	if kindOf(a) != kindOf(b) {
		in.fail("cannot compare %s with %s", kindOf(a), kindOf(b))
		return nil
	}

	switch c := compare(a, b); op {
	case "=":
		return c == 0
	case "<>":
		return c != 0
	case "<":
		return c < 0
	case "<=":
		return c <= 0
	case ">":
		return c > 0
	case ">=":
		return c >= 0
	default:
		in.fail("syntax error at %q: want a comparison", op)
		return nil
	}
}

// sum reads a value, or values joined by + and -.
func (in *interpreter) sum(r row) driver.Value {
	v := in.value(r)

	for {
		sign := int64(1)

		switch {
		case in.accept("+"):
		case in.accept("-"):
			sign = -1
		default:
			return v
		}

		w := in.value(r)
		a, aIsInt := v.(int64)
		b, bIsInt := w.(int64)

		switch {
		case v == nil || w == nil:
			v = nil
		case !aIsInt || !bIsInt:
			in.fail("cannot add %s and %s", kindOf(v), kindOf(w))
			return nil
		default:
			v = a + sign*b
		}
	}
}

func (in *interpreter) value(r row) driver.Value {
	start := in.pos

	switch tok := in.next("a value"); {
	case tok == "", tok == "null":
		return nil
	case tok[0] == '?':
		n, _ := strconv.Atoi(tok[1:])
		return in.args[n-1]
	case tok[0] == '\'':
		tok = in.tokens[start] // next returned it in lower case
		return strings.ReplaceAll(tok[1:len(tok)-1], "''", "'")
	case tok[0] >= '0' && tok[0] <= '9':
		n, err := strconv.ParseInt(tok, 10, 64)
		if err != nil {
			in.fail("%v", err)
		}

		return n
	}

	in.goTo(start)

	if col := in.column(); in.err == nil && r != nil {
		return r[col]
	}

	return nil
}
