package knowledge

import (
	"daka/db"
	"encoding/json"
	"fmt"
	"log"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/xiezg/go-jsonify/jsonify"
)

func init() {
	sqlStmt := `
    create table if not exists post( 
		post_id integer not null primary key AUTOINCREMENT,
		create_time INTEGER,
		last_modify_time INTEGER,
		category text,	
		title text,
		innerHtml text,
		modify_count INTEGER
    ); `

	if _, err := db.MyDb.Exec(sqlStmt); err != nil {
		log.Fatalf("sqlite create table post fails. err:[%v]", err)
	}
}

func DeletePost(ctx interface{}, b []byte) (interface{}, error) {
	var req map[string]interface{}

	if b == nil || json.Unmarshal(b, &req) != nil {
		return nil, fmt.Errorf("invalid request")
	}

	post_id := req["post_id"]

	db.MyDb.Exec("delete from post where post_id=?", post_id)

	return nil, nil
}

func NewPost(ctx interface{}, b []byte) (interface{}, error) {
	var req map[string]interface{}

	if b == nil || json.Unmarshal(b, &req) != nil {
		return nil, fmt.Errorf("invalid request")
	}

	title := req["title"]
	category := req["category"]

	timestamp := time.Now().Unix()

	rst, err := db.MyDb.Exec("insert into post ( create_time, last_modify_time, category, title, innerHtml, modify_count ) values(?,?,?,?,?,0)", timestamp, timestamp, category, title, "")
	if err != nil {
		return nil, err
	}

	postId, _ := rst.LastInsertId()

	return map[string]int64{"post_id": postId}, nil
}

func List(ctx interface{}, b []byte) (interface{}, error) {

	rows, err := db.MyDb.Query("select post_id, category, title from post order by modify_count desc")
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	return jsonify.JsonifyMap(rows)
}

func PostStat(ctx interface{}, b []byte) (interface{}, error) {

	rows, err := db.MyDb.Query("select title, category from post order by last_modify_time desc")
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	return jsonify.JsonifyMap(rows)
}

func UpdatePost(ctx interface{}, b []byte) (interface{}, error) {

	var req map[string]interface{}

	if b == nil || json.Unmarshal(b, &req) != nil {
		return nil, fmt.Errorf("invalid request")
	}

	post_id := req["post_id"]
	newHtml := req["innerHtml"]
	title := req["title"]

	if newHtml != nil {
		if _, err := db.MyDb.Exec("update post set innerHtml=?, last_modify_time=?, modify_count=modify_count+1 where post_id=?", newHtml, time.Now().Unix(), post_id); err != nil {
			return nil, err
		}
	}

	if title != nil {
		if _, err := db.MyDb.Exec("update post set title=? where post_id=?", title, post_id); err != nil {
			return nil, err
		}
	}

	return nil, nil
}

func GetInnerHtml(ctx interface{}, b []byte) (interface{}, error) {

	var req map[string]interface{}

	if b == nil || json.Unmarshal(b, &req) != nil {
		return nil, fmt.Errorf("invalid request")
	}

	post_id := req["post_id"]

	rows, err := db.MyDb.Query("select * from post where post_id=?", post_id)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	return jsonify.JsonifyMap(rows)
}
