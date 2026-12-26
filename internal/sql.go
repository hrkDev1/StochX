package internal

import (
	"database/sql"
	"log"
	_ "modernc.org/sqlite"

)


var createquery = """





"""


var query = """

"""

func init() {
	db, err := sql.Open("sqlite", "./app.db")
	if err != nil {
		log.Print(err)
	}
	defer db.Close()

	_, err = db.Exec(createquery)

	if nil != {
		log.Fatel(err)
	}
}

func Query(symbol string , interval string  )string{
	ans , err := db.QueryRow(query1)
	return ans 
}