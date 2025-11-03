package main

import (
	"database/sql"
	"fmt"
	"log/slog"
	"sync"
)

type database struct {
	Port     string `toml:"port"`
	User     string `toml:"user"`
	Password string `toml:"password"`
}

func connectToDatabases(dbs []database) []*sql.DB {
	dbCh := make(chan *sql.DB)
	var wg *sync.WaitGroup
	for _, db := range dbs {
		wg.Add(1)
		go connectToDatabase(wg.Done, db, dbCh)
	}

	go func() {
		wg.Wait()
		close(dbCh)
	}()

	conns := make([]*sql.DB, 0)
	for conn := range dbCh {
		conns = append(conns, conn)
	}

	return conns
}

func connectToDatabase(done func(), db database, dbCh chan<- *sql.DB) {
	defer done()

	dsn := fmt.Sprintf("%s:%s@tcp(127.0.0.1:%s)/", db.User, db.Password, db.Port)
	conn, err := sql.Open("mysql", dsn)
	if err != nil {
		slog.With(err).Error("opening mysql connection")
		return
	}

	if err := conn.Ping(); err != nil {
		slog.With(err).Error("pinging mysql database")
		return
	}

	dbCh <- conn
}
