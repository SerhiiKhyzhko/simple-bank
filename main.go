package main

import (
	"context"
	"log"

	"github.com/SerhiiKhyzhko/simplebank/api"
	"github.com/SerhiiKhyzhko/simplebank/db/sqlc"
	"github.com/SerhiiKhyzhko/simplebank/util"
	"github.com/jackc/pgx/v5/pgxpool"
)
 
func main() {
	config, err := util.LoadConfig(".")
	if err != nil {
		log.Fatal("cannot load config: ", err)
	}
	
	conn, err := pgxpool.New(context.Background(), config.DBSource)
	if err != nil {
		log.Fatal("cannot conect to db: ", err)
	}

	store := sqlc.NewStore(conn)
	server, err := api.NewServer(config, store)
	if err != nil {
		log.Fatal("cannot create server", err)
	}

	err = server.Start(config.ServerAddress)
	if err != nil {
		log.Fatal("cannot start server: ", err)
	}
}