// тут лежит тестовый код
// менять вам может потребоваться только коннект к базе
package main

import (
	"database/sql"
	"fmt"
	"net/http"

	_ "github.com/go-sql-driver/mysql"
)

var (
	// DSN это соединение с базой
	// вы можете изменить этот на тот который вам нужен
	// docker run -p 3306:3306 -v $PWD/_mysql:/docker-entrypoint-initdb.d -e MARIADB_USER=user -e MARIADB_PASSWORD=password -e MARIADB_DATABASE=golang -e MARIADB_ROOT_PASSWORD=love -d mariadb:lts
	DSN = "user:password@tcp(localhost:3306)/golang?charset=utf8&parseTime=true"
)

func main() {
	db, err := sql.Open("mysql", DSN)
	err = db.Ping() // вот тут будет первое подключение к базе
	if err != nil {
		panic(err)
	}

	handler, err := NewDbExplorer(db)
	if err != nil {
		panic(err)
	}

	fmt.Println("starting server at :8082")
	http.ListenAndServe(":8082", handler)
}
