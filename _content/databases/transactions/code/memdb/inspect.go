package memdb

import (
	"database/sql/driver"
	"slices"
	"sync"
)

// Database is one named database, as a test sees it.
type Database struct {
	mu       sync.Mutex
	tables   tables // the committed tables; replaced as a whole, never changed in place
	version  int    // goes up with every change of tables
	openRows int
	openTx   int
	log      []Statement
	failStmt failure
	failRows failure
}

// Statement is one statement the database received.
type Statement struct {
	Text string // the SQL, or BEGIN, COMMIT or ROLLBACK
	Args []driver.Value
	InTx bool // sent inside a transaction
}

var (
	databasesMu sync.Mutex
	databases   = map[string]*Database{}
)

// Get returns the database that sql.Open("memdb", name) connects to.
func Get(name string) *Database {
	databasesMu.Lock()
	defer databasesMu.Unlock()

	d, ok := databases[name]
	if !ok {
		d = &Database{tables: tables{}}
		databases[name] = d
	}

	return d
}

// Drop forgets the database called name; the next connection to that name finds
// an empty one.
func Drop(name string) {
	databasesMu.Lock()
	defer databasesMu.Unlock()

	delete(databases, name)
}

// OpenRows returns how many query results are not closed yet.
func (d *Database) OpenRows() int {
	d.mu.Lock()
	defer d.mu.Unlock()

	return d.openRows
}

// OpenTx returns how many transactions are neither committed nor rolled back.
func (d *Database) OpenTx() int {
	d.mu.Lock()
	defer d.mu.Unlock()

	return d.openTx
}

// Log returns the statements the database has received, in order.
func (d *Database) Log() []Statement {
	d.mu.Lock()
	defer d.mu.Unlock()

	return slices.Clone(d.log)
}

// FailStatement makes the nth statement from now fail with err; the next one
// is number 1. BEGIN and COMMIT count, ROLLBACK does not.
func (d *Database) FailStatement(n int, err error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.failStmt = failure{after: n - 1, err: err}
}

// FailRows makes the next query deliver n rows and then fail with err, as if
// the connection broke while the program was reading.
func (d *Database) FailRows(n int, err error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.failRows = failure{after: n, err: err}
}

// record logs a statement and returns the error it should fail with, if any.
// The caller holds d.mu.
func (d *Database) record(s Statement) error {
	d.log = append(d.log, s)

	if s.Text == "ROLLBACK" {
		return nil
	}

	return d.failStmt.step()
}

// failure is an error that comes once, after a number of steps that succeed.
type failure struct {
	after int
	err   error
}

func (f *failure) step() error {
	if f.err == nil {
		return nil
	}

	if f.after > 0 {
		f.after--
		return nil
	}

	err := f.err
	f.err = nil

	return err
}
