// Package memdb is a toy database that keeps its tables in memory, with a
// driver for database/sql. The lessons use it because the standard library
// has no driver and the course uses nothing else. A real program imports the
// driver of its database instead, for example github.com/jackc/pgx/v5/stdlib
// for PostgreSQL.
//
// sql.Open("memdb", name) connects to the database called name, which starts
// empty and lives as long as the program. sql.go lists the statements it
// understands; inspect.go lets a test look inside and make it fail.
//
// The driver has only the methods that package driver requires. The pool,
// contexts, Scan and Null are the work of database/sql.
package memdb

import (
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
)

func init() { sql.Register("memdb", memDriver{}) }

type memDriver struct{}

// Open makes one connection. database/sql calls it when its pool needs one.
func (memDriver) Open(name string) (driver.Conn, error) {
	if name == "" {
		return nil, errors.New("memdb: the data source name is empty; it must name a database")
	}

	return &conn{db: Get(name)}, nil
}

// conn is one connection. database/sql uses it from one goroutine at a time.
type conn struct {
	db *Database
	tx *transaction // nil outside a transaction
}

// transaction works on a private copy of the tables, which replaces the
// committed tables at COMMIT. It never waits for another transaction: if the
// database has changed since it began, its COMMIT fails.
type transaction struct {
	tables  tables
	version int // of the committed tables it started from
	changed bool
}

func (c *conn) Close() error { return nil }

func (c *conn) Prepare(text string) (driver.Stmt, error) {
	tokens, params, err := tokenize(text)
	if err != nil {
		return nil, err
	}

	return &stmt{conn: c, text: text, tokens: tokens, params: params}, nil
}

func (c *conn) Begin() (driver.Tx, error) {
	d := c.db

	d.mu.Lock()
	defer d.mu.Unlock()

	if err := d.record(Statement{Text: "BEGIN"}); err != nil {
		return nil, err
	}

	c.tx = &transaction{tables: d.tables, version: d.version}
	d.openTx++

	return c, nil
}

// Commit ends the transaction. If it fails, nothing has changed.
func (c *conn) Commit() error {
	d, tx := c.db, c.tx

	d.mu.Lock()
	defer d.mu.Unlock()

	c.tx = nil
	d.openTx--

	if err := d.record(Statement{Text: "COMMIT", InTx: true}); err != nil {
		return err
	}

	switch {
	case !tx.changed:
		return nil
	case tx.version != d.version:
		return errors.New("memdb: conflict: the database has changed since the transaction began")
	}

	d.tables = tx.tables
	d.version++

	return nil
}

func (c *conn) Rollback() error {
	d := c.db

	d.mu.Lock()
	defer d.mu.Unlock()

	c.tx = nil
	d.openTx--

	return d.record(Statement{Text: "ROLLBACK", InTx: true})
}

// stmt is a prepared statement. For db.QueryContext and db.ExecContext,
// database/sql prepares one, runs it and closes it.
type stmt struct {
	conn   *conn
	text   string
	tokens []string
	params int
}

func (s *stmt) Close() error { return nil }

// NumInput returns the number of placeholders. database/sql compares it with
// the number of arguments.
func (s *stmt) NumInput() int { return s.params }

func (s *stmt) Query(args []driver.Value) (driver.Rows, error) {
	d := s.conn.db

	d.mu.Lock()
	defer d.mu.Unlock()

	res, err := s.run(args)
	if err != nil {
		return nil, err
	}

	r := &rows{db: d, outcome: res, fail: d.failRows}
	d.failRows = failure{}
	d.openRows++

	return r, nil
}

func (s *stmt) Exec(args []driver.Value) (driver.Result, error) {
	d := s.conn.db

	d.mu.Lock()
	defer d.mu.Unlock()

	return s.run(args)
}

// run executes the statement on the transaction's tables, or else on the
// committed ones. It works on a copy, so that a statement that fails half-way
// changes nothing.
func (s *stmt) run(args []driver.Value) (*outcome, error) {
	d, tx := s.conn.db, s.conn.tx

	if err := d.record(Statement{Text: s.text, Args: args, InTx: tx != nil}); err != nil {
		return nil, err
	}

	current := &d.tables
	if tx != nil {
		current = &tx.tables
	}

	changed := current.clone()

	res, err := execute(s.tokens, changed, args)
	if err != nil {
		return nil, err
	}

	switch {
	case res.cols != nil: // a SELECT, which changes nothing
		return res, nil
	case tx != nil:
		tx.changed = true
	default:
		d.version++
	}

	*current = changed

	return res, nil
}

// rows is the result of a query. outcome holds the columns and the rows that
// are still to be read.
type rows struct {
	*outcome
	db   *Database
	fail failure
}

func (r *rows) Columns() []string { return r.cols }

func (r *rows) Close() error {
	r.db.mu.Lock()
	defer r.db.mu.Unlock()

	r.db.openRows--

	return nil
}

func (r *rows) Next(dest []driver.Value) error {
	if err := r.fail.step(); err != nil {
		return err
	}

	if len(r.rows) == 0 {
		return io.EOF
	}

	copy(dest, r.rows[0])
	r.rows = r.rows[1:]

	return nil
}
